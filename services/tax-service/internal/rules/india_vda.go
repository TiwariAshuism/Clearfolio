package rules

// IndiaVDA implements the MVP India crypto tax rules:
// - 30% tax on positive realized profit only (loss ignored).
// - 1% TDS on sell proceeds (always).
//
// All values are integer INR paise to avoid floating point drift.
type IndiaVDA struct{}

func NewIndiaVDARules() *IndiaVDA {
	return &IndiaVDA{}
}

type Result struct {
	TaxPaise int64
	TDSPaise int64
}

func (r *IndiaVDA) Compute(profitPaise int64, sellProceedsPaise int64) Result {
	var tax int64
	if profitPaise > 0 {
		// 30% = 30/100
		tax = mulRatePaise(profitPaise, 30, 100)
	}
	tds := mulRatePaise(sellProceedsPaise, 1, 100)
	return Result{TaxPaise: tax, TDSPaise: tds}
}

func mulRatePaise(amountPaise int64, num int64, den int64) int64 {
	if amountPaise <= 0 {
		return 0
	}
	// Round half up: (amount*num + den/2) / den
	n := amountPaise * num
	return (n + den/2) / den
}

