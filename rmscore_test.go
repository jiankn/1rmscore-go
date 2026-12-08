package rmscore_test

import (
	"fmt"
	"math"
	"testing"

	rmscore "github.com/jiankn/1rmscore-go"
)

func ExampleEstimate1RM() {
	result, err := rmscore.Estimate1RM(100, 5, "kg", rmscore.Epley)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%.2f kg\n", result.Value)
	// Output: 116.67 kg
}

func TestEstimate(t *testing.T) {
	result, err := rmscore.Estimate1RM(225, 1, "lb", rmscore.Consensus)
	if err != nil || result.Value != 225 || result.Low != 225 || result.High != 225 || len(result.Estimates) != 7 {
		t.Fatalf("completed single: %+v, %v", result, err)
	}
	result, err = rmscore.Estimate1RM(100, 5, "kg", rmscore.Consensus)
	if err != nil || math.Abs(result.Value-116.5825052912) > 1e-8 || result.Low >= result.Value || result.High <= result.Value {
		t.Fatalf("consensus: %+v, %v", result, err)
	}
}

func TestInvalidEstimates(t *testing.T) {
	cases := []struct {
		weight float64
		reps   int
		unit   string
		method rmscore.Formula
	}{
		{math.NaN(), 5, "kg", rmscore.Epley},
		{901, 5, "kg", rmscore.Epley},
		{100, 31, "kg", rmscore.Epley},
		{100, 5, "st", rmscore.Epley},
		{100, 5, "kg", "Unknown"},
	}
	for _, c := range cases {
		if _, err := rmscore.Estimate1RM(c.weight, c.reps, c.unit, c.method); err == nil {
			t.Errorf("accepted invalid input %+v", c)
		}
	}
}
