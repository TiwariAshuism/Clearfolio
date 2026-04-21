package rules

import "testing"

func TestIndiaVDA_Compute(t *testing.T) {
	r := NewIndiaVDARules()

	// Positive profit taxed at 30%.
	res := r.Compute(10000_00, 50000_00)
	if res.TaxPaise != 3000_00 {
		t.Fatalf("expected tax=300000, got %d", res.TaxPaise)
	}
	// TDS always 1% of proceeds.
	if res.TDSPaise != 500_00 {
		t.Fatalf("expected tds=50000, got %d", res.TDSPaise)
	}

	// Loss ignored for tax, TDS still applies.
	res = r.Compute(-5000_00, 20000_00)
	if res.TaxPaise != 0 {
		t.Fatalf("expected tax=0, got %d", res.TaxPaise)
	}
	if res.TDSPaise != 200_00 {
		t.Fatalf("expected tds=20000, got %d", res.TDSPaise)
	}
}

