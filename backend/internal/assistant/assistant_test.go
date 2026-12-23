package assistant

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/categories"
)

var testCats = []categories.Category{
	{Slug: "elder_assist", Name: "Elder assistance", MinTrustTier: 2, Fields: []categories.Field{
		{Key: "person_name", Label: "Who will the runner meet?", Type: "text", Required: true},
		{Key: "meeting_point", Label: "Meeting point", Type: "select", Required: true, Options: []string{"Airport arrivals", "Their home"}},
		{Key: "meet_at", Label: "Arrival or meeting time", Type: "datetime", Required: true},
		{Key: "mobility", Label: "Mobility needs", Type: "select", Required: true, Options: []string{"None", "Walking stick"}},
		{Key: "emergency_contact", Label: "Emergency contact number", Type: "phone", Required: true},
	}},
	{Slug: "government", Name: "Government office help", Fields: []categories.Field{
		{Key: "office", Label: "Office name and branch", Type: "text", Required: true},
		{Key: "representative_allowed", Label: "The office lets a representative do this", Type: "checkbox", Required: true},
		{Key: "people", Label: "People", Type: "number"},
	}},
}

type fakeCats struct{}

func (fakeCats) List(context.Context) ([]categories.Category, error) { return testCats, nil }

type fakeLLM struct {
	answer string
	system string
	turns  []Turn
}

func (f *fakeLLM) GenerateJSON(_ context.Context, system string, turns []Turn, _ map[string]any) ([]byte, error) {
	f.system, f.turns = system, turns
	return []byte(f.answer), nil
}

func answer(t *testing.T, m map[string]any) string {
	t.Helper()
	base := map[string]any{"category": "unknown", "title": "", "description": "", "area": "unknown", "address": "",
		"deadline": "", "budget_rupees": nil, "women_runner_only": false, "details": []any{}, "question": ""}
	for k, v := range m {
		base[k] = v
	}
	b, _ := json.Marshal(base)
	return string(b)
}

func kv(pairs ...string) []map[string]string {
	out := []map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, map[string]string{"key": pairs[i], "value": pairs[i+1]})
	}
	return out
}

