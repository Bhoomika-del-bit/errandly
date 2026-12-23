// Package assistant turns a free-text request ("my parents land at Pune airport
// at 6:40 am...") into a structured errand. The language model proposes fields;
// this package never trusts that proposal: every value is coerced to the
// category's field types and validated with the same rules as the web form.
package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/areas"
	"github.com/bhoomikarai/errandly/backend/internal/categories"
	"github.com/bhoomikarai/errandly/backend/internal/httpx"
	"github.com/bhoomikarai/errandly/backend/internal/tasks"
)

// IST is used for deadlines and the "today" given to the model. A fixed zone
// avoids needing the time-zone database on Windows.
var IST = time.FixedZone("IST", 5*3600+30*60)

const maxTurns = 12 // keep prompts small: only the latest messages are sent

// CategoryLister is the part of the categories store the assistant needs.
type CategoryLister interface {
	List(ctx context.Context) ([]categories.Category, error)
}

type Assistant struct {
	llm  LLM
	cats CategoryLister
	now  func() time.Time
}

func New(llm LLM, cats CategoryLister) *Assistant {
	return &Assistant{llm: llm, cats: cats, now: time.Now}
}

// Draft is the errand understood so far.
type Draft struct {
	Category        string         `json:"category"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	Area            string         `json:"area"` // key from package areas
	AreaLabel       string         `json:"area_label"`
	Address         string         `json:"address"`
	Deadline        string         `json:"deadline"` // "2006-01-02T15:04" in IST, or ""
	BudgetRupees    *float64       `json:"budget_rupees"`
	WomenRunnerOnly bool           `json:"women_runner_only"`
	Details         map[string]any `json:"details"`
}

type Missing struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type Result struct {
	Draft    Draft     `json:"draft"`
	Missing  []Missing `json:"missing"`
	Question string    `json:"question"` // what to ask next; empty when Ready
	Ready    bool      `json:"ready"`
}

// modelAnswer is the JSON shape the model is asked to return.
type modelAnswer struct {
	Category        string   `json:"category"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Area            string   `json:"area"`
	Address         string   `json:"address"`
	Deadline        string   `json:"deadline"`
	BudgetRupees    *float64 `json:"budget_rupees"`
	WomenRunnerOnly bool     `json:"women_runner_only"`
	Details         []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"details"`
	Question string `json:"question"`
}

var ErrEmpty = errors.New("say what you need done")

// Understand reads the conversation and returns the errand understood so far,
// what is still missing, and the next question to ask.
func (a *Assistant) Understand(ctx context.Context, turns []Turn) (Result, error) {
	if len(turns) == 0 || strings.TrimSpace(turns[len(turns)-1].Text) == "" {
		return Result{}, ErrEmpty
	}
	if len(turns) > maxTurns {
		turns = turns[len(turns)-maxTurns:]
	}
	cats, err := a.cats.List(ctx)
	if err != nil {
		return Result{}, err
	}
	raw, err := a.llm.GenerateJSON(ctx, systemPrompt(cats, a.now().In(IST)), turns, responseSchema(cats))
	if err != nil {
		return Result{}, err
	}
	var ans modelAnswer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return Result{}, fmt.Errorf("model answer was not valid JSON: %w", err)
	}
	return check(ans, cats), nil
}

// check coerces and validates the model's answer. It is a pure function so the
// rules can be tested without calling a model.
func check(ans modelAnswer, cats []categories.Category) Result {
	d := Draft{
		Title:           clip(ans.Title, 120),
		Description:     clip(ans.Description, 1000),
		Address:         clip(ans.Address, 200),
		WomenRunnerOnly: ans.WomenRunnerOnly,
		Details:         map[string]any{},
	}
	var missing []Missing
	need := func(key, label string) { missing = append(missing, Missing{key, label}) }

	var cat *categories.Category
	for i := range cats {
		if cats[i].Slug == ans.Category {
			cat = &cats[i]
		}
	}
	if cat == nil {
		need("category", "What kind of errand this is")
	} else {
		d.Category = cat.Slug
	}

	if len(d.Title) < 3 {
		d.Title = ""
		need("title", "A one-line summary of the errand")
	}
	if a, ok := areas.ByKey(ans.Area); ok {
		d.Area, d.AreaLabel = a.Key, a.Label
	} else {
		need("area", "Which area the errand is in")
	}
	if dl := strings.TrimSpace(ans.Deadline); dl != "" {
		if _, err := time.ParseInLocation("2006-01-02T15:04", dl, IST); err == nil {
			d.Deadline = dl
		}
	}

	if cat != nil {
		for _, kv := range ans.Details {
			f, ok := fieldByKey(cat, kv.Key)
			if !ok {
				continue // ignore fields the category doesn't have
			}
			if v, ok := coerce(f, kv.Value); ok {
				d.Details[f.Key] = v
			}
		}
		// The same validation the web form gets. Invalid values are dropped and asked again.
		errs := cat.ValidateDetails(d.Details)
		for _, f := range cat.Fields {
			if _, bad := errs[f.Key]; bad {
				delete(d.Details, f.Key)
				if f.Required {
					need(f.Key, f.Label)
				}
			}
		}
	}

	if ans.BudgetRupees != nil && *ans.BudgetRupees > 0 && *ans.BudgetRupees <= 100000 {
		b := *ans.BudgetRupees
		d.BudgetRupees = &b
	} else {
		need("budget", "Your budget in rupees")
	}

	r := Result{Draft: d, Missing: missing, Ready: len(missing) == 0}
	if !r.Ready {
		r.Question = strings.TrimSpace(ans.Question)
		if r.Question == "" {
			r.Question = questionFor(missing[0], cat)
		}
	}
	return r
}

func fieldByKey(c *categories.Category, key string) (categories.Field, bool) {
	for _, f := range c.Fields {
		if f.Key == key {
			return f, true
		}
	}
	return categories.Field{}, false
}

// coerce turns the model's string value into the field's type.
func coerce(f categories.Field, value string) (any, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, false
	}
	switch f.Type {
	case "number":
		n, err := strconv.ParseFloat(v, 64)
		return n, err == nil
	case "checkbox":
		switch strings.ToLower(v) {
		case "true", "yes":
			return true, true
		}
		return nil, false
	case "select":
		for _, o := range f.Options {
			if strings.EqualFold(o, v) {
				return o, true // use the option's exact spelling
			}
		}
		return nil, false
	default:
		return clip(v, 2000), true
	}
}

func questionFor(m Missing, cat *categories.Category) string {
	if cat != nil {
		if f, ok := fieldByKey(cat, m.Key); ok {
			switch f.Type {
			case "checkbox":
				return "Please confirm: " + f.Label + ". Reply yes or no."
			case "select":
				return f.Label + "? (" + strings.Join(f.Options, ", ") + ")"
			}
			return strings.TrimSuffix(f.Label, "?") + "?"
		}
	}
	switch m.Key {
	case "category":
		return "What would you like done? For example, meet someone at the airport, submit documents at an office, or check a flat."
	case "area":
		return "Which area is it in?"
	case "budget":
		return "What's your budget in rupees?"
	}
	return "Could you tell me a bit more about the errand?"
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

// ToCreateInput turns a ready draft into the input for creating a task.
func (d Draft) ToCreateInput(customerID, rawRequest string) (tasks.CreateInput, error) {
	a, ok := areas.ByKey(d.Area)
	if !ok || d.BudgetRupees == nil || d.Category == "" {
		return tasks.CreateInput{}, errors.New("draft is not complete")
	}
	in := tasks.CreateInput{
		CustomerID:      customerID,
		Category:        d.Category,
		Title:           d.Title,
		Description:     d.Description,
		City:            a.City,
		Address:         d.Address,
		Lat:             &a.Lat,
		Lng:             &a.Lng,
		BudgetPaise:     int(*d.BudgetRupees * 100),
		Details:         d.Details,
		WomenRunnerOnly: d.WomenRunnerOnly,
	}
	if in.Address == "" {
		in.Address = strings.Split(a.Label, ",")[0]
	}
	if rawRequest != "" {
		in.RawRequest = &rawRequest
	}
	if d.Deadline != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", d.Deadline, IST); err == nil {
			in.Deadline = &t
		}
	}
	return in, nil
}

// Register adds POST /api/assist. With no assistant configured it answers 503.
func Register(mux *http.ServeMux, a *Assistant) {
	mux.HandleFunc("POST /api/assist", func(w http.ResponseWriter, r *http.Request) {
		if a == nil {
			httpx.Error(w, http.StatusServiceUnavailable, "The AI assistant isn't set up. Add GEMINI_API_KEY to backend/.env and restart the API.")
			return
		}
		var in struct {
			Message string `json:"message"`
			History []Turn `json:"history"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if len(in.Message) > 2000 {
			httpx.Error(w, http.StatusBadRequest, "Keep the message under 2,000 characters.")
			return
		}
		turns := append(in.History, Turn{Role: "user", Text: in.Message})
		res, err := a.Understand(r.Context(), turns)
		if errors.Is(err, ErrEmpty) {
			httpx.Error(w, http.StatusBadRequest, "Describe what you need done.")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusBadGateway, "The AI assistant couldn't read that just now. Try again, or fill the form yourself.")
			return
		}
		httpx.JSON(w, http.StatusOK, res)
	})
}
