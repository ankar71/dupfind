package main

import (
	"math"
	"testing"
)

func TestCheckedArithmetic(t *testing.T) {
	tests := []struct {
		name       string
		operation  func(uint64, uint64) (uint64, error)
		a, b, want uint64
		overflow   bool
	}{
		{"add zero", checkedAdd, 0, 0, 0, false},
		{"add boundary", checkedAdd, math.MaxUint64 - 1, 1, math.MaxUint64, false},
		{"add overflow", checkedAdd, math.MaxUint64, 1, 0, true},
		{"multiply zero", checkedMultiply, math.MaxUint64, 0, 0, false},
		{"multiply zero first", checkedMultiply, 0, math.MaxUint64, 0, false},
		{"multiply boundary", checkedMultiply, math.MaxUint64, 1, math.MaxUint64, false},
		{"multiply blocks", checkedMultiply, 3, 512, 1536, false},
		{"multiply overflow", checkedMultiply, math.MaxUint64/512 + 1, 512, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.operation(tt.a, tt.b)
			if got != tt.want || (err != nil) != tt.overflow {
				t.Fatalf("got %d, %v; want %d, overflow=%t", got, err, tt.want, tt.overflow)
			}
		})
	}
}
