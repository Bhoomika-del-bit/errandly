package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bhoomikarai/errandly/backend/internal/assistant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGStore keeps conversations and Telegram customers in Postgres.
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

func (s *PGStore) Load(ctx context.Context, chatID int64) (Conversation, error) {
	var turns, draft []byte
	c := Conversation{ChatID: chatID}
	err := s.pool.QueryRow(ctx,
		`SELECT turns, draft, updated_at FROM bot_conversations WHERE chat_id = $1`, chatID).
		Scan(&turns, &draft, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(turns, &c.Turns); err != nil {
		return c, fmt.Errorf("conversation %d turns: %w", chatID, err)
	}
	if len(draft) > 0 {
		var d assistant.Draft
		if err := json.Unmarshal(draft, &d); err != nil {
			return c, fmt.Errorf("conversation %d draft: %w", chatID, err)
		}
		c.Draft = &d
	}
	return c, nil
}

func (s *PGStore) Save(ctx context.Context, c Conversation) error {
	turns, err := json.Marshal(c.Turns)
	if err != nil {
		return err
	}
	var draft *string
	if c.Draft != nil {
		b, err := json.Marshal(c.Draft)
		if err != nil {
			return err
		}
		str := string(b)
		draft = &str
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO bot_conversations (chat_id, turns, draft, updated_at)
		VALUES ($1, $2::jsonb, $3::jsonb, now())
		ON CONFLICT (chat_id) DO UPDATE
		SET turns = EXCLUDED.turns, draft = EXCLUDED.draft, updated_at = now()`,
		c.ChatID, string(turns), draft)
	return err
}

func (s *PGStore) Reset(ctx context.Context, chatID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM bot_conversations WHERE chat_id = $1`, chatID)
	return err
}

// EnsureTelegramCustomer returns the customer account for a Telegram chat,
// creating it on first use.
func (s *PGStore) EnsureTelegramCustomer(ctx context.Context, chatID int64, name string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (name, email, role, telegram_chat_id)
		VALUES ($1, 'telegram-' || ($2::bigint)::text || '@errandly.local', 'customer', $2::bigint)
		ON CONFLICT (telegram_chat_id) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, name, chatID).Scan(&id)
	return id, err
}
