package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Columns selected for every task; lat/lng are read back out of the PostGIS point.
const taskColumns = `id, customer_id, runner_id, category, title, description, city, address,
	ST_Y(location::geometry), ST_X(location::geometry),
	deadline, budget_paise, status, raw_request, details, women_runner_only, created_at, updated_at`

func scanTask(row pgx.Row, extra ...any) (Task, error) {
	var t Task
	var details []byte
	dest := []any{&t.ID, &t.CustomerID, &t.RunnerID, &t.Category, &t.Title, &t.Description,
		&t.City, &t.Address, &t.Lat, &t.Lng, &t.Deadline, &t.BudgetPaise, &t.Status,
		&t.RawRequest, &details, &t.WomenRunnerOnly, &t.CreatedAt, &t.UpdatedAt}
	if err := row.Scan(append(dest, extra...)...); err != nil {
		return Task{}, err
	}
	t.Details = map[string]any{}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &t.Details); err != nil {
			return Task{}, fmt.Errorf("task %s details: %w", t.ID, err)
		}
	}
	return t, nil
}

// Create inserts a task and its first "posted" event in one transaction.
func (s *Store) Create(ctx context.Context, in CreateInput) (Task, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback(ctx) // no-op after Commit

	details, err := json.Marshal(in.Details)
	if err != nil {
		return Task{}, err
	}
	if in.Details == nil {
		details = []byte("{}")
	}
	row := tx.QueryRow(ctx, `
		INSERT INTO tasks (customer_id, category, title, description, city, address, location,
		                   deadline, budget_paise, raw_request, details, women_runner_only)
		VALUES ($1, $2, $3, $4, $5, $6,
		        CASE WHEN $7::float8 IS NULL THEN NULL
		             ELSE ST_SetSRID(ST_MakePoint($8::float8, $7::float8), 4326)::geography END,
		        $9, $10, $11, $12::jsonb, $13)
		RETURNING `+taskColumns,
		in.CustomerID, in.Category, in.Title, in.Description, in.City, in.Address,
		in.Lat, in.Lng, in.Deadline, in.BudgetPaise, in.RawRequest, string(details), in.WomenRunnerOnly)
	t, err := scanTask(row)
	if err != nil {
		return Task{}, fmt.Errorf("insert task: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO task_events (task_id, from_status, to_status, actor_id, note)
		 VALUES ($1, NULL, 'posted', $2, 'Task created')`, t.ID, in.CustomerID); err != nil {
		return Task{}, err
	}
	return t, tx.Commit(ctx)
}

type ListFilter struct {
	Status     string
	City       string
	CustomerID string
	Limit      int
}

func (s *Store) List(ctx context.Context, f ListFilter) ([]Task, error) {
	var where []string
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Status != "" {
		add("status = $%d", f.Status)
	}
	if f.City != "" {
		add("lower(city) = lower($%d)", f.City)
	}
	if f.CustomerID != "" {
		add("customer_id = $%d", f.CustomerID)
	}
	q := "SELECT " + taskColumns + " FROM tasks"
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, f.Limit)
	q += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Nearby returns open tasks within radiusM metres of a point, closest first.
// The GIST index on tasks.location makes ST_DWithin fast. When runnerID is set,
// only errands that runner is allowed to take are returned (trust tier and
// women-runner rules, the same ones CheckEligibility applies on accept).
func (s *Store) Nearby(ctx context.Context, lat, lng, radiusM float64, limit int, runnerID *string) ([]Task, error) {
	rows, err := s.pool.Query(ctx, `
		WITH p AS (SELECT ST_SetSRID(ST_MakePoint($2, $1), 4326)::geography AS g)
		SELECT `+taskColumns+`, ST_Distance(location, p.g)
		FROM tasks, p
		WHERE status = 'posted' AND location IS NOT NULL AND ST_DWithin(location, p.g, $3)
		  AND ($5::uuid IS NULL OR EXISTS (
		        SELECT 1 FROM users r JOIN categories c ON c.slug = tasks.category
		        WHERE r.id = $5::uuid AND r.role = 'runner' AND r.is_verified
		          AND r.trust_tier >= c.min_trust_tier
		          AND (NOT tasks.women_runner_only OR r.gender = 'female')))
		ORDER BY ST_Distance(location, p.g)
		LIMIT $4`, lat, lng, radiusM, limit, runnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var dist float64
		t, err := scanTask(rows, &dist)
		if err != nil {
			return nil, err
		}
		t.DistanceM = &dist
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (TaskDetail, error) {
	t, err := scanTask(s.pool.QueryRow(ctx, "SELECT "+taskColumns+" FROM tasks WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return TaskDetail{}, ErrNotFound
	}
	if err != nil {
		return TaskDetail{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, from_status, to_status, actor_id, note, created_at
		FROM task_events WHERE task_id = $1 ORDER BY created_at, id`, id)
	if err != nil {
		return TaskDetail{}, err
	}
	defer rows.Close()
	d := TaskDetail{Task: t, Events: []Event{}}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.FromStatus, &e.ToStatus, &e.ActorID, &e.Note, &e.CreatedAt); err != nil {
			return TaskDetail{}, err
		}
		d.Events = append(d.Events, e)
	}
	return d, rows.Err()
}

// UpdateStatus moves a task to a new status if the rules allow it.
// SELECT ... FOR UPDATE locks the row, so two runners accepting the same task
// at the same moment cannot both succeed.
func (s *Store) UpdateStatus(ctx context.Context, id string, in StatusInput) (Task, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback(ctx)

	var current Status
	err = tx.QueryRow(ctx, `SELECT status FROM tasks WHERE id = $1 FOR UPDATE`, id).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, err
	}
	if !CanTransition(current, in.Status) {
		return Task{}, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, current, in.Status)
	}
	if in.Status == StatusAccepted {
		if err := checkRunner(ctx, tx, id, *in.RunnerID); err != nil {
			return Task{}, err
		}
	}

	row := tx.QueryRow(ctx, `
		UPDATE tasks
		SET status = $2,
		    runner_id = CASE WHEN $2 = 'accepted' THEN $3::uuid ELSE runner_id END,
		    updated_at = now()
		WHERE id = $1
		RETURNING `+taskColumns, id, in.Status, in.RunnerID)
	t, err := scanTask(row)
	if err != nil {
		return Task{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO task_events (task_id, from_status, to_status, actor_id, note)
		VALUES ($1, $2, $3, $4, $5)`, id, current, in.Status, in.ActorID, in.Note); err != nil {
		return Task{}, err
	}
	return t, tx.Commit(ctx)
}

// checkRunner loads the runner and the errand's requirements inside the
// accepting transaction and applies CheckEligibility.
func checkRunner(ctx context.Context, tx pgx.Tx, taskID, runnerID string) error {
	var r Runner
	var minTier int
	var womenOnly bool
	err := tx.QueryRow(ctx, `
		SELECT u.role, u.is_verified, u.trust_tier, u.gender, c.min_trust_tier, t.women_runner_only
		FROM tasks t
		JOIN categories c ON c.slug = t.category
		JOIN users u ON u.id = $2::uuid
		WHERE t.id = $1`, taskID, runnerID).Scan(&r.Role, &r.IsVerified, &r.TrustTier, &r.Gender, &minTier, &womenOnly)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: runner not found", ErrNotEligible)
	}
	if err != nil {
		return err
	}
	return CheckEligibility(r, minTier, womenOnly)
}
