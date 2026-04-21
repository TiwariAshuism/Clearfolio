package calculator

import (
	"errors"
	"math/big"
)

var ErrNegativeHoldings = errors.New("negative holdings")

type State struct {
	Qty            *big.Rat
	TotalCostPaise int64
}

// ApplyBuy increases holdings and cost basis.
func ApplyBuy(s State, qty *big.Rat, costPaise int64) (State, error) {
	if qty == nil || qty.Sign() <= 0 {
		return s, nil
	}
	if costPaise < 0 {
		costPaise = 0
	}
	if s.Qty == nil {
		s.Qty = new(big.Rat)
	}
	s.Qty.Add(s.Qty, qty)
	s.TotalCostPaise += costPaise
	return s, nil
}

// ApplySell decreases holdings and reduces cost basis using current average cost.
//
// avg_cost = total_cost / qty
// cost_reduction = sell_qty * avg_cost
func ApplySell(s State, qty *big.Rat) (State, error) {
	if qty == nil || qty.Sign() <= 0 {
		return s, nil
	}
	if s.Qty == nil || s.Qty.Sign() == 0 {
		return s, ErrNegativeHoldings
	}
	if s.Qty.Cmp(qty) < 0 {
		return s, ErrNegativeHoldings
	}

	// cost_reduction = total_cost * sell_qty / total_qty
	reduction := new(big.Rat).SetInt64(s.TotalCostPaise)
	reduction.Mul(reduction, qty)
	reduction.Quo(reduction, s.Qty)

	redInt, err := roundRatToInt64(reduction)
	if err != nil {
		return s, err
	}

	s.Qty.Sub(s.Qty, qty)
	s.TotalCostPaise -= redInt
	if s.TotalCostPaise < 0 {
		s.TotalCostPaise = 0
	}

	if s.Qty.Sign() == 0 {
		s.TotalCostPaise = 0
	}
	return s, nil
}

func AvgCostPaisePerUnit(s State) *big.Rat {
	if s.Qty == nil || s.Qty.Sign() == 0 {
		return big.NewRat(0, 1)
	}
	r := new(big.Rat).SetInt64(s.TotalCostPaise)
	return r.Quo(r, s.Qty)
}

func roundRatToInt64(r *big.Rat) (int64, error) {
	n := new(big.Int).Set(r.Num())
	d := new(big.Int).Set(r.Denom())
	if d.Sign() == 0 {
		return 0, errors.New("division by zero")
	}
	q, rem := new(big.Int).QuoRem(n, d, new(big.Int))
	rem.Mul(rem, big.NewInt(2))
	if rem.Cmp(d) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, errors.New("overflow")
	}
	return q.Int64(), nil
}
