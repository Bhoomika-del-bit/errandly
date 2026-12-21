// Package tasks holds the task model, its status rules, storage and HTTP handlers.
package tasks

import (
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	StatusPosted        Status = "posted"
	StatusAccepted      Status = "accepted"
	StatusInProgress    Status = "in_progress"
	StatusProofUploaded Status = "proof_uploaded"
	StatusCompleted     Status = "completed"
	StatusCancelled     Status = "cancelled"
)

// transitions lists, for each status, the statuses a task may move to next.
// Keeping this in one place makes the rules easy to test and explain.
var transitions = map[Status][]Status{
	StatusPosted:        {StatusAccepted, StatusCancelled},
	StatusAccepted:      {StatusInProgress, StatusCancelled},
	StatusInProgress:    {StatusProofUploaded},
	StatusProofUploaded: {StatusCompleted, StatusInProgress}, // customer can reject the proof
	StatusCompleted:     {},
	StatusCancelled:     {},
}

var ErrInvalidTransition = errors.New("invalid status transition")
var ErrNotFound = errors.New("task not found")
var ErrNotEligible = errors.New("runner not eligible")

// CanTransition reports whether a task may move from one status to another.
func CanTransition(from, to Status) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

type Task struct {
	ID              string         `json:"id"`
	CustomerID      string         `json:"customer_id"`
	RunnerID        *string        `json:"runner_id"`
	Category        string         `json:"category"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	City            string         `json:"city"`
	Address         string         `json:"address"`
	Lat             *float64       `json:"lat"`
	Lng             *float64       `json:"lng"`
	Deadline        *time.Time     `json:"deadline"`
	BudgetPaise     int            `json:"budget_paise"`
	Status          Status         `json:"status"`
	RawRequest      *string        `json:"raw_request"`
	Details         map[string]any `json:"details"`
	WomenRunnerOnly bool           `json:"women_runner_only"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DistanceM       *float64       `json:"distance_m,omitempty"` // only set by the nearby search
}

type Event struct {
	ID         int64     `json:"id"`
	FromStatus *string   `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	ActorID    *string   `json:"actor_id"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}

type TaskDetail struct {
	Task
	Events []Event `json:"events"`
}

type CreateInput struct {
	CustomerID  string     `json:"customer_id"`
	Category    string     `json:"category"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	City        string     `json:"city"`
	Address     string     `json:"address"`
	Lat         *float64   `json:"lat"`
	Lng         *float64   `json:"lng"`
	Deadline    *time.Time `json:"deadline"`
	BudgetPaise int        `json:"budget_paise"`
	RawRequest  *string    `json:"raw_request"`
	// Answers to the category's own fields, checked against its definition.
	Details         map[string]any `json:"details"`
	WomenRunnerOnly bool           `json:"women_runner_only"`
}

// Validate returns a user-readable message, or "" when the input is fine.
func (in CreateInput) Validate() string {
	switch {
	case in.CustomerID == "":
		return "customer_id is required"
	case in.Category == "":
		return "category is required"
	case len(in.Title) < 3:
		return "title must be at least 3 characters"
	case in.City == "":
		return "city is required"
	case in.BudgetPaise < 0:
		return "budget_paise cannot be negative"
	case (in.Lat == nil) != (in.Lng == nil):
		return "send both lat and lng, or neither"
	case in.Lat != nil && (*in.Lat < -90 || *in.Lat > 90 || *in.Lng < -180 || *in.Lng > 180):
		return "lat/lng out of range"
	}
	return ""
}

type StatusInput struct {
	Status   Status  `json:"status"`
	ActorID  *string `json:"actor_id"`
	RunnerID *string `json:"runner_id"` // required when accepting
	Note     string  `json:"note"`
}

// Runner holds what decides whether a runner may take an errand.
type Runner struct {
	Role       string
	IsVerified bool
	TrustTier  int
	Gender     *string
}

// CheckEligibility returns nil if the runner may accept an errand that needs
// minTier and (optionally) a woman runner, or ErrNotEligible with the reason.
// The same rules are applied in SQL by the nearby search.
func CheckEligibility(r Runner, minTier int, womenOnly bool) error {
	switch {
	case r.Role != "runner":
		return fmt.Errorf("%w: this account is not a runner", ErrNotEligible)
	case !r.IsVerified:
		return fmt.Errorf("%w: runner is not verified yet", ErrNotEligible)
	case r.TrustTier < minTier:
		return fmt.Errorf("%w: this errand needs a higher trust level", ErrNotEligible)
	case womenOnly && (r.Gender == nil || *r.Gender != "female"):
		return fmt.Errorf("%w: the customer asked for a woman runner", ErrNotEligible)
	}
	return nil
}
