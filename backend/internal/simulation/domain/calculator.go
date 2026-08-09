package domain

import (
	"math"
)

// SimulationInput parameter simulasi.
type SimulationInput struct {
	CarID        int64
	VariantID    int64
	Price        float64
	DP           float64
	Tenor        int
	InterestRate float64 // persen per tahun
}

// SimulationResult hasil simulasi.
type SimulationResult struct {
	Price        float64
	DP           float64
	Tenor        int
	InterestRate float64
	Installment  float64
}

// Calculate menghitung estimasi cicilan dengan placeholder flat rate.
// Formula: annuity — principal * r * (1+r)^n / ((1+r)^n - 1)
func Calculate(in SimulationInput) (*SimulationResult, error) {
	if in.Price <= 0 {
		return nil, ErrInvalidInput("price must be positive")
	}
	if in.DP < 0 || in.DP > in.Price {
		return nil, ErrInvalidInput("dp must be between 0 and price")
	}
	if in.Tenor <= 0 {
		return nil, ErrInvalidInput("tenor must be positive")
	}
	principal := in.Price - in.DP
	monthlyRate := in.InterestRate / 100 / 12
	if principal == 0 {
		return &SimulationResult{Price: in.Price, DP: in.DP, Tenor: in.Tenor, InterestRate: in.InterestRate, Installment: 0}, nil
	}
	pow := math.Pow(1+monthlyRate, float64(in.Tenor))
	installment := principal * monthlyRate * pow / (pow - 1)
	installment = math.Round(installment)
	return &SimulationResult{
		Price:        in.Price,
		DP:           in.DP,
		Tenor:        in.Tenor,
		InterestRate: in.InterestRate,
		Installment:  installment,
	}, nil
}

// InvalidInputError error input simulasi.
type InvalidInputError struct{ msg string }

func (e *InvalidInputError) Error() string { return e.msg }

// ErrInvalidInput membuat InvalidInputError.
func ErrInvalidInput(msg string) error { return &InvalidInputError{msg: msg} }
