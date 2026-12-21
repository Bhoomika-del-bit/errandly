package tasks

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"

	"github.com/bhoomikarai/errandly/backend/internal/categories"
	"github.com/bhoomikarai/errandly/backend/internal/httpx"
)

// CategoryGetter is the part of the categories store the task handler needs.
type CategoryGetter interface {
	Get(ctx context.Context, slug string) (categories.Category, error)
}

type Handler struct {
	store      *Store
	categories CategoryGetter
}

func NewHandler(store *Store, cats CategoryGetter) *Handler {
	return &Handler{store: store, categories: cats}
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)

// Register adds the task routes (Go 1.22+ method-and-path patterns).
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tasks", h.create)
	mux.HandleFunc("GET /api/tasks", h.list)
	mux.HandleFunc("GET /api/tasks/nearby", h.nearby)
	mux.HandleFunc("GET /api/tasks/{id}", h.get)
	mux.HandleFunc("PATCH /api/tasks/{id}/status", h.updateStatus)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}
	cat, err := h.categories.Get(r.Context(), in.Category)
	if errors.Is(err, categories.ErrNotFound) {
		httpx.Error(w, http.StatusBadRequest, "unknown category "+in.Category)
		return
	}
	if err != nil {
		serverError(w, "get category", err)
		return
	}
	if fieldErrs := cat.ValidateDetails(in.Details); len(fieldErrs) > 0 {
		httpx.JSON(w, http.StatusBadRequest, map[string]any{
			"error":  "Some answers need fixing",
			"fields": fieldErrs,
		})
		return
	}
	t, err := h.store.Create(r.Context(), in)
	if err != nil {
		serverError(w, "create task", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tasks, err := h.store.List(r.Context(), ListFilter{
		Status:     q.Get("status"),
		City:       q.Get("city"),
		CustomerID: q.Get("customer_id"),
		Limit:      intParam(q.Get("limit"), 50, 1, 200),
	})
	if err != nil {
		serverError(w, "list tasks", err)
		return
	}
	httpx.JSON(w, http.StatusOK, tasks)
}

func (h *Handler) nearby(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, err1 := strconv.ParseFloat(q.Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(q.Get("lng"), 64)
	if err1 != nil || err2 != nil {
		httpx.Error(w, http.StatusBadRequest, "lat and lng are required numbers")
		return
	}
	radiusKm := intParam(q.Get("radius_km"), 5, 1, 50)
	var runnerID *string
	if id := q.Get("runner_id"); id != "" {
		if !uuidRe.MatchString(id) {
			httpx.Error(w, http.StatusBadRequest, "invalid runner_id")
			return
		}
		runnerID = &id
	}
	tasks, err := h.store.Nearby(r.Context(), lat, lng, float64(radiusKm)*1000, intParam(q.Get("limit"), 20, 1, 100), runnerID)
	if err != nil {
		serverError(w, "nearby tasks", err)
		return
	}
	httpx.JSON(w, http.StatusOK, tasks)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidRe.MatchString(id) {
		httpx.Error(w, http.StatusBadRequest, "invalid task id")
		return
	}
	d, err := h.store.Get(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		serverError(w, "get task", err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidRe.MatchString(id) {
		httpx.Error(w, http.StatusBadRequest, "invalid task id")
		return
	}
	var in StatusInput
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.Status == StatusAccepted && (in.RunnerID == nil || !uuidRe.MatchString(*in.RunnerID)) {
		httpx.Error(w, http.StatusBadRequest, "runner_id is required to accept a task")
		return
	}
	t, err := h.store.UpdateStatus(r.Context(), id, in)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrInvalidTransition):
		httpx.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotEligible):
		httpx.Error(w, http.StatusForbidden, err.Error())
	case err != nil:
		serverError(w, "update status", err)
	default:
		httpx.JSON(w, http.StatusOK, t)
	}
}

func serverError(w http.ResponseWriter, op string, err error) {
	slog.Error(op, "err", err)
	httpx.Error(w, http.StatusInternalServerError, "something went wrong")
}

// intParam parses s as an int, falling back to def and clamping to [min, max].
func intParam(s string, def, min, max int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
