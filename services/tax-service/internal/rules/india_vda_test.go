package rules

import "testing"

func TestIndiaVDA_TaxAndTDS(t *testing.T) {
	r := NewIndiaVDARules(DefaultTDSPolicy())

	// Positive profit taxed at 30%.
	tax := r.ComputeTax(10000_00)
	if tax != 3000_00 {
		t.Fatalf("expected tax=300000, got %d", tax)
	}

	// Thresholded policy (default specified=50k): at/below threshold => no TDS.
	tds := r.ComputeTDS(0, 50_000*100)
	if tds != 0 {
		t.Fatalf("expected tds=0, got %d", tds)
	}

	// Crossing threshold => 1% of entire proceeds.
	tds = r.ComputeTDS(50_000*100, 10_000) // 100.00 INR paise
	if tds != 100 {
		t.Fatalf("expected tds=100, got %d", tds)
	}

	// Loss ignored for tax.
	tax = r.ComputeTax(-5000_00)
	if tax != 0 {
		t.Fatalf("expected tax=0, got %d", tax)
	}
}

func TestIndiaVDA_TDSNoThreshold(t *testing.T) {
	p := DefaultTDSPolicy()
	p.Mode = TDSPolicyNoThreshold
	r := NewIndiaVDARules(p)

	tds := r.ComputeTDS(0, 20_000*100)
	if tds != 200*100 {
		t.Fatalf("expected tds=20000, got %d", tds)
	}
}

