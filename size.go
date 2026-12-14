package main

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// formatSize presents an exact byte count without changing it. Byte mode retains
// the v0.1 literal suffix (including "1 bytes"); default mode uses IEC magnitudes,
// rounds half up to hundredths, and promotes rounded 1024 values to the next unit.
// All uint64 inputs are supported, including MaxUint64, which displays as 16 EiB.
func formatSize(size uint64, bytes bool) string {
	if bytes {
		return strconv.FormatUint(size, 10) + " bytes"
	}
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	unit, scale := 0, uint64(1)
	for unit < len(units)-1 && size/scale >= 1024 {
		unit++
		scale *= 1024
	}
	if unit == 0 {
		return strconv.FormatUint(size, 10) + " B"
	}
	hundredths := roundedHundredths(size, scale)
	if hundredths == 102400 && unit < len(units)-1 {
		unit++
		scale *= 1024
		hundredths = roundedHundredths(size, scale)
	}
	number := strconv.FormatUint(hundredths/100, 10)
	if fraction := hundredths % 100; fraction != 0 {
		number += "." + strings.TrimRight(fmt.Sprintf("%02d", fraction), "0")
	}
	return number + " " + units[unit]
}

// roundedHundredths rounds a byte count in the selected IEC unit. scale is a
// power of 1024 from KiB through EiB and size/scale is at most 1023 (15 for EiB).
// The remainder times 100 may exceed uint64, so use a two-word product. Because
// remainder < scale, its scaled quotient is < 100 and bits.Div64 cannot overflow.
func roundedHundredths(size, scale uint64) uint64 {
	whole, remainder := size/scale, size%scale
	high, low := bits.Mul64(remainder, 100)
	fraction, remainder := bits.Div64(high, low, scale)
	if remainder >= scale/2 {
		fraction++
	}
	return whole*100 + fraction
}
