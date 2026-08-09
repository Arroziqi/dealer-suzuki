package domain

import "testing"

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to LeadStatus
		want     bool
	}{
		{StatusNew, StatusContacted, true},
		{StatusNew, StatusFollowUp, false},
		{StatusContacted, StatusFollowUp, true},
		{StatusContacted, StatusQualified, false},
		{StatusFollowUp, StatusQualified, true},
		{StatusQualified, StatusConverted, true},
		{StatusQualified, StatusClosed, true},
		{StatusNew, StatusConverted, false},
		{StatusNew, StatusClosed, true},
		{StatusConverted, StatusNew, false},
	}
	for _, tc := range cases {
		if got := CanTransition(tc.from, tc.to); got != tc.want {
			t.Fatalf("CanTransition(%s→%s) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}
