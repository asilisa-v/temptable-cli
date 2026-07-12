// Package tempconv converts Celsius readings to Fahrenheit and renders
// fixed-step comparison tables.
package tempconv

import (
	"errors"
	"fmt"
	"math"
)

// Scale is the Fahrenheit degrees gained per Celsius degree.
const Scale = 9.0 / 5.0

// Offset is the Fahrenheit value at zero degrees Celsius.
const Offset = 32.0

// Row is one line of the comparison table.
type Row struct {
	Celsius    float64
	Fahrenheit float64
}

// ErrInvalidStep reports a step that cannot advance the cursor.
var ErrInvalidStep = errors.New("tempconv: step must be greater than zero")

// ErrInvertedRange reports a range whose upper bound sits below the lower one.
var ErrInvertedRange = errors.New("tempconv: to must not be below from")

// CelsiusToFahrenheit converts a single reading.
func CelsiusToFahrenheit(c float64) float64 {
	return c*Scale + Offset
}

// ValidateRange reports whether a range can produce a table.
func ValidateRange(from, to, step float64) error {
	if math.IsNaN(from) || math.IsNaN(to) || math.IsNaN(step) {
		return errors.New("tempconv: bounds must be numbers")
	}
	if math.IsInf(from, 0) || math.IsInf(to, 0) || math.IsInf(step, 0) {
		return errors.New("tempconv: bounds must be finite")
	}
	if step <= 0 {
		return ErrInvalidStep
	}
	if to < from {
		return ErrInvertedRange
	}
	return nil
}

// Count returns the number of rows a validated range produces.
func Count(from, to, step float64) int {
	if step <= 0 || to < from {
		return 0
	}
	span := (to - from) / step
	return int(math.Floor(span+1e-9)) + 1
}

// Rows builds every row of a validated range.
func Rows(from, to, step float64) []Row {
	n := Count(from, to, step)
	rows := make([]Row, 0, n)
	for i := 0; i < n; i++ {
		c := from + float64(i)*step
		rows = append(rows, Row{Celsius: c, Fahrenheit: CelsiusToFahrenheit(c)})
	}
	return rows
}

// Header renders the column banner.
func Header() string {
	return fmt.Sprintf("%8s %10s", "C", "F")
}

// FormatRow renders one row with a single decimal place per column.
func FormatRow(r Row) string {
	return fmt.Sprintf("%8.1f %10.1f", r.Celsius, r.Fahrenheit)
}
