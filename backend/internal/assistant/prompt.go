package assistant

import (
	"fmt"
	"strings"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/areas"
	"github.com/bhoomikarai/errandly/backend/internal/categories"
)

// systemPrompt describes the categories, their fields and the known areas,
// so the model can map a message onto them. Built from data, so a new
// category in the database is understood without changing this code.
func systemPrompt(cats []categories.Category, now time.Time) string {
	var b strings.Builder
	b.WriteString(`You help people post errands on Errandly, where a verified local student does a task in another city.
Read the conversation and fill in the errand. Rules:
- Use only facts the user gave. Never invent names, phone numbers, flight numbers, times, prices or addresses.
- Leave a value empty when the user hasn't given it.
- category must be one of the slugs below, or "unknown" if it isn't clear yet.
- area must be one of the area keys below, or "unknown". Pick the closest listed area to the place mentioned.
- deadline: when the errand must be done, as YYYY-MM-DDTHH:MM in Indian Standard Time, or empty. Resolve words like "tomorrow" or "the 28th" from today's date.
- For details, return {key, value} pairs using only the keys of the chosen category. Values are strings: for select fields use one of the listed options exactly; for checkboxes use "true" only if the user clearly said yes; for numbers use digits only.
- Never set a checkbox to "true" because it seems likely. In particular, only confirm that an office allows a representative if the user said so.
- question: if anything required is still missing, ask ONE short, friendly question about the most important missing item, in the same language the user writes in. If nothing is missing, leave it empty.
- title: a short summary of the task in under 80 characters, written as an instruction to the runner.
`)
	fmt.Fprintf(&b, "\nToday is %s (Indian Standard Time).\n", now.Format("Monday 2 January 2006, 15:04"))

	b.WriteString("\nCategories:\n")
	for _, c := range cats {
		fmt.Fprintf(&b, "- %s (%s): %s\n", c.Slug, c.Name, c.Description)
		for _, f := range c.Fields {
			req := "optional"
			if f.Required {
				req = "required"
			}
			line := fmt.Sprintf("    - %s [%s, %s]: %s", f.Key, f.Type, req, f.Label)
			if len(f.Options) > 0 {
				line += " Options: " + strings.Join(f.Options, " | ")
			}
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("\nAreas:\n")
	for _, a := range areas.All {
		fmt.Fprintf(&b, "- %s: %s\n", a.Key, a.Label)
	}
	b.WriteString("\nAlso always needed: a title, an area and a budget in rupees.\n")
	return b.String()
}

// responseSchema is the JSON Schema the model's answer must follow.
func responseSchema(cats []categories.Category) map[string]any {
	slugs := []string{"unknown"}
	for _, c := range cats {
		slugs = append(slugs, c.Slug)
	}
	str := map[string]any{"type": "string"}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"category":          map[string]any{"type": "string", "enum": slugs},
			"title":             str,
			"description":       str,
			"area":              map[string]any{"type": "string", "enum": append([]string{"unknown"}, areas.Keys()...)},
			"address":           str,
			"deadline":          str,
			"budget_rupees":     map[string]any{"type": []string{"number", "null"}},
			"women_runner_only": map[string]any{"type": "boolean"},
			"details": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":       "object",
					"properties": map[string]any{"key": str, "value": str},
					"required":   []string{"key", "value"},
				},
			},
			"question": str,
		},
		"required": []string{"category", "title", "description", "area", "address", "deadline",
			"budget_rupees", "women_runner_only", "details", "question"},
	}
}
