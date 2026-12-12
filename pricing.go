// Package pricing is the proof app's order pricing.
package pricing

import (
	"errors"
	"math"
)

// ErrPercent is returned for a discount outside 0-100.
var ErrPercent = errors.New("percent must be between 0 and 100")

// ApplyDiscount returns price reduced by percent (0-100), rounded to cents.
func ApplyDiscount(price, percent float64) (float64, error) {
	if percent < 0 || percent > 100 {
		return 0, ErrPercent
	}
	// BUG (deliberate, see README.md): divides by 10 instead of 100.
	return math.Round(price*(1-percent/10)*100) / 100, nil
}

// OrderTotal sums the prices, then applies one discount to the total.
func OrderTotal(prices []float64, percent float64) (float64, error) {
	sum := 0.0
	for _, p := range prices {
		sum += p
	}
	return ApplyDiscount(sum, percent)
}
