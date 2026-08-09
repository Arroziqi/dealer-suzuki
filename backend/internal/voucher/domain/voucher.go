package domain

import "time"

// VoucherStatus status voucher.
type VoucherStatus string

const (
	VoucherActive   VoucherStatus = "ACTIVE"
	VoucherInactive VoucherStatus = "INACTIVE"
)

// Voucher entity.
type Voucher struct {
	ID         int64
	Code       string
	PromoID    int64
	StartDate  *time.Time
	EndDate    *time.Time
	Status     VoucherStatus
	UsageLimit *int
	UsedCount  int
}

// Valid mengecek voucher valid pada waktu now (SY-007).
func (v *Voucher) Valid(now time.Time) bool {
	if v.Status != VoucherActive {
		return false
	}
	if v.StartDate != nil && now.Before(*v.StartDate) {
		return false
	}
	if v.EndDate != nil && now.After(*v.EndDate) {
		return false
	}
	if v.UsageLimit != nil && v.UsedCount >= *v.UsageLimit {
		return false
	}
	return true
}
