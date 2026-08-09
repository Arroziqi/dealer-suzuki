package domain

import "time"

// PromoStatus publishing status.
type PromoStatus string

const (
	PromoDraft      PromoStatus = "DRAFT"
	PromoPublished  PromoStatus = "PUBLISHED"
	PromoUnpublished PromoStatus = "UNPUBLISHED"
)

// PromoState time-based state (dihitung, bukan disimpan).
type PromoState string

const (
	StateDraft     PromoState = "DRAFT"
	StateScheduled PromoState = "SCHEDULED"
	StateActive    PromoState = "ACTIVE"
	StateExpired   PromoState = "EXPIRED"
	StateInactive  PromoState = "INACTIVE"
)

// Promo entity.
type Promo struct {
	ID          int64
	Title       string
	Slug        string
	Description string
	BannerURL   string
	Benefit     string
	Terms       string
	StartDate   *time.Time
	EndDate     *time.Time
	Status      PromoStatus
	CTALabel    string
	CTAURL      string
}

// State menghitung state promo dari waktu sekarang (PRD §14, SY-006).
func (p *Promo) State(now time.Time) PromoState {
	switch p.Status {
	case PromoDraft:
		return StateDraft
	case PromoUnpublished:
		return StateInactive
	}
	// PUBLISHED
	if p.StartDate != nil && now.Before(*p.StartDate) {
		return StateScheduled
	}
	if p.EndDate != nil && now.After(*p.EndDate) {
		return StateExpired
	}
	return StateActive
}
