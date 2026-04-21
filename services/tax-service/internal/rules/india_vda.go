package rules

import (
	"errors"
	"time"
)

// IndiaVDA implements the MVP India crypto tax rules for VDAs:
// - 30% tax on positive realized profit only (loss ignored).
// - TDS (194S) policy is configurable (thresholded vs no-threshold).
//
// All values are integer INR paise to avoid floating point drift.
type IndiaVDA struct {
	tds TDSPolicy
}

// TDSPolicyMode configures how 194S is applied.
type TDSPolicyMode string

const (
	// TDSPolicyThresholded applies TDS only after crossing a yearly threshold.
	TDSPolicyThresholded TDSPolicyMode = "thresholded"
	// TDSPolicyNoThreshold applies TDS from the first rupee.
	TDSPolicyNoThreshold TDSPolicyMode = "no_threshold"
)

// BuyerCategory controls which threshold is used under 194S.
type BuyerCategory string

const (
	BuyerCategorySpecified BuyerCategory = "specified" // e.g., individual/HUF (specified person)
	BuyerCategoryOther     BuyerCategory = "other"     // everyone else
)

type TDSPolicy struct {
	Mode TDSPolicyMode

	// Thresholds are in INR paise.
	ThresholdSpecifiedPaise int64
	ThresholdOtherPaise     int64

	BuyerCategory BuyerCategory
}

func DefaultTDSPolicy() TDSPolicy {
	return TDSPolicy{
		Mode:                   TDSPolicyThresholded,
		ThresholdSpecifiedPaise: 50_000 * 100,
		ThresholdOtherPaise:     10_000 * 100,
		BuyerCategory:           BuyerCategorySpecified,
	}
}

func (p TDSPolicy) Validate() error {
	switch p.Mode {
	case TDSPolicyThresholded, TDSPolicyNoThreshold:
	default:
		return errors.New("invalid TDS policy mode")
	}
	switch p.BuyerCategory {
	case BuyerCategorySpecified, BuyerCategoryOther:
	default:
		return errors.New("invalid buyer category")
	}
	if p.ThresholdSpecifiedPaise < 0 || p.ThresholdOtherPaise < 0 {
		return errors.New("thresholds must be >= 0")
	}
	return nil
}

func NewIndiaVDARules(tdsPolicy TDSPolicy) *IndiaVDA {
	if err := tdsPolicy.Validate(); err != nil {
		tdsPolicy = DefaultTDSPolicy()
	}
	return &IndiaVDA{tds: tdsPolicy}
}

type Result struct {
	TaxPaise int64
	TDSPaise int64
}

func (r *IndiaVDA) ComputeTax(profitPaise int64) int64 {
	var tax int64
	if profitPaise > 0 {
		// 30% = 30/100
		tax = mulRatePaise(profitPaise, 30, 100)
	}
	return tax
}

// ComputeTDS computes TDS for a SELL based on (estimated) prior FY proceeds.
//
// Semantics for thresholded mode:
// - If (priorFYProceeds + sellProceeds) <= threshold: TDS = 0
// - Else: TDS = 1% of the entire sellProceeds
func (r *IndiaVDA) ComputeTDS(priorFYProceedsPaise int64, sellProceedsPaise int64) int64 {
	if sellProceedsPaise <= 0 {
		return 0
	}
	switch r.tds.Mode {
	case TDSPolicyNoThreshold:
		return mulRatePaise(sellProceedsPaise, 1, 100)
	case TDSPolicyThresholded:
		threshold := r.tds.ThresholdOtherPaise
		if r.tds.BuyerCategory == BuyerCategorySpecified {
			threshold = r.tds.ThresholdSpecifiedPaise
		}
		if threshold <= 0 {
			return mulRatePaise(sellProceedsPaise, 1, 100)
		}
		if priorFYProceedsPaise+sellProceedsPaise <= threshold {
			return 0
		}
		return mulRatePaise(sellProceedsPaise, 1, 100)
	default:
		return mulRatePaise(sellProceedsPaise, 1, 100)
	}
}

// FinancialYearStartUTC returns Apr 1, 00:00:00 UTC of the FY containing t.
func FinancialYearStartUTC(t time.Time) time.Time {
	tt := t.UTC()
	year := tt.Year()
	if tt.Month() < time.April {
		year--
	}
	return time.Date(year, time.April, 1, 0, 0, 0, 0, time.UTC)
}

func mulRatePaise(amountPaise int64, num int64, den int64) int64 {
	if amountPaise <= 0 {
		return 0
	}
	// Round half up: (amount*num + den/2) / den
	n := amountPaise * num
	return (n + den/2) / den
}

