// Package rmscore estimates a one-rep max from completed lifting sets.
//
// The [1RM Score calculator] displays the same seven methods and a training
// percentage table. See the [formula methodology] for assumptions and limits.
//
// [1RM Score calculator]: https://1rmscore.com/
// [formula methodology]: https://1rmscore.com/methodology/
package rmscore

import (
	"fmt"
	"math"
	"slices"
)

// Formula identifies a calculation method, or the median of all seven methods.
type Formula string

const (
	Consensus Formula = "Consensus Median"
	Epley     Formula = "Epley"
	Brzycki   Formula = "Brzycki"
	Lombardi  Formula = "Lombardi"
	Mayhew    Formula = "Mayhew"
	OConner   Formula = "O'Conner"
	Wathan    Formula = "Wathan"
	Lander    Formula = "Lander"
)

// Estimate reports the selected estimate, range, and seven individual values.
type Estimate struct {
	Value     float64
	Low       float64
	High      float64
	Estimates map[Formula]float64
}

// Estimate1RM estimates a maximum using the supplied load unit ("kg" or "lb").
// A completed single returns the actual load for every method.
func Estimate1RM(weight float64, reps int, unit string, method Formula) (Estimate, error) {
	var limit float64
	switch unit {
	case "kg":
		limit = 900
	case "lb":
		limit = 2000
	default:
		return Estimate{}, fmt.Errorf("unknown weight unit %q", unit)
	}
	if math.IsNaN(weight) || weight <= 0 || weight > limit {
		return Estimate{}, fmt.Errorf("weight must be positive and at most %g %s", limit, unit)
	}
	if reps < 1 || reps > 30 {
		return Estimate{}, fmt.Errorf("reps must be between 1 and 30")
	}

	r := float64(reps)
	values := map[Formula]float64{
		Epley:    weight * (1 + r/30),
		Brzycki:  weight * 36 / (37 - r),
		Lombardi: weight * math.Pow(r, 0.10),
		Mayhew:   100 * weight / (52.2 + 41.9*math.Exp(-0.055*r)),
		OConner:  weight * (1 + 0.025*r),
		Wathan:   100 * weight / (48.8 + 53.8*math.Exp(-0.075*r)),
		Lander:   100 * weight / (101.3 - 2.67123*r),
	}
	sorted := make([]float64, 0, len(values))
	for formula, value := range values {
		if reps == 1 {
			value = weight
			values[formula] = value
		}
		sorted = append(sorted, value)
	}
	slices.Sort(sorted)
	value := sorted[3]
	if method != Consensus {
		var ok bool
		value, ok = values[method]
		if !ok {
			return Estimate{}, fmt.Errorf("unknown 1RM formula %q", method)
		}
	}
	return Estimate{Value: value, Low: sorted[0], High: sorted[6], Estimates: values}, nil
}
