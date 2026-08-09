package domain

// AvailabilityStatus stock.
type AvailabilityStatus string

const (
	AvailAvailable  AvailabilityStatus = "AVAILABLE"
	AvailLimited    AvailabilityStatus = "LIMITED"
	AvailOutOfStock AvailabilityStatus = "OUT_OF_STOCK"
)

// Variant konfigurasi mobil.
type Variant struct {
	ID           int64
	CarID        int64
	Name         string
	Price        int64
	Transmission string
	Color        string
	Specs        map[string]any
	Availability AvailabilityStatus
}

// Stock status ketersediaan.
type Stock struct {
	VariantID int64
	Status    AvailabilityStatus
	Quantity  *int
}
