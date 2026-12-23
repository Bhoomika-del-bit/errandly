package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

// Turn is one message in a conversation with the assistant.
type Turn struct {
	Role string `json:"role"` // "user" or "assistant"
	Text string `json:"text"`
}

// LLM is anything that can answer a conversation with JSON matching a schema.
// Gemini implements it; tests use a fake.
type LLM interface {
	GenerateJSON(ctx context.Context, system string, turns []Turn, schema map[string]any) ([]byte, error)
}

// Gemini calls the Gemini API's generateContent endpoint over plain HTTP.
// When a model is overloaded, rate-limited or too slow, it retries once and
// then moves on to the next model in Fallbacks.
type Gemini struct {
	APIKey    string
	Model     string   // for example "gemini-3.8-flash"
	Fallbacks []string // tried in order when Model is busy, for example "gemini-3.5-flash-lite"
	BaseURL   string   // defaults to the public API; tests point it at a fake server
	HTTP      *http.Client
	RetryWait time.Duration // pause before retrying a busy model
}

func NewGemini(apiKey, model string, fallbacks ...string) *Gemini {
	return &Gemini{
		APIKey:    apiKey,
		Model:     model,
		Fallbacks: fallbacks,
		BaseURL:   "https://generativelanguage.googleapis.com/v1beta",
		// A reply arrives only once the model has finished, so allow time for its reasoning,
		// but not so long that a stuck model holds up the fallback.
		HTTP:      &http.Client{Timeout: 40 * time.Second},
		RetryWait: 2 * time.Second,
	}
}

// apiError is a non-200 answer from the API.
type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string { return fmt.Sprintf("gemini: HTTP %d: %s", e.Status, e.Message) }

// busy reports whether the model may answer if asked again (overloaded, rate-limited, server error).
func busy(err error) bool {
	var ae *apiError
	if errors.As(err, &ae) {
		return ae.Status == http.StatusTooManyRequests || ae.Status >= 500
	}
	return false
}

func timedOut(err error) bool {
	var ne net.Error
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

func notFound(err error) bool {
	var ae *apiError
	return errors.As(err, &ae) && ae.Status == http.StatusNotFound
}

type part struct {
	Text    string `json:"text,omitempty"`
	Thought bool   `json:"thought,omitempty"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type geminiResponse struct {
	Candidates []struct {
		Content      content `json:"content"`
		FinishReason string  `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

var errBadRequest = errors.New("gemini rejected the request")

func (g *Gemini) GenerateJSON(ctx context.Context, system string, turns []Turn, schema map[string]any) ([]byte, error) {
	models := append([]string{g.Model}, g.Fallbacks...)
	var lastErr error
	for i, model := range models {
		for attempt := 1; attempt <= 2; attempt++ {
			out, err := g.generate(ctx, model, system, turns, schema)
			if err == nil {
				if i > 0 {
					slog.Warn("gemini: answered by fallback model", "model", model, "busy_model", g.Model)
				}
				return out, nil
			}
			lastErr = err
			if ctx.Err() != nil {
				return nil, err
			}
			if busy(err) && attempt == 1 {
				slog.Warn("gemini: model busy, retrying", "model", model, "err", err)
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(g.RetryWait):
				}
				continue
			}
			break // timed out, not found, or still busy: try the next model
		}
		if !(busy(lastErr) || timedOut(lastErr) || notFound(lastErr)) {
			return nil, lastErr // a problem no other model would fix, such as a bad key
		}
	}
	return nil, lastErr
}

func (g *Gemini) generate(ctx context.Context, model, system string, turns []Turn, schema map[string]any) ([]byte, error) {
	contents := make([]content, 0, len(turns))
	for _, t := range turns {
		role := "user"
		if t.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, content{Role: role, Parts: []part{{Text: t.Text}}})
	}
	base := map[string]any{
		"systemInstruction": content{Parts: []part{{Text: system}}},
		"contents":          contents,
	}

	// Current API: generationConfig.responseFormat. If the API rejects that shape,
	// retry once with the older responseMimeType + responseJsonSchema fields.
	// Filling in a form needs little reasoning, so ask for a low thinking level:
	// it makes replies much faster. The fallback below leaves it out.
	body := withConfig(base, map[string]any{
		"temperature":    0.2,
		"responseFormat": map[string]any{"text": map[string]any{"mimeType": "APPLICATION_JSON", "schema": schema}},
		"thinkingConfig": map[string]any{"thinkingLevel": "low"},
	})
	out, err := g.call(ctx, model, body)
	if errors.Is(err, errBadRequest) {
		body = withConfig(base, map[string]any{
			"temperature":        0.2,
			"responseMimeType":   "application/json",
			"responseJsonSchema": schema,
		})
		out, err = g.call(ctx, model, body)
	}
	return out, err
}

func withConfig(base map[string]any, cfg map[string]any) map[string]any {
	b := map[string]any{"generationConfig": cfg}
	for k, v := range base {
		b[k] = v
	}
	return b
}

func (g *Gemini) call(ctx context.Context, model string, body map[string]any) ([]byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/models/%s:generateContent", strings.TrimRight(g.BaseURL, "/"), model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.APIKey) // key in a header, never in the URL or logs

	res, err := g.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini request: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var gr geminiResponse
	_ = json.Unmarshal(raw, &gr)
	if res.StatusCode == http.StatusBadRequest {
		msg := ""
		if gr.Error != nil {
			msg = gr.Error.Message
		}
		return nil, fmt.Errorf("%w: %s", errBadRequest, msg)
	}
	if res.StatusCode != http.StatusOK {
		msg := res.Status
		if gr.Error != nil {
			msg = gr.Error.Message
		}
		return nil, &apiError{Status: res.StatusCode, Message: msg}
	}
	if gr.PromptFeedback.BlockReason != "" {
		return nil, fmt.Errorf("gemini blocked the message: %s", gr.PromptFeedback.BlockReason)
	}
	if len(gr.Candidates) == 0 {
		return nil, errors.New("gemini returned no answer")
	}
	var sb strings.Builder
	for _, p := range gr.Candidates[0].Content.Parts {
		if !p.Thought {
			sb.WriteString(p.Text)
		}
	}
	return []byte(stripFences(sb.String())), nil
}

// stripFences removes a ```json ... ``` wrapper if a model adds one anyway.
func stripFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}
