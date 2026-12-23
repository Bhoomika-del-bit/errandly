package bot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/assistant"
	"github.com/bhoomikarai/errandly/backend/internal/categories"
	"github.com/bhoomikarai/errandly/backend/internal/tasks"
)

type sent struct {
	chat    int64
	text    string
	buttons [][]Button
}

type fakeMsg struct{ out []sent }

func (f *fakeMsg) SendMessage(_ context.Context, chat int64, text string, b [][]Button) error {
	f.out = append(f.out, sent{chat, text, b})
	return nil
}
func (f *fakeMsg) AnswerCallback(context.Context, string, string) error { return nil }
func (f *fakeMsg) last() sent                                           { return f.out[len(f.out)-1] }

type fakeAI struct {
	results []assistant.Result
	err     error
	seen    [][]assistant.Turn
}

func (f *fakeAI) Understand(_ context.Context, turns []assistant.Turn) (assistant.Result, error) {
	f.seen = append(f.seen, append([]assistant.Turn(nil), turns...))
	if f.err != nil {
		return assistant.Result{}, f.err
	}
	r := f.results[0]
	f.results = f.results[1:]
	return r, nil
}

type memStore struct{ convos map[int64]Conversation }

func (m *memStore) Load(_ context.Context, id int64) (Conversation, error) {
	if c, ok := m.convos[id]; ok {
		return c, nil
	}
	return Conversation{ChatID: id}, nil
}
func (m *memStore) Save(_ context.Context, c Conversation) error { m.convos[c.ChatID] = c; return nil }
func (m *memStore) Reset(_ context.Context, id int64) error      { delete(m.convos, id); return nil }

type fakeCustomers struct{ names map[int64]string }

func (f *fakeCustomers) EnsureTelegramCustomer(_ context.Context, chat int64, name string) (string, error) {
	f.names[chat] = name
	return "customer-42", nil
}

type fakeTasks struct{ created []tasks.CreateInput }

func (f *fakeTasks) Create(_ context.Context, in tasks.CreateInput) (tasks.Task, error) {
	f.created = append(f.created, in)
	return tasks.Task{ID: "task-1"}, nil
}

type fakeCats struct{}

func (fakeCats) List(context.Context) ([]categories.Category, error) {
	return []categories.Category{{Slug: "elder_assist", Name: "Elder assistance", Fields: []categories.Field{
		{Key: "person_name", Label: "Who will the runner meet?", Type: "text", Required: true},
		{Key: "meet_at", Label: "Arrival or meeting time", Type: "datetime"},
	}}}, nil
}

func newBot(ai *fakeAI) (*Bot, *fakeMsg, *memStore, *fakeTasks) {
	msg := &fakeMsg{}
	store := &memStore{convos: map[int64]Conversation{}}
	ts := &fakeTasks{}
	b := &Bot{Msg: msg, AI: ai, Convos: store, Customers: &fakeCustomers{names: map[int64]string{}},
		Tasks: ts, Cats: fakeCats{}, WebURL: "http://localhost:3000/"}
	b.now = func() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) }
	return b, msg, store, ts
}

func text(chat int64, t string) Update {
	return Update{Message: &Message{Chat: Chat{ID: chat}, From: &User{FirstName: "Bhoomika"}, Text: t}}
}

func button(chat int64, data string) Update {
	return Update{CallbackQuery: &CallbackQuery{ID: "cb", From: User{FirstName: "Bhoomika"},
		Message: &Message{Chat: Chat{ID: chat}}, Data: data}}
}

func ready() assistant.Result {
	budget := 600.0
	return assistant.Result{Ready: true, Draft: assistant.Draft{
		Category: "elder_assist", Title: "Meet my parents at Pune airport", Area: "pune-airport",
		AreaLabel: "Pune Airport, Lohegaon", Deadline: "2026-12-28T06:40", BudgetRupees: &budget,
		Details: map[string]any{"person_name": "Mr and Mrs Rai", "meet_at": "2026-12-28T06:40"},
	}}
}

func TestStartSendsWelcome(t *testing.T) {
	b, msg, _, _ := newBot(&fakeAI{})
	if err := b.Handle(context.Background(), text(1, "/start")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg.last().text, "Tell me what you need done") {
		t.Errorf("unexpected welcome: %q", msg.last().text)
	}
}

