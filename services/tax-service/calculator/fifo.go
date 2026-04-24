package calculator

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

// RealizedMatch represents a single FIFO match between a SELL and a BUY lot.
type RealizedMatch struct {
	UserID string
	Asset  string

	SellEntryID string
	BuyEntryID  string

	Quantity *big.Rat

	SellTimestamp time.Time
	BuyTimestamp  time.Time

	// CostINRPaise is the allocated buy cost for Quantity.
	CostINRPaise int64
	// ProceedsINRPaise is the allocated sell proceeds for Quantity.
	ProceedsINRPaise int64
	// FeeINRPaise is the allocated fee for Quantity (from the SELL entry).
	FeeINRPaise int64

	// ProfitINRPaise = Proceeds - Cost.
	//
	// Note: In this project’s India VDA (115BBH) MVP rules, fees are applied to
	// gain computation:
	// - BUY fees are expected to be included in the BUY cost basis upstream
	// - SELL fees are deducted from proceeds (see applySell)
	ProfitINRPaise int64
}

// UnmatchedSell captures the part of a SELL that could not be matched to BUY
// lots (missing data, transfers, etc).
type UnmatchedSell struct {
	UserID string
	Asset  string

	SellEntryID string
	Timestamp   time.Time

	Quantity *big.Rat

	ProceedsINRPaise int64
	FeeINRPaise      int64
}

// BuyLot tracks remaining quantity and remaining cost for a buy entry.
type BuyLot struct {
	EntryID     string
	Source      string
	Timestamp   time.Time
	QuantityRem *big.Rat
	CostRemINRPaise int64
}

// FIFOEngine maintains in-memory FIFO state per user+asset.
//
// This is intended to be used by the tax service after loading the user’s
// ledger history (or incremental state) from the repository.
//
// Determinism:
// - If you call ApplyEntries, entries are sorted by (Timestamp, ID) before
//   processing. This makes reprocessing deterministic even with out-of-order
//   events.
// - If you call ApplyEntry directly, you own the ordering.
//
// Concurrency:
// - FIFOEngine is not safe for concurrent use; use a per-user lock outside
//   (or shard by user) to guarantee serialized application.
type FIFOEngine struct {
	lotsByKey map[string][]*BuyLot
	deductSellFee bool
}

func NewFIFOEngine() *FIFOEngine {
	return &FIFOEngine{
		lotsByKey: make(map[string][]*BuyLot),
		deductSellFee: true,
	}
}

type FIFOConfig struct {
	// DeductSellFee controls whether SELL-side fees reduce proceeds for profit
	// computation. Default true (current MVP policy).
	DeductSellFee bool
}

func NewFIFOEngineWithConfig(cfg FIFOConfig) *FIFOEngine {
	e := NewFIFOEngine()
	e.deductSellFee = cfg.DeductSellFee
	return e
}

func lotKey(asset string, source string) string {
	return asset + "\x1f" + source
}

// SetLots replaces the FIFO queue for an asset. The engine takes a deep copy.
// Lots should be provided in FIFO order (oldest first).
func (e *FIFOEngine) SetLots(asset string, source string, lots []*BuyLot) {
	cpLots := make([]*BuyLot, 0, len(lots))
	for _, lot := range lots {
		if lot == nil {
			continue
		}
		cpLots = append(cpLots, &BuyLot{
			EntryID:     lot.EntryID,
			Source:      lot.Source,
			Timestamp:   lot.Timestamp,
			QuantityRem: new(big.Rat).Set(lot.QuantityRem),
			CostRemINRPaise: lot.CostRemINRPaise,
		})
	}
	e.lotsByKey[lotKey(asset, source)] = cpLots
}

// Lots returns a deep copy of lots for an asset in FIFO order.
func (e *FIFOEngine) Lots(asset string, source string) []*BuyLot {
	lots := e.lotsByKey[lotKey(asset, source)]
	out := make([]*BuyLot, 0, len(lots))
	for _, lot := range lots {
		out = append(out, &BuyLot{
			EntryID:     lot.EntryID,
			Source:      lot.Source,
			Timestamp:   lot.Timestamp,
			QuantityRem: new(big.Rat).Set(lot.QuantityRem),
			CostRemINRPaise: lot.CostRemINRPaise,
		})
	}
	return out
}

type AssetSource struct {
	Asset  string
	Source string
}

// AssetSources returns all (asset, source) buckets currently tracked.
func (e *FIFOEngine) AssetSources() []AssetSource {
	out := make([]AssetSource, 0, len(e.lotsByKey))
	for k := range e.lotsByKey {
		parts := strings.SplitN(k, "\x1f", 2)
		asset := parts[0]
		src := ""
		if len(parts) == 2 {
			src = parts[1]
		}
		out = append(out, AssetSource{Asset: asset, Source: src})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Asset == out[j].Asset {
			return out[i].Source < out[j].Source
		}
		return out[i].Asset < out[j].Asset
	})
	return out
}

