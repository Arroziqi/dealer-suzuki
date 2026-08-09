package domain

import "testing"

func TestCalculate(t *testing.T) {
	res, err := Calculate(SimulationInput{Price: 300_000_000, DP: 50_000_000, Tenor: 36, InterestRate: 7.0})
	if err != nil {
		t.Fatal(err)
	}
	if res.Installment <= 0 {
		t.Fatalf("expected positive installment, got %v", res.Installment)
	}
	if res.Tenor != 36 {
		t.Fatalf("expected tenor 36, got %d", res.Tenor)
	}
}

func TestCalculateZeroPrincipal(t *testing.T) {
	res, err := Calculate(SimulationInput{Price: 100_000_000, DP: 100_000_000, Tenor: 12, InterestRate: 7.0})
	if err != nil {
		t.Fatal(err)
	}
	if res.Installment != 0 {
		t.Fatalf("expected 0 installment, got %v", res.Installment)
	}
}

func TestCalculateInvalid(t *testing.T) {
	if _, err := Calculate(SimulationInput{Price: 0, Tenor: 12}); err == nil {
		t.Fatal("expected error for zero price")
	}
	if _, err := Calculate(SimulationInput{Price: 100_000_000, DP: 150_000_000, Tenor: 12}); err == nil {
		t.Fatal("expected error for dp > price")
	}
	if _, err := Calculate(SimulationInput{Price: 100_000_000, Tenor: 0}); err == nil {
		t.Fatal("expected error for zero tenor")
	}
}
