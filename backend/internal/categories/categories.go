// Package categories holds errand categories. Each category defines its own form
// fields as data (stored as JSON in the database), and the same definition is used
// to draw the form in the browser and to validate answers on the server.
package categories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Trust tiers a runner can hold. A category sets the lowest tier allowed to take it.
const (
	TierBasic      = 0 // phone verified
	TierIDVerified = 1
	TierBackground = 2 // background checked
)

var TierNames = map[int]string{TierBasic: "Basic", TierIDVerified: "ID verified", TierBackground: "Background verified"}

type Field struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"` // text | textarea | phone | number | select | checkbox | datetime
	Required bool     `json:"required,omitempty"`
	Options  []string `json:"options,omitempty"`
	Help     string   `json:"help,omitempty"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
}

type Category struct {
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	MinTrustTier int     `json:"min_trust_tier"`
	ProofType    string  `json:"proof_type"`
	Fields       []Field `json:"fields"`
}

var ErrNotFound = errors.New("category not found")

var phoneRe = regexp.MustCompile(`^\+?[0-9 ()-]{7,20}$`)

const maxTextLen = 2000

// ValidateDetails checks answers against the category's fields.
// It returns field key -> message for every problem; an empty map means valid.
func (c Category) ValidateDetails(details map[string]any) map[string]string {
	errs := map[string]string{}
	known := map[string]Field{}
	for _, f := range c.Fields {
		known[f.Key] = f
	}
	for key := range details {
		if _, ok := known[key]; !ok {
			errs[key] = "not a field of " + c.Name
		}
	}

	for _, f := range c.Fields {
		v, present := details[f.Key]
		if !present || v == nil || v == "" || v == false {
			if f.Required {
				if f.Type == "checkbox" {
					errs[f.Key] = "Tick this box to continue"
				} else {
					errs[f.Key] = "This is required"
				}
			}
			continue
		}
		if msg := checkValue(f, v); msg != "" {
			errs[f.Key] = msg
		}
	}
	return errs
}

func checkValue(f Field, v any) string {
	switch f.Type {
	case "text", "textarea", "phone":
		s, ok := v.(string)
		if !ok {
			return "Must be text"
		}
		if len(s) > maxTextLen {
			return fmt.Sprintf("Keep this under %d characters", maxTextLen)
		}
		if f.Type == "phone" && !phoneRe.MatchString(strings.TrimSpace(s)) {
			return "Enter a phone number, for example +91 98765 43210"
		}
	case "number":
		n, ok := v.(float64) // encoding/json decodes every number as float64
		if !ok {
			return "Must be a number"
		}
		if f.Min != nil && n < *f.Min {
			return fmt.Sprintf("Must be at least %g", *f.Min)
		}
		if f.Max != nil && n > *f.Max {
			return fmt.Sprintf("Must be at most %g", *f.Max)
		}
	case "select":
		s, ok := v.(string)
		if !ok {
			return "Pick one of the options"
		}
		for _, o := range f.Options {
			if o == s {
				return ""
			}
		}
		return "Pick one of the options"
	case "checkbox":
		if _, ok := v.(bool); !ok {
			return "Must be true or false"
		}
	case "datetime":
		s, ok := v.(string)
		if !ok {
			return "Enter a date and time"
		}
		if _, err := time.Parse("2006-01-02T15:04", s); err != nil {
			if _, err := time.Parse(time.RFC3339, s); err != nil {
				return "Enter a date and time"
			}
		}
	default:
		return "Unknown field type " + f.Type
	}
	return ""
}

// Store reads categories from Postgres.
type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const columns = `slug, name, description, min_trust_tier, proof_type, fields`

func scan(row pgx.Row) (Category, error) {
	var c Category
	var raw []byte
	if err := row.Scan(&c.Slug, &c.Name, &c.Description, &c.MinTrustTier, &c.ProofType, &raw); err != nil {
		return Category{}, err
	}
	if err := json.Unmarshal(raw, &c.Fields); err != nil {
		return Category{}, fmt.Errorf("category %s fields: %w", c.Slug, err)
	}
	return c, nil
}

func (s *Store) List(ctx context.Context) ([]Category, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM categories ORDER BY sort_order, slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Get(ctx context.Context, slug string) (Category, error) {
	c, err := scan(s.pool.QueryRow(ctx, `SELECT `+columns+` FROM categories WHERE slug = $1`, slug))
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

// Register adds GET /api/categories.
func Register(mux *http.ServeMux, s *Store) {
	mux.HandleFunc("GET /api/categories", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.List(r.Context())
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not load categories")
			return
		}
		httpx.JSON(w, http.StatusOK, list)
	})
}
