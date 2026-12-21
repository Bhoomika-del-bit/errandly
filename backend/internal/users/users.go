// Package users lists runners (sign-in and profiles come later).
package users

import (
	"net/http"

	"github.com/bhoomikarai/errandly/backend/internal/httpx"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Runner struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	City       *string `json:"city"`
	TrustTier  int     `json:"trust_tier"`
	Gender     *string `json:"gender"`
	IsVerified bool    `json:"is_verified"`
}

// Register adds GET /api/runners.
func Register(mux *http.ServeMux, pool *pgxpool.Pool) {
	mux.HandleFunc("GET /api/runners", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `
			SELECT id, name, city, trust_tier, gender, is_verified
			FROM users WHERE role = 'runner' ORDER BY trust_tier DESC, name`)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not load runners")
			return
		}
		defer rows.Close()
		out := []Runner{}
		for rows.Next() {
			var u Runner
			if err := rows.Scan(&u.ID, &u.Name, &u.City, &u.TrustTier, &u.Gender, &u.IsVerified); err != nil {
				httpx.Error(w, http.StatusInternalServerError, "could not load runners")
				return
			}
			out = append(out, u)
		}
		httpx.JSON(w, http.StatusOK, out)
	})
}
