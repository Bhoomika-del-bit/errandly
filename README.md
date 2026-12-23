# Errandly

Your trusted person in another city. Post an errand (meet your parents at the airport, submit papers at a government office, check a flat before you rent it, book a table) and a verified local student completes it for pay.

**Stack:** Go (standard library HTTP + pgx) · PostgreSQL + PostGIS · Redis · React + TypeScript (Next.js 15) · Tailwind CSS · Docker

## What works today

- **AI assistant (Gemini):** describe an errand in plain words, on Telegram or on the website, and it picks the category and fills in the form. Gemini returns JSON that follows a set schema (structured output), and the Go server never trusts it blindly: every value is converted to the field's type and checked with the same rules as the web form. Invalid or made-up values are dropped and asked for again, and a "the office allows a representative" box is never ticked unless the user said so
- **Telegram bot:** chat with it, it asks one follow-up question at a time, shows a summary with **Post errand / Change something / Start over** buttons, and posts the errand under that Telegram user's own customer account. Conversations are kept in Postgres, so the bot remembers the chat across restarts. It uses long polling, so it runs on a laptop with no public URL

- REST API for errands: create, list and filter, get with a full status timeline, and a nearby search ranked by distance (PostGIS `ST_DWithin` on a GIST index)
- **Eight errand categories**, each with its own form defined as data in the database (elder assistance, government office help, property checks, pickups, bookings, gifts, vehicle help, other). The same definition draws the form in the browser and validates the answers in Go, so a new category needs no new code
- **Runner trust tiers** (basic, ID verified, background verified): each category sets the lowest tier allowed, and customers can ask for a woman runner. The rules are enforced twice, in the nearby-search SQL and again inside the accept transaction
- Government errands require the customer to confirm the office accepts a representative, since some services need the applicant in person
- A strict status flow (`posted → accepted → in_progress → proof_uploaded → completed`, with cancel), enforced in one place and unit tested
- Row locking (`SELECT … FOR UPDATE`) so two runners can never accept the same errand
- Money stored in paise (integers), never floats
- Database migrations embedded in the binary and applied on start-up
- Web app: home page, errand list with filters, post-an-errand form, errand page with a route-style progress timeline, and a runner view of nearby errands with Accept

## Run it on your laptop

You need **Go 1.23+**, **Node 20+** and **Docker Desktop**.

```bash
# 1. Start Postgres (with PostGIS) and Redis
docker compose up -d db redis

# 2. Start the API (first time: download the Postgres driver)
cd backend
go mod tidy
go run ./cmd/api            # http://localhost:8080/health -> {"status":"ok"}

# 3. In a second terminal, start the web app
cd frontend
cp .env.example .env.local
npm install
npm run dev                 # http://localhost:3000
```

The first start loads demo data: one customer, three runners in Pune at different trust tiers, and two open errands (a restaurant booking and an elder-assistance airport pickup). In the runner view, switch between runners to see which errands each may take.
Until sign-in is built, the web app acts as these demo users.

Run the backend tests with `cd backend && go test ./...`. The assistant and bot tests use stand-ins for Gemini and Telegram, so they need no keys.

## Turn on the AI assistant and Telegram bot

1. **Gemini key:** go to [aistudio.google.com](https://aistudio.google.com), sign in, click **Get API key**, then **Create API key**.
2. **Telegram bot:** in Telegram, open a chat with **@BotFather**, send `/newbot`, choose a display name and a username ending in `bot` (for example `errandly_bhoomika_bot`). It replies with a token.
3. In the `backend` folder, copy `.env.example` to `.env` (Command Prompt: `copy .env.example .env`) and paste both values after the `=` signs. `.env` is git-ignored, so the keys never reach GitHub.
4. Restart the API (`go run ./cmd/api`). You should see `AI assistant on` and `telegram bot started`.
5. Open your bot in Telegram, send `/start`, then describe an errand. On the website, use **Describe it in your own words** on the Post an errand page.

The bot works only while the API is running on your laptop.

## API

| Method | Path | What it does |
|---|---|---|
| GET | `/health` | API and database check |
| POST | `/api/assist` | `{"message": "..."}` → the errand understood, what's still missing, and the next question (`503` without a Gemini key) |
| POST | `/api/tasks` | Create an errand; `400` with per-field messages if the category's answers are invalid |
| GET | `/api/tasks?status=&city=&customer_id=&limit=` | List errands, newest first |
| GET | `/api/categories` | Categories with their form fields, trust tier and proof type |
| GET | `/api/runners` | Runners with their trust tier (demo, until sign-in) |
| GET | `/api/tasks/nearby?lat=&lng=&radius_km=&runner_id=` | Open errands near a point, closest first; with `runner_id`, only ones that runner may take |
| GET | `/api/tasks/{id}` | One errand with its status timeline |
| PATCH | `/api/tasks/{id}/status` | Move to the next status (`runner_id` required to accept); `409` if the move isn't allowed, `403` if the runner isn't eligible |

## Project layout

```
backend/
  cmd/api/main.go            server start-up, routes, graceful shutdown
  internal/config            environment settings
  internal/db                connection pool + embedded SQL migrations
  internal/httpx             JSON helpers, CORS, logging, panic recovery
  internal/assistant         Gemini client, prompt built from the categories, checking of the model's answer, tests
  internal/bot               Telegram client, conversation flow, Postgres store, tests
  internal/areas             places errands can be posted in
  internal/categories        categories, form-field validation, tests
  internal/users             runner list
  internal/tasks             model, status and eligibility rules, SQL store, handlers, tests
frontend/src/
  app/                       pages: /, /tasks, /tasks/new, /tasks/[id], /runner
  components/                DynamicFields (draws a category's form), RouteTimeline, TaskRow, CategoryList
  lib/                       typed API client, formatting helpers
docker-compose.yml           Postgres + PostGIS, Redis, API
```

## Next up

1. Sign-in with roles (customer, runner, admin), using JWT; link a Telegram chat to a website account
2. Live updates over WebSockets (Redis pub/sub)
3. Handoff code, live location and SOS for elder errands; proof upload by category
4. Razorpay test-mode payments held until completion, ratings
5. Admin panel for runner verification, GitHub Actions CI, and deployment