func TestCompleteElderRequestIsReady(t *testing.T) {
	llm := &fakeLLM{answer: answer(t, map[string]any{
		"category": "elder_assist", "title": "Meet my parents at Pune airport", "area": "pune-airport",
		"deadline": "2026-12-28T06:40", "budget_rupees": 600,
		"details": kv("person_name", "Mr and Mrs Rai", "meeting_point", "airport arrivals", "meet_at", "2026-12-28T06:40",
			"mobility", "Walking stick", "emergency_contact", "+91 98765 43210", "made_up_field", "x"),
	})}
	a := New(llm, fakeCats{})
	a.now = func() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, IST) }

	res, err := a.Understand(context.Background(), []Turn{{Role: "user", Text: "My parents land at Pune airport..."}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Ready || len(res.Missing) != 0 {
		t.Fatalf("expected ready, missing=%v", res.Missing)
	}
	if res.Draft.Details["meeting_point"] != "Airport arrivals" {
		t.Errorf("select option not normalised to its exact spelling: %v", res.Draft.Details["meeting_point"])
	}
	if _, ok := res.Draft.Details["made_up_field"]; ok {
		t.Error("field the category doesn't have was kept")
	}
	if !strings.Contains(llm.system, "elder_assist") || !strings.Contains(llm.system, "pune-airport") ||
		!strings.Contains(llm.system, "Monday 21 December 2026") {
		t.Error("system prompt is missing categories, areas or today's date")
	}

	in, err := res.Draft.ToCreateInput("customer-1", "raw text")
	if err != nil {
		t.Fatal(err)
	}
	if in.City != "Pune" || in.BudgetPaise != 60000 || in.Lat == nil || in.Deadline == nil {
		t.Errorf("bad create input: %+v", in)
	}
}

func TestInvalidAndMissingValuesAreAskedAgain(t *testing.T) {
	llm := &fakeLLM{answer: answer(t, map[string]any{
		"category": "elder_assist", "title": "Meet my dad", "area": "pune-airport", "budget_rupees": 500,
		"details": kv("person_name", "Dad", "meeting_point", "On the moon", "meet_at", "tomorrow morning",
			"mobility", "None", "emergency_contact", "not sure"),
		"question": "What's a phone number we can call in an emergency?",
	})}
	res, err := New(llm, fakeCats{}).Understand(context.Background(), []Turn{{Role: "user", Text: "meet my dad"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Ready {
		t.Fatal("should not be ready")
	}
	got := map[string]bool{}
	for _, m := range res.Missing {
		got[m.Key] = true
	}
	for _, k := range []string{"meeting_point", "meet_at", "emergency_contact"} {
		if !got[k] {
			t.Errorf("expected %s to be missing, got %v", k, res.Missing)
		}
		if _, kept := res.Draft.Details[k]; kept {
			t.Errorf("invalid value for %s was kept", k)
		}
	}
	if res.Question != "What's a phone number we can call in an emergency?" {
		t.Errorf("model's question not used: %q", res.Question)
	}
}

func TestCheckboxIsNeverAssumed(t *testing.T) {
	llm := &fakeLLM{answer: answer(t, map[string]any{
		"category": "government", "title": "Submit my bus pass form", "area": "shantinagar-bengaluru", "budget_rupees": 250,
		"details": kv("office", "BMTC Shantinagar", "representative_allowed", "probably", "people", "two"),
	})}
	res, _ := New(llm, fakeCats{}).Understand(context.Background(), []Turn{{Role: "user", Text: "submit my bus pass form"}})
	if res.Ready || res.Missing[0].Key != "representative_allowed" {
		t.Fatalf("expected the representative check to be asked, got %+v", res.Missing)
	}
	if !strings.HasPrefix(res.Question, "Please confirm:") {
		t.Errorf("expected a confirm question, got %q", res.Question)
	}
	if _, ok := res.Draft.Details["people"]; ok {
		t.Error("non-numeric value kept for a number field")
	}
}

func TestUnknownCategoryAndBudget(t *testing.T) {
	llm := &fakeLLM{answer: answer(t, map[string]any{"budget_rupees": -5})}
	res, _ := New(llm, fakeCats{}).Understand(context.Background(), []Turn{{Role: "user", Text: "hi"}})
	keys := []string{}
	for _, m := range res.Missing {
		keys = append(keys, m.Key)
	}
	if strings.Join(keys, ",") != "category,title,area,budget" {
		t.Errorf("unexpected missing order: %v", keys)
	}
	if res.Question == "" {
		t.Error("expected a fallback question")
	}
}

func TestOnlyRecentTurnsAreSent(t *testing.T) {
	llm := &fakeLLM{answer: answer(t, nil)}
	turns := make([]Turn, 20)
	for i := range turns {
		turns[i] = Turn{Role: "user", Text: "message"}
	}
	_, _ = New(llm, fakeCats{}).Understand(context.Background(), turns)
	if len(llm.turns) != maxTurns {
		t.Errorf("sent %d turns, want %d", len(llm.turns), maxTurns)
	}
}

func TestGeminiClient(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("x-goog-api-key") != "test-key" || strings.Contains(r.URL.RawQuery, "key=") {
			t.Error("API key must be sent in the header only")
		}
		if !strings.HasSuffix(r.URL.Path, "/models/test-model:generateContent") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if calls == 1 {
			if !strings.Contains(string(body), `"responseFormat"`) || !strings.Contains(string(body), `"thinkingLevel":"low"`) {
				t.Error("first call should use responseFormat and a low thinking level")
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Unknown name responseFormat"}}`))
			return
		}
		if !strings.Contains(string(body), `"responseJsonSchema"`) || !strings.Contains(string(body), `"role":"model"`) {
			t.Error("fallback call should use responseJsonSchema and map assistant turns to model")
		}
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"thinking...","thought":true},{"text":"` +
			"```json\\n{\\\"ok\\\":true}\\n```" + `"}]}}]}`))
	}))
	defer srv.Close()

	g := NewGemini("test-key", "test-model")
	g.BaseURL = srv.URL
	out, err := g.GenerateJSON(context.Background(), "system", []Turn{{"user", "hi"}, {"assistant", "hello"}, {"user", "x"}},
		map[string]any{"type": "object"})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"ok":true}` || calls != 2 {
		t.Errorf("got %q after %d calls", out, calls)
	}
}

func TestGeminiFallsBackWhenBusy(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch {
		case strings.Contains(r.URL.Path, "/models/busy-model:"):
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"message":"This model is currently experiencing high demand."}}`))
		case strings.Contains(r.URL.Path, "/models/missing-model:"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"message":"model not found"}}`))
		default:
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{\"ok\":true}"}]}}]}`))
		}
	}))
	defer srv.Close()

	g := NewGemini("k", "busy-model", "missing-model", "lite-model")
	g.BaseURL, g.RetryWait = srv.URL, 0
	out, err := g.GenerateJSON(context.Background(), "s", []Turn{{"user", "hi"}}, map[string]any{})
	if err != nil || string(out) != `{"ok":true}` {
		t.Fatalf("got %q, %v", out, err)
	}
	// busy model: tried twice; missing model: once; lite model answers.
	want := []string{"busy-model", "busy-model", "missing-model", "lite-model"}
	if len(paths) != len(want) {
		t.Fatalf("calls %v", paths)
	}
	for i, m := range want {
		if !strings.Contains(paths[i], "/models/"+m+":") {
			t.Errorf("call %d went to %s, want %s", i, paths[i], m)
		}
	}
}

func TestGeminiBadKeyIsNotRetried(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"message":"API key not valid"}}`))
	}))
	defer srv.Close()
	g := NewGemini("bad", "main", "lite")
	g.BaseURL, g.RetryWait = srv.URL, 0
	if _, err := g.GenerateJSON(context.Background(), "s", []Turn{{"user", "hi"}}, map[string]any{}); err == nil {
		t.Fatal("expected an error")
	}
	if calls != 1 {
		t.Errorf("a bad key should not be retried or sent to other models, got %d calls", calls)
	}
}
