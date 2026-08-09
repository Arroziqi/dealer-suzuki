package domain

import "time"

// LeadStatus lifecycle lead (PRD §22).
type LeadStatus string

const (
	StatusNew       LeadStatus = "NEW"
	StatusContacted LeadStatus = "CONTACTED"
	StatusFollowUp  LeadStatus = "FOLLOW_UP"
	StatusQualified LeadStatus = "QUALIFIED"
	StatusConverted LeadStatus = "CONVERTED"
	StatusClosed    LeadStatus = "CLOSED"
)

// LeadSource canonical (Business Context §6).
type LeadSource string

const (
	SourceHomepage     LeadSource = "homepage"
	SourceProductDetail LeadSource = "product_detail"
	SourcePromo        LeadSource = "promo"
	SourceSimulation   LeadSource = "simulation"
	SourceLandingPage  LeadSource = "landing_page"
	SourceCampaign     LeadSource = "campaign"
	SourceChat         LeadSource = "chat"
	SourceOther        LeadSource = "other"
)

// AllSources daftar source valid.
var AllSources = map[LeadSource]bool{
	SourceHomepage: true, SourceProductDetail: true, SourcePromo: true,
	SourceSimulation: true, SourceLandingPage: true, SourceCampaign: true,
	SourceChat: true, SourceOther: true,
}

// transitions peta status → status yang diizinkan (PRD §49, SY-006).
var transitions = map[LeadStatus][]LeadStatus{
	StatusNew:       {StatusContacted, StatusClosed},
	StatusContacted: {StatusFollowUp, StatusClosed},
	StatusFollowUp:  {StatusQualified, StatusClosed},
	StatusQualified: {StatusConverted, StatusClosed},
	StatusConverted: {},
	StatusClosed:    {},
}

// CanTransition mengecek apakah transisi valid.
func CanTransition(from, to LeadStatus) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// Lead entity.
type Lead struct {
	ID             int64
	Name           string
	Whatsapp       string
	Email          *string
	Source         LeadSource
	CarID          *int64
	VariantID      *int64
	PromoID        *int64
	SimulationID   *int64
	Message        string
	Status         LeadStatus
	AssignedSalesID *int64
	IdempotencyKey *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Note catatan sales.
type Note struct {
	ID        int64
	LeadID    int64
	Note      string
	AuthorID  *int64
	CreatedAt time.Time
}

// TimelineEvent event lead.
type TimelineEvent struct {
	Event       string
	Description string
	CreatedBy   *int64
	CreatedAt   time.Time
}
