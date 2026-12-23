package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/assistant"
	"github.com/bhoomikarai/errandly/backend/internal/categories"
	"github.com/bhoomikarai/errandly/backend/internal/tasks"
)

// Small interfaces keep the bot testable without Telegram, Gemini or Postgres.
type Messenger interface {
	SendMessage(ctx context.Context, chatID int64, text string, buttons [][]Button) error
	AnswerCallback(ctx context.Context, callbackID, text string) error
}

type Understander interface {
	Understand(ctx context.Context, turns []assistant.Turn) (assistant.Result, error)
}

type Conversation struct {
	ChatID    int64
	Turns     []assistant.Turn
	Draft     *assistant.Draft // set once the errand is complete and waiting for "Post"
	UpdatedAt time.Time
}

type ConversationStore interface {
	Load(ctx context.Context, chatID int64) (Conversation, error) // empty conversation if none
	Save(ctx context.Context, c Conversation) error
	Reset(ctx context.Context, chatID int64) error
}

type Customers interface {
	EnsureTelegramCustomer(ctx context.Context, chatID int64, name string) (string, error)
}

type TaskCreator interface {
	Create(ctx context.Context, in tasks.CreateInput) (tasks.Task, error)
}

type Bot struct {
	Msg       Messenger
	AI        Understander
	Convos    ConversationStore
	Customers Customers
	Tasks     TaskCreator
	Cats      assistant.CategoryLister
	WebURL    string // for links to the errand page
	now       func() time.Time
}

const staleAfter = 2 * time.Hour // a conversation idle this long starts fresh

const welcome = `Hi! I'm Errandly. Tell me what you need done in another city, the way you'd tell a friend.

For example: "My parents land at Pune airport on the 28th at 6:40 am, flight 6E 512. Dad uses a walking stick. Can someone meet them?"

I'll ask for anything I still need. Send /new to start over at any time.`

// Handle processes one update from Telegram.
func (b *Bot) Handle(ctx context.Context, u Update) error {
	switch {
	case u.CallbackQuery != nil:
		return b.handleButton(ctx, u.CallbackQuery)
	case u.Message != nil && strings.TrimSpace(u.Message.Text) != "":
		return b.handleText(ctx, u.Message)
	case u.Message != nil:
		return b.Msg.SendMessage(ctx, u.Message.Chat.ID, "I can only read text messages for now. Type what you need done.", nil)
	}
	return nil
}

func (b *Bot) clock() time.Time {
	if b.now != nil {
		return b.now()
	}
	return time.Now()
}

func (b *Bot) handleText(ctx context.Context, m *Message) error {
	chat := m.Chat.ID
	text := strings.TrimSpace(m.Text)

	switch strings.ToLower(strings.Fields(text)[0]) {
	case "/start", "/help":
		_ = b.Convos.Reset(ctx, chat)
		return b.Msg.SendMessage(ctx, chat, welcome, nil)
	case "/new", "/cancel":
		_ = b.Convos.Reset(ctx, chat)
		return b.Msg.SendMessage(ctx, chat, "Cleared. Tell me what you need done.", nil)
	}
	if len(text) > 2000 {
		return b.Msg.SendMessage(ctx, chat, "That's a long message. Could you keep it under 2,000 characters?", nil)
	}

	c, err := b.Convos.Load(ctx, chat)
	if err != nil {
		return err
	}
	if !c.UpdatedAt.IsZero() && b.clock().Sub(c.UpdatedAt) > staleAfter {
		c = Conversation{ChatID: chat}
	}
	c.ChatID = chat
	c.Draft = nil // any new message reopens the errand for changes
	c.Turns = append(c.Turns, assistant.Turn{Role: "user", Text: text})

	res, err := b.AI.Understand(ctx, c.Turns)
	if err != nil {
		slog.Error("bot: understand", "chat", chat, "err", err)
		return b.Msg.SendMessage(ctx, chat, "Sorry, I couldn't read that just now. Please send it again in a moment.", nil)
	}

	if !res.Ready {
		c.Turns = append(c.Turns, assistant.Turn{Role: "assistant", Text: res.Question})
		c.UpdatedAt = b.clock()
		if err := b.Convos.Save(ctx, c); err != nil {
			return err
		}
		return b.Msg.SendMessage(ctx, chat, res.Question, nil)
	}

	summary := b.summary(ctx, res.Draft)
	c.Draft = &res.Draft
	c.Turns = append(c.Turns, assistant.Turn{Role: "assistant", Text: summary})
	c.UpdatedAt = b.clock()
	if err := b.Convos.Save(ctx, c); err != nil {
		return err
	}
	return b.Msg.SendMessage(ctx, chat, summary, [][]Button{
		{{Text: "Post errand", Data: "post"}},
		{{Text: "Change something", Data: "edit"}, {Text: "Start over", Data: "reset"}},
	})
}

