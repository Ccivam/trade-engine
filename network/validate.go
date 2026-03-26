package network

import (
	"errors"

	"trade-engine/types"
)

var (
	ErrInvalidPrice    = errors.New("price must be positive")
	ErrInvalidQuantity = errors.New("quantity must be positive")
	ErrInvalidSide     = errors.New("side must be 0 (buy) or 1 (sell)")
)

func validate(o *types.Order) error {
	if o.Price <= 0 {
		return ErrInvalidPrice
	}
	if o.Quantity <= 0 {
		return ErrInvalidQuantity
	}
	if o.Side != types.SideBuy && o.Side != types.SideSell {
		return ErrInvalidSide
	}
	return nil
}
