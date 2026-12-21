package categories

import "testing"

func f(v float64) *float64 { return &v }

var elder = Category{
	Slug: "elder_assist", Name: "Elder assistance", MinTrustTier: TierBackground,
	Fields: []Field{
		{Key: "person_name", Type: "text", Required: true},
		{Key: "meeting_point", Type: "select", Required: true, Options: []string{"Airport arrivals", "Their home"}},
		{Key: "meet_at", Type: "datetime", Required: true},
		{Key: "emergency_contact", Type: "phone", Required: true},
		{Key: "allowed", Type: "checkbox", Required: true},
		{Key: "people", Type: "number", Min: f(1), Max: f(10)},
	},
}

func valid() map[string]any {
	return map[string]any{
		"person_name": "Mr Rai", "meeting_point": "Airport arrivals", "meet_at": "2026-12-28T06:40",
		"emergency_contact": "+91 98765 43210", "allowed": true, "people": float64(2),
	}
}

func TestValidAnswersPass(t *testing.T) {
	if errs := elder.ValidateDetails(valid()); len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
}

func TestValidateDetailsErrors(t *testing.T) {
	cases := map[string]struct {
		change func(map[string]any)
		key    string
	}{
		"missing required":       {func(d map[string]any) { delete(d, "person_name") }, "person_name"},
		"empty required":         {func(d map[string]any) { d["person_name"] = "" }, "person_name"},
		"option not in list":     {func(d map[string]any) { d["meeting_point"] = "Moon" }, "meeting_point"},
		"bad datetime":           {func(d map[string]any) { d["meet_at"] = "tomorrow" }, "meet_at"},
		"bad phone":              {func(d map[string]any) { d["emergency_contact"] = "call me" }, "emergency_contact"},
		"required box unticked":  {func(d map[string]any) { d["allowed"] = false }, "allowed"},
		"number below min":       {func(d map[string]any) { d["people"] = float64(0) }, "people"},
		"number above max":       {func(d map[string]any) { d["people"] = float64(11) }, "people"},
		"number sent as text":    {func(d map[string]any) { d["people"] = "two" }, "people"},
		"unknown field rejected": {func(d map[string]any) { d["password"] = "x" }, "password"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d := valid()
			c.change(d)
			errs := elder.ValidateDetails(d)
			if _, ok := errs[c.key]; !ok || len(errs) != 1 {
				t.Fatalf("expected exactly one error on %q, got %v", c.key, errs)
			}
		})
	}
}
