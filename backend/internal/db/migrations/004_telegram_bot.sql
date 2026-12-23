-- Telegram bot: each Telegram user gets a customer account, and each chat's
-- conversation is kept so the bot can ask follow-up questions across messages.
ALTER TABLE users ADD COLUMN telegram_chat_id BIGINT UNIQUE;

CREATE TABLE bot_conversations (
    chat_id    BIGINT PRIMARY KEY,
    turns      JSONB NOT NULL DEFAULT '[]',  -- recent messages, both sides
    draft      JSONB,                        -- the errand once everything is filled in
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
