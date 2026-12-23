// Package areas lists the places errands can be posted in until a map picker exists.
// Keep this list in sync with AREAS in frontend/src/lib/format.ts.
package areas

import "strings"

type Area struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	City  string  `json:"city"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

var All = []Area{
	{"koregaon-park-pune", "Koregaon Park, Pune", "Pune", 18.5362, 73.8936},
	{"shivajinagar-pune", "Shivajinagar, Pune", "Pune", 18.5308, 73.8475},
	{"baner-pune", "Baner, Pune", "Pune", 18.559, 73.7868},
	{"pune-airport", "Pune Airport, Lohegaon", "Pune", 18.5822, 73.9197},
	{"pune-station", "Pune Railway Station", "Pune", 18.5289, 73.8744},
	{"indiranagar-bengaluru", "Indiranagar, Bengaluru", "Bengaluru", 12.9784, 77.6408},
	{"koramangala-bengaluru", "Koramangala, Bengaluru", "Bengaluru", 12.9352, 77.6245},
	{"shantinagar-bengaluru", "Shantinagar, Bengaluru", "Bengaluru", 12.9569, 77.5997},
	{"majestic-bengaluru", "Majestic (KSR Station), Bengaluru", "Bengaluru", 12.9767, 77.5713},
	{"bengaluru-airport", "Kempegowda Airport, Bengaluru", "Bengaluru", 13.1986, 77.7066},
	{"banjara-hills-hyderabad", "Banjara Hills, Hyderabad", "Hyderabad", 17.4126, 78.4482},
}

// ByKey finds an area by its key (case-insensitive).
func ByKey(key string) (Area, bool) {
	for _, a := range All {
		if strings.EqualFold(a.Key, strings.TrimSpace(key)) {
			return a, true
		}
	}
	return Area{}, false
}

func Keys() []string {
	out := make([]string, len(All))
	for i, a := range All {
		out[i] = a.Key
	}
	return out
}
