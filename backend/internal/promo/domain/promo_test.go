package domain

import (
	"testing"
	"time"
)

func ptrTime(t time.Time) *time.Time { return &t }

func TestPromoState(t *testing.T) {
	base := time.Date(2026, 8, 8, 12, 0, 0, 0, time.UTC)
	start := ptrTime(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	end := ptrTime(time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC))

	cases := []struct {
		name string
		p    Promo
		want PromoState
	}{
		{"draft", Promo{Status: PromoDraft, StartDate: start, EndDate: end}, StateDraft},
		{"unpublished", Promo{Status: PromoUnpublished, StartDate: start, EndDate: end}, StateInactive},
		{"active", Promo{Status: PromoPublished, StartDate: start, EndDate: end}, StateActive},
		{"scheduled", Promo{Status: PromoPublished, StartDate: ptrTime(base.Add(24 * time.Hour)), EndDate: end}, StateScheduled},
		{"expired", Promo{Status: PromoPublished, StartDate: start, EndDate: ptrTime(base.Add(-24 * time.Hour))}, StateExpired},
		{"published without dates", Promo{Status: PromoPublished}, StateActive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.State(base); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
