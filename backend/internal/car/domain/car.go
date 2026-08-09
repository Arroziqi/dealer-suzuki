package domain

// CarStatus content lifecycle mobil.
type CarStatus string

const (
	CarDraft    CarStatus = "DRAFT"
	CarPublished CarStatus = "PUBLISHED"
	CarArchived CarStatus = "ARCHIVED"
)

// Car entity katalog.
type Car struct {
	ID              int64
	Slug            string
	Name            string
	Category        string
	ShortDescription string
	Description     string
	Status          CarStatus
	Images          []CarImage
}

// CarImage galeri mobil.
type CarImage struct {
	URL      string
	Position int
}

// CarListItem ringkasan untuk listing.
type CarListItem struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	ShortDescription string `json:"short_description"`
	StartingPrice int64  `json:"starting_price"`
	Image         string `json:"image"`
	Status        string `json:"status"`
	Availability  string `json:"availability"`
	HasPromo      bool   `json:"has_promo"`
}
