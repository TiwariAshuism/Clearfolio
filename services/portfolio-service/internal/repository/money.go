package repository

import (
	"errors"
	"math/big"
)

func INRStringToPaise(s string) (int64, error) {
	r, err := parseNumericToRat(s)
	if err != nil {
		return 0, err
	}
	if r.Sign() < 0 {
		return 0, errors.New("negative INR not supported")
	}
	r.Mul(r, big.NewRat(100, 1))
	return roundRatToInt64(r)
}

func parseNumericToRat(s string) (*big.Rat, error) {
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, errors.New("invalid numeric")
	}
	return r, nil
}

func roundRatToInt64(r *big.Rat) (int64, error) {
	n := new(big.Int).Set(r.Num())
	d := new(big.Int).Set(r.Denom())
	if d.Sign() == 0 {
		return 0, errors.New("division by zero")
	}
	if n.Sign() < 0 {
		return 0, errors.New("negative not supported")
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