func TestFollowUpThenPost(t *testing.T) {
	ai := &fakeAI{results: []assistant.Result{
		{Question: "What's your budget in rupees?", Missing: []assistant.Missing{{Key: "budget"}}},
		ready(),
	}}
	b, msg, store, ts := newBot(ai)
	ctx := context.Background()

	_ = b.Handle(ctx, text(7, "Meet my parents at Pune airport on the 28th at 6:40"))
	if msg.last().text != "What's your budget in rupees?" {
		t.Fatalf("expected the follow-up question, got %q", msg.last().text)
	}
	if n := len(store.convos[7].Turns); n != 2 {
		t.Fatalf("expected user + assistant turns saved, got %d", n)
	}

	_ = b.Handle(ctx, text(7, "600"))
	if len(ai.seen[1]) != 3 {
		t.Errorf("second call should include the whole conversation, got %d turns", len(ai.seen[1]))
	}
	s := msg.last()
	if !strings.Contains(s.text, "Elder assistance: Meet my parents") || !strings.Contains(s.text, "Budget: ₹600") ||
		!strings.Contains(s.text, "Who will the runner meet: Mr and Mrs Rai") || !strings.Contains(s.text, "28 Dec, 6:40 am") {
		t.Errorf("summary missing details:\n%s", s.text)
	}
	if len(s.buttons) == 0 || s.buttons[0][0].Data != "post" {
		t.Fatal("expected a Post errand button")
	}

	_ = b.Handle(ctx, button(7, "post"))
	if len(ts.created) != 1 {
		t.Fatal("task was not created")
	}
	in := ts.created[0]
	if in.CustomerID != "customer-42" || in.City != "Pune" || in.BudgetPaise != 60000 {
		t.Errorf("bad task input: %+v", in)
	}
	if in.RawRequest == nil || !strings.Contains(*in.RawRequest, "Pune airport") || !strings.Contains(*in.RawRequest, "600") {
		t.Error("raw request should hold the user's messages")
	}
	if !strings.Contains(msg.last().text, "http://localhost:3000/tasks/task-1") {
		t.Errorf("expected a link to the errand, got %q", msg.last().text)
	}
	if _, ok := store.convos[7]; ok {
		t.Error("conversation should be cleared after posting")
	}
}

func TestStaleConversationStartsFresh(t *testing.T) {
	ai := &fakeAI{results: []assistant.Result{{Question: "Which area?"}}}
	b, _, store, _ := newBot(ai)
	store.convos[3] = Conversation{ChatID: 3, UpdatedAt: b.now().Add(-3 * time.Hour),
		Turns: []assistant.Turn{{Role: "user", Text: "old request"}}}

	_ = b.Handle(context.Background(), text(3, "new request"))
	if len(ai.seen[0]) != 1 || ai.seen[0][0].Text != "new request" {
		t.Errorf("old turns were sent: %+v", ai.seen[0])
	}
}

func TestAIErrorApologises(t *testing.T) {
	b, msg, store, _ := newBot(&fakeAI{err: errors.New("quota")})
	_ = b.Handle(context.Background(), text(5, "hello"))
	if !strings.HasPrefix(msg.last().text, "Sorry") {
		t.Errorf("expected an apology, got %q", msg.last().text)
	}
	if _, saved := store.convos[5]; saved {
		t.Error("nothing should be saved when the AI fails")
	}
}

func TestPostWithoutDraft(t *testing.T) {
	b, msg, _, ts := newBot(&fakeAI{})
	_ = b.Handle(context.Background(), button(9, "post"))
	if len(ts.created) != 0 || !strings.Contains(msg.last().text, "nothing ready") {
		t.Errorf("expected no task and a hint, got %q", msg.last().text)
	}
}

func TestTelegramClient(t *testing.T) {
	var gotSend map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/botTOKEN/") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/getUpdates"):
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":10,"message":{"message_id":1,"chat":{"id":7},"text":"hi"}}]}`))
		case strings.HasSuffix(r.URL.Path, "/answerCallbackQuery"):
			_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &gotSend)
			_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
		default:
			_, _ = w.Write([]byte(`{"ok":false,"description":"Not Found"}`))
		}
	}))
	defer srv.Close()

	c := NewClient("TOKEN")
	c.BaseURL = srv.URL
	ups, err := c.GetUpdates(context.Background(), 0, 0)
	if err != nil || len(ups) != 1 || ups[0].Message.Text != "hi" || ups[0].Message.Chat.ID != 7 {
		t.Fatalf("getUpdates: %v %+v", err, ups)
	}
	if err := c.SendMessage(context.Background(), 7, "hello", [][]Button{{{Text: "Post", Data: "post"}}}); err != nil {
		t.Fatal(err)
	}
	if gotSend["text"] != "hello" || gotSend["reply_markup"] == nil {
		t.Errorf("bad sendMessage body: %v", gotSend)
	}
	err = c.AnswerCallback(context.Background(), "x", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.call(context.Background(), "unknownMethod", map[string]any{}, nil); err == nil ||
		strings.Contains(err.Error(), "TOKEN") {
		t.Errorf("errors must not include the token: %v", err)
	}
}