func (b *Bot) handleButton(ctx context.Context, q *CallbackQuery) error {
	_ = b.Msg.AnswerCallback(ctx, q.ID, "")
	if q.Message == nil {
		return nil
	}
	chat := q.Message.Chat.ID

	switch q.Data {
	case "reset":
		_ = b.Convos.Reset(ctx, chat)
		return b.Msg.SendMessage(ctx, chat, "Cleared. Tell me what you need done.", nil)
	case "edit":
		return b.Msg.SendMessage(ctx, chat, "Sure. What would you like to change?", nil)
	case "post":
		return b.post(ctx, chat, q.From)
	}
	return nil
}

func (b *Bot) post(ctx context.Context, chat int64, from User) error {
	c, err := b.Convos.Load(ctx, chat)
	if err != nil {
		return err
	}
	if c.Draft == nil {
		return b.Msg.SendMessage(ctx, chat, "There's nothing ready to post. Tell me what you need done.", nil)
	}

	// Check the draft once more against the category, as the web form would.
	if cat, ok := b.category(ctx, c.Draft.Category); ok {
		if errs := cat.ValidateDetails(c.Draft.Details); len(errs) > 0 {
			return b.Msg.SendMessage(ctx, chat, "Some details need fixing before I can post this. Could you send them again?", nil)
		}
	}

	name := strings.TrimSpace(from.FirstName)
	if name == "" {
		name = "Telegram user"
	}
	customerID, err := b.Customers.EnsureTelegramCustomer(ctx, chat, name)
	if err != nil {
		return err
	}
	var userTexts []string
	for _, t := range c.Turns {
		if t.Role == "user" {
			userTexts = append(userTexts, t.Text)
		}
	}
	in, err := c.Draft.ToCreateInput(customerID, strings.Join(userTexts, "\n"))
	if err != nil {
		return b.Msg.SendMessage(ctx, chat, "Something is still missing. Tell me what you need done and I'll ask for it.", nil)
	}
	task, err := b.Tasks.Create(ctx, in)
	if err != nil {
		slog.Error("bot: create task", "chat", chat, "err", err)
		return b.Msg.SendMessage(ctx, chat, "I couldn't post the errand just now. Please press Post errand again in a minute.", nil)
	}
	_ = b.Convos.Reset(ctx, chat)
	return b.Msg.SendMessage(ctx, chat, fmt.Sprintf(
		"Posted. Runners nearby can see it now.\n\nFollow it here: %s/tasks/%s",
		strings.TrimRight(b.WebURL, "/"), task.ID), nil)
}

func (b *Bot) category(ctx context.Context, slug string) (categories.Category, bool) {
	cats, err := b.Cats.List(ctx)
	if err != nil {
		return categories.Category{}, false
	}
	for _, c := range cats {
		if c.Slug == slug {
			return c, true
		}
	}
	return categories.Category{}, false
}

// summary shows the errand in plain text, using the category's own field labels.
func (b *Bot) summary(ctx context.Context, d assistant.Draft) string {
	var s strings.Builder
	cat, ok := b.category(ctx, d.Category)
	catName := d.Category
	if ok {
		catName = cat.Name
	}
	fmt.Fprintf(&s, "Here's your errand:\n\n%s: %s\n", catName, d.Title)
	where := d.AreaLabel
	if d.Address != "" {
		where = d.Address + ", " + d.AreaLabel
	}
	fmt.Fprintf(&s, "Where: %s\n", where)
	if d.Deadline != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", d.Deadline, assistant.IST); err == nil {
			fmt.Fprintf(&s, "Needed by: %s\n", t.Format("2 Jan, 3:04 pm"))
		}
	}
	if d.BudgetRupees != nil {
		fmt.Fprintf(&s, "Budget: ₹%.0f\n", *d.BudgetRupees)
	}
	if ok {
		for _, f := range cat.Fields {
			v, present := d.Details[f.Key]
			if !present {
				continue
			}
			shown := fmt.Sprint(v)
			if f.Type == "checkbox" {
				shown = "Yes"
			}
			if f.Type == "datetime" {
				if t, err := time.ParseInLocation("2006-01-02T15:04", shown, assistant.IST); err == nil {
					shown = t.Format("2 Jan, 3:04 pm")
				}
			}
			fmt.Fprintf(&s, "%s: %s\n", strings.TrimSuffix(f.Label, "?"), shown)
		}
	}
	if d.WomenRunnerOnly {
		s.WriteString("Women runners only\n")
	}
	s.WriteString("\nShall I post it?")
	return s.String()
}

// Run polls Telegram until ctx is cancelled. Each update is handled in order;
// an error on one update is logged and does not stop the bot.
func (b *Bot) Run(ctx context.Context, c *Client) {
	var offset int64
	backoff := time.Second
	slog.Info("telegram bot started")
	for ctx.Err() == nil {
		ups, err := c.GetUpdates(ctx, offset, 30)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			slog.Error("telegram: get updates", "err", err, "retry_in", backoff.String())
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, time.Minute)
			continue
		}
		backoff = time.Second
		for _, u := range ups {
			offset = u.UpdateID + 1 // confirms this update so Telegram won't resend it
			if err := b.Handle(ctx, u); err != nil {
				slog.Error("telegram: handle update", "update", u.UpdateID, "err", err)
			}
		}
	}
}
