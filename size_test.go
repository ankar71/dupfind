package main

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func TestFormatSizeExamples(t *testing.T) {
	for _, tc := range []struct {
		size uint64
		want string
	}{
		{0, "0 B"}, {1, "1 B"}, {1023, "1023 B"}, {1024, "1 KiB"},
		{1280, "1.25 KiB"}, {1536, "1.5 KiB"}, {1152, "1.13 KiB"},
		{1048570, "1023.99 KiB"}, {1048571, "1 MiB"}, {1048576, "1 MiB"},
		{math.MaxUint64, "16 EiB"}, {1530, "1.49 KiB"}, {3060, "2.99 KiB"},
	} {
		if got := formatSize(tc.size, false); got != tc.want {
			t.Errorf("%d: %q, want %q", tc.size, got, tc.want)
		}
		if got, want := formatSize(tc.size, true), strconv.FormatUint(tc.size, 10)+" bytes"; got != want {
			t.Errorf("byte mode %d: %q, want %q", tc.size, got, want)
		}
	}
}

func TestFormatSizeUnitBoundaries(t *testing.T) {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	for exponent := 1; exponent < len(units); exponent++ {
		scale := uint64(1) << (10 * exponent)
		for _, tc := range []struct {
			size uint64
			want string
		}{
			{scale, "1 " + units[exponent]},
			{scale + 1, "1 " + units[exponent]},
			{scale + scale/8 - 1, "1.12 " + units[exponent]},
			{scale + scale/8, "1.13 " + units[exponent]},
			{scale + scale/8 + 1, "1.13 " + units[exponent]},
			{scale + scale/4, "1.25 " + units[exponent]},
			{scale + scale/2, "1.5 " + units[exponent]},
		} {
			if got := formatSize(tc.size, false); got != tc.want {
				t.Errorf("%d: %q, want %q", tc.size, got, tc.want)
			}
		}
		want := "1 " + units[exponent]
		if exponent == 1 {
			want = "1023 B"
		}
		if got := formatSize(scale-1, false); got != want {
			t.Errorf("%d: %q, want %q", scale-1, got, want)
		}
		if exponent == 1 {
			continue
		}
		// First integer byte count at or above (1024 - 0.005) lower units.
		// The preceding value must not promote. No floating point is involved.
		threshold := scale - (scale/1024)/200
		for _, tc := range []struct {
			size uint64
			want string
		}{
			{threshold - 1, "1023.99 " + units[exponent-1]},
			{threshold, "1 " + units[exponent]},
			{threshold + 1, "1 " + units[exponent]},
		} {
			if got := formatSize(tc.size, false); got != tc.want {
				t.Errorf("%d: %q, want %q", tc.size, got, tc.want)
			}
		}
	}
}

// TestFormatSizeExactOracle compares the bounded production arithmetic with an
// independent arbitrary-precision rational oracle. Sampling each magnitude as
// well as the full uint64 range exercises precision near large unit boundaries.
func TestFormatSizeExactOracle(t *testing.T) {
	rng := rand.New(rand.NewSource(2026))
	for i := 0; i < 10000; i++ {
		value := rng.Uint64()
		if i%2 == 0 {
			value >>= uint(i % 64)
		}
		if got, want := formatSize(value, false), rationalSize(value); got != want {
			t.Fatalf("%d: %q, want %q", value, got, want)
		}
	}
}

// rationalSize is test-only: rational arithmetic and decimal formatting provide
// an independent round-half-up reference without production's two-word division.
func rationalSize(value uint64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	n := new(big.Int).SetUint64(value)
	for exponent := 0; exponent < len(units); exponent++ {
		scale := new(big.Int).Lsh(big.NewInt(1), uint(10*exponent))
		next := new(big.Int).Lsh(new(big.Int).Set(scale), 10)
		if exponent < len(units)-1 && n.Cmp(next) >= 0 {
			continue
		}
		if exponent == 0 {
			return fmt.Sprintf("%d B", value)
		}
		text := new(big.Rat).SetFrac(n, scale).FloatString(2)
		if text == "1024.00" && exponent < len(units)-1 {
			continue
		}
		return strings.TrimRight(strings.TrimRight(text, "0"), ".") + " " + units[exponent]
	}
	panic("unreachable")
}
