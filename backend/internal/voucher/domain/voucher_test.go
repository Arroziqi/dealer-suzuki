package domain

import (
	"testing"
	"time"
)

func ptr(t time.Time) *time.Time { return &t }

func TestVoucherValid(t *testing.T) {
	now := time.Date(2026, 8, 8, 12, 0, 0, 0, time.UTC)
	limit := 5
	cases := []struct {
		name string
		v    Voucher
		want bool
	}{
		{"active valid", Voucher{Status: VoucherActive}, true},
		{"inactive", Voucher{Status: VoucherInactive}, false},
		{"before start", Voucher{Status: VoucherActive, StartDate: ptr(now.Add(24 * time.Hour))}, false},
		{"after end", Voucher{Status: VoucherActive, EndDate: ptr(now.Add(-24 * time.Hour))}, false},
		{"limit reached", Voucher{Status: VoucherActive, UsageLimit: &limit, UsedCount: 5}, false},
		{"limit ok", Voucher{Status: VoucherActive, UsageLimit: &limit, UsedCount: 4}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.v.Valid(now); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