// Snapshot creates a deep copy of the engine state. Useful for what-if queries.
func (e *FIFOEngine) Snapshot() *FIFOEngine {
	cp := NewFIFOEngine()
	for key, lots := range e.lotsByKey {
		cpLots := make([]*BuyLot, 0, len(lots))
		for _, lot := range lots {
			cpLots = append(cpLots, &BuyLot{
				EntryID:     lot.EntryID,
				Source:      lot.Source,
				Timestamp:   lot.Timestamp,
				QuantityRem: new(big.Rat).Set(lot.QuantityRem),
				CostRemINRPaise: lot.CostRemINRPaise,
			})
		}
		cp.lotsByKey[key] = cpLots
	}
	return cp
}

// ApplyEntries applies a batch deterministically and returns matches + unmatched
// sells.
func (e *FIFOEngine) ApplyEntries(entries []LedgerEntry) ([]RealizedMatch, []UnmatchedSell, error) {
	cp := make([]LedgerEntry, len(entries))
	copy(cp, entries)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Timestamp.Equal(cp[j].Timestamp) {
			return cp[i].ID < cp[j].ID
		}
		return cp[i].Timestamp.Before(cp[j].Timestamp)
	})

	var matches []RealizedMatch
	var unmatched []UnmatchedSell
	for _, entry := range cp {
		m, u, err := e.ApplyEntry(entry)
		if err != nil {
			return nil, nil, err
		}
		matches = append(matches, m...)
		unmatched = append(unmatched, u...)
	}
	return matches, unmatched, nil
}

// ApplyEntry applies a single entry to the engine.
func (e *FIFOEngine) ApplyEntry(entry LedgerEntry) ([]RealizedMatch, []UnmatchedSell, error) {
	if err := entry.Validate(); err != nil {
		return nil, nil, err
	}

	switch entry.Type {
	case LedgerEntryBuy:
		e.addBuy(entry)
		return nil, nil, nil
	case LedgerEntrySell:
		return e.applySell(entry)
	case LedgerEntryFee:
		// Fee allocation is domain-specific (exchange, related trade id, etc).
		// For MVP FIFO matching, fees must be attached to SELL via FeeINRPaise.
		return nil, nil, nil
	default:
		return nil, nil, fmt.Errorf("unsupported entry type %q", entry.Type)
	}
}

func (e *FIFOEngine) addBuy(entry LedgerEntry) {
	lot := &BuyLot{
		EntryID:     entry.ID,
		Source:      entry.Source,
		Timestamp:   entry.Timestamp,
		QuantityRem: new(big.Rat).Set(entry.Amount),
		CostRemINRPaise: entry.ValueINRPaise,
	}
	k := lotKey(entry.Asset, entry.Source)
	e.lotsByKey[k] = append(e.lotsByKey[k], lot)
}

func (e *FIFOEngine) applySell(sell LedgerEntry) ([]RealizedMatch, []UnmatchedSell, error) {
	k := lotKey(sell.Asset, sell.Source)
	lots := e.lotsByKey[k]
	if len(lots) == 0 {
		unmatched := e.makeUnmatchedSell(sell, sell.Amount, sell.ValueINRPaise, sell.FeeINRPaise)
		return nil, []UnmatchedSell{unmatched}, nil
	}

	remainingQty := new(big.Rat).Set(sell.Amount)
	remainingProceeds := sell.ValueINRPaise
	remainingFee := sell.FeeINRPaise

	var matches []RealizedMatch

	for remainingQty.Sign() > 0 && len(lots) > 0 {
		lot := lots[0]

		consumeQty := minRat(remainingQty, lot.QuantityRem)
		if consumeQty.Sign() <= 0 {
			return nil, nil, errors.New("internal error: consume quantity <= 0")
		}

		// Allocate proceeds and fee proportionally to quantity consumed.
		// We allocate using rounding to paise, and keep track of remainders so
		// total allocated equals the original sell value and fee.
		allocatedProceeds, err := allocateProportionalPaise(
			sell.ValueINRPaise, sell.Amount, consumeQty, remainingProceeds,
		)
		if err != nil {
			return nil, nil, err
		}
		allocatedFee, err := allocateProportionalPaise(
			sell.FeeINRPaise, sell.Amount, consumeQty, remainingFee,
		)
		if err != nil {
			return nil, nil, err
		}

		// Allocate buy cost proportionally within the lot’s remaining cost.
		allocatedCost, err := allocateProportionalPaise(
			lot.CostRemINRPaise, lot.QuantityRem, consumeQty, lot.CostRemINRPaise,
		)
		if err != nil {
			return nil, nil, err
		}

		profit := allocatedProceeds - allocatedCost
		if e.deductSellFee {
			// Apply fee policy: SELL-side fees reduce proceeds for gain computation.
			// (BUY-side fees should already be included in allocatedCost upstream.)
			profit -= allocatedFee
		}

		matches = append(matches, RealizedMatch{
			UserID: sell.UserID,
			Asset:  sell.Asset,

			SellEntryID: sell.ID,
			BuyEntryID:  lot.EntryID,

			Quantity: new(big.Rat).Set(consumeQty),

			SellTimestamp: sell.Timestamp,
			BuyTimestamp:  lot.Timestamp,

			CostINRPaise:     allocatedCost,
			ProceedsINRPaise: allocatedProceeds,
			FeeINRPaise:      allocatedFee,
			ProfitINRPaise:   profit,
		})

		// Update remaining sell.
		remainingQty.Sub(remainingQty, consumeQty)
		remainingProceeds -= allocatedProceeds
		remainingFee -= allocatedFee

		// Update lot.
		lot.QuantityRem.Sub(lot.QuantityRem, consumeQty)
		lot.CostRemINRPaise -= allocatedCost

		if lot.QuantityRem.Sign() == 0 {
			// Fully consumed lot.
			lots = lots[1:]
		} else {
			// Partially consumed; keep lot at head.
			lots[0] = lot
		}
	}

	e.lotsByKey[k] = lots

	if remainingQty.Sign() > 0 {
		unmatched := e.makeUnmatchedSell(
			sell,
			remainingQty,
			remainingProceeds,
			remainingFee,
		)
		return matches, []UnmatchedSell{unmatched}, nil
	}

	// Guard: by construction, remainders should reach exactly 0.
	if remainingProceeds != 0 || remainingFee != 0 {
		return nil, nil, fmt.Errorf(
			"internal error: remainder not zero (proceeds=%d fee=%d)",
			remainingProceeds,
			remainingFee,
		)
	}

	return matches, nil, nil
}

