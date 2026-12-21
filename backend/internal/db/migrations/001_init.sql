-- Core schema for Errandly.
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    email       TEXT NOT NULL UNIQUE,
    phone       TEXT,
    role        TEXT NOT NULL CHECK (role IN ('customer', 'runner', 'admin')),
    city        TEXT,
    location    GEOGRAPHY(POINT, 4326),          -- runner's current/home location
    is_verified BOOLEAN NOT NULL DEFAULT false,  -- runners are verified by an admin
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX users_location_idx ON users USING GIST (location);

CREATE TABLE tasks (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id  UUID NOT NULL REFERENCES users(id),
    runner_id    UUID REFERENCES users(id),
    task_type    TEXT NOT NULL CHECK (task_type IN
                   ('restaurant_booking', 'ticket_pickup', 'document_pickup', 'other')),
    title        TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    city         TEXT NOT NULL,
    address      TEXT NOT NULL DEFAULT '',
    location     GEOGRAPHY(POINT, 4326),
    deadline     TIMESTAMPTZ,
    budget_paise INTEGER NOT NULL CHECK (budget_paise >= 0),  -- money stored in paise, never floats
    status       TEXT NOT NULL DEFAULT 'posted' CHECK (status IN
                   ('posted', 'accepted', 'in_progress', 'proof_uploaded', 'completed', 'cancelled')),
    raw_request  TEXT,  -- the original chat message, kept for the AI step
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX tasks_status_city_idx ON tasks (status, city);
CREATE INDEX tasks_location_idx ON tasks USING GIST (location);

-- Every status change is recorded, which gives the UI its timeline.
CREATE TABLE task_events (
    id          BIGSERIAL PRIMARY KEY,
    task_id     UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status   TEXT NOT NULL,
    actor_id    UUID REFERENCES users(id),
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX task_events_task_idx ON task_events (task_id, created_at);

CREATE TABLE payments (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id           UUID NOT NULL REFERENCES tasks(id),
    amount_paise      INTEGER NOT NULL CHECK (amount_paise > 0),
    status            TEXT NOT NULL DEFAULT 'created' CHECK (status IN
                        ('created', 'held', 'released', 'refunded')),
    provider_order_id TEXT UNIQUE,  -- Razorpay order id; UNIQUE prevents double processing
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ratings (
    id         BIGSERIAL PRIMARY KEY,
    task_id    UUID NOT NULL REFERENCES tasks(id),
    from_user  UUID NOT NULL REFERENCES users(id),
    to_user    UUID NOT NULL REFERENCES users(id),
    score      SMALLINT NOT NULL CHECK (score BETWEEN 1 AND 5),
    comment    TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (task_id, from_user)
);
