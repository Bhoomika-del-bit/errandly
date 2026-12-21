package tasks

import "testing"

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to Status
		want     bool
	}{
		{StatusPosted, StatusAccepted, true},
		{StatusPosted, StatusCancelled, true},
		{StatusPosted, StatusCompleted, false}, // cannot skip steps
		{StatusAccepted, StatusInProgress, true},
		{StatusInProgress, StatusCancelled, false}, // no cancelling mid-errand
		{StatusProofUploaded, StatusCompleted, true},
		{StatusProofUploaded, StatusInProgress, true}, // proof rejected
		{StatusCompleted, StatusPosted, false},
		{StatusCancelled, StatusAccepted, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.want {
			t.Errorf("CanTransition(%s, %s) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestCreateInputValidate(t *testing.T) {
	lat, lng := 18.52, 73.85
	ok := CreateInput{CustomerID: "x", Category: "bookings", Title: "Pick up passes", City: "Pune", BudgetPaise: 20000}
	if msg := ok.Validate(); msg != "" {
		t.Fatalf("valid input rejected: %s", msg)
	}

	bad := ok
	bad.Category = ""
	if bad.Validate() == "" {
		t.Error("missing category accepted")
	}

	half := ok
	half.Lat = &lat
	if half.Validate() == "" {
		t.Error("lat without lng accepted")
	}

	both := ok
	both.Lat, both.Lng = &lat, &lng
	if msg := both.Validate(); msg != "" {
		t.Errorf("lat+lng rejected: %s", msg)
	}
}

func TestCheckEligibility(t *testing.T) {
	female, male := "female", "male"
	cases := []struct {
		name      string
		r         Runner
		minTier   int
		womenOnly bool
		ok        bool
	}{
		{"basic runner, basic errand", Runner{"runner", true, 0, &male}, 0, false, true},
		{"basic runner, elder errand", Runner{"runner", true, 0, &male}, 2, false, false},
		{"background runner, elder errand", Runner{"runner", true, 2, &female}, 2, false, true},
		{"unverified runner", Runner{"runner", false, 2, &female}, 0, false, false},
		{"customer account", Runner{"customer", true, 2, &female}, 0, false, false},
		{"woman requested, male runner", Runner{"runner", true, 2, &male}, 0, true, false},
		{"woman requested, gender unknown", Runner{"runner", true, 2, nil}, 0, true, false},
		{"woman requested, woman runner", Runner{"runner", true, 1, &female}, 1, true, true},
	}
	for _, c := range cases {
		err := CheckEligibility(c.r, c.minTier, c.womenOnly)
		if (err == nil) != c.ok {
			t.Errorf("%s: got err=%v, want ok=%v", c.name, err, c.ok)
		}
	}
}