func (e *FIFOEngine) makeUnmatchedSell(
	sell LedgerEntry,
	qty *big.Rat,
	proceedsPaise int64,
	feePaise int64,
) UnmatchedSell {
	return UnmatchedSell{
		UserID: sell.UserID,
		Asset:  sell.Asset,

		SellEntryID: sell.ID,
		Timestamp:   sell.Timestamp,

		Quantity: new(big.Rat).Set(qty),

		ProceedsINRPaise: proceedsPaise,
		FeeINRPaise:      feePaise,
	}
}

func minRat(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) <= 0 {
		return new(big.Rat).Set(a)
	}
	return new(big.Rat).Set(b)
}

// allocateProportionalPaise allocates a portion of totalPaise for a partial
// quantity, with integer paise rounding, and ensures the final remainder is
// consistent.
//
// Parameters:
// - totalPaise: original total money for the whole quantity (may be 0)
// - totalQty: original total quantity (must be > 0)
// - partQty: quantity for this allocation (must be > 0 and <= totalQty)
// - remainingPaise: remaining money not yet allocated (used to force exactness)
//
// Returns allocated paise (int64).
func allocateProportionalPaise(
	totalPaise int64,
	totalQty *big.Rat,
	partQty *big.Rat,
	remainingPaise int64,
) (int64, error) {
	if totalPaise == 0 {
		return 0, nil
	}
	if totalQty == nil || totalQty.Sign() <= 0 {
		return 0, errors.New("totalQty must be > 0")
	}
	if partQty == nil || partQty.Sign() <= 0 {
		return 0, errors.New("partQty must be > 0")
	}
	if partQty.Cmp(totalQty) > 0 {
		return 0, errors.New("partQty cannot exceed totalQty")
	}

	// If this is the final allocation, take the remainder to guarantee totals.
	if partQty.Cmp(totalQty) == 0 {
		return remainingPaise, nil
	}

	// allocated = round(totalPaise * partQty/totalQty)
	r := new(big.Rat).SetInt64(totalPaise)
	r.Mul(r, partQty)
	r.Quo(r, totalQty)

	allocated, err := roundRatToInt64(r)
	if err != nil {
		return 0, err
	}
	if allocated < 0 {
		return 0, errors.New("allocated cannot be negative")
	}
	if allocated > remainingPaise {
		// Rounding can overshoot; clamp to remaining for safety.
		return remainingPaise, nil
	}
	return allocated, nil
}

func roundRatToInt64(r *big.Rat) (int64, error) {
	if r == nil {
		return 0, errors.New("rat is nil")
	}
	// r = n/d
	n := new(big.Int).Set(r.Num())
	d := new(big.Int).Set(r.Denom())
	if d.Sign() == 0 {
		return 0, errors.New("division by zero")
	}
	if n.Sign() < 0 {
		return 0, errors.New("negative values are not supported")
	}

	q, rem := new(big.Int).QuoRem(n, d, new(big.Int))
	// Round half up.
	rem.Mul(rem, big.NewInt(2))
	if rem.Cmp(d) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, errors.New("overflow rounding to int64")
	}
	return q.Int64(), nil
}

