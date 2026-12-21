# Errandly

Your trusted person in another city. Post an errand (meet your parents at the airport, submit papers at a government office, check a flat before you rent it, book a table) and a verified local student completes it for pay.

**Stack:** Go (standard library HTTP + pgx) · PostgreSQL + PostGIS · Redis · React + TypeScript (Next.js 15) · Tailwind CSS · Docker

## What works today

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

Run the backend tests with `cd backend && go test ./...`.

## API

| Method | Path | What it does |
|---|---|---|
| GET | `/health` | API and database check |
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

1. Telegram bot and the Gemini step that turns a chat message into a structured errand of the right category
2. Sign-in with roles (customer, runner, admin), using JWT
3. Live updates over WebSockets (Redis pub/sub)
4. Handoff code, live location and SOS for elder errands; proof upload by category
5. Razorpay test-mode payments held until completion, ratings
6. Admin panel for runner verification, GitHub Actions CI, and deployment
