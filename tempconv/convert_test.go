package tempconv

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := []struct {
		name string
		in   float64
		want float64
	}{
		{"freezing", 0, 32},
		{"boiling", 100, 212},
		{"body", 37, 98.6},
		{"minus forty", -40, -40},
		{"below zero", -10, 14},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CelsiusToFahrenheit(tc.in)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("CelsiusToFahrenheit(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		name           string
		from, to, step float64
		want           int
	}{
		{"tens", 0, 100, 10, 11},
		{"single value", 5, 5, 1, 1},
		{"partial tail", 0, 25, 10, 3},
		{"fractional step", 0, 1, 0.25, 5},
		{"zero step", 0, 100, 0, 0},
		{"inverted", 100, 0, 10, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Count(tc.from, tc.to, tc.step); got != tc.want {
				t.Fatalf("Count(%v, %v, %v) = %d, want %d", tc.from, tc.to, tc.step, got, tc.want)
			}
		})
	}
}

func TestRows(t *testing.T) {
	rows := Rows(0, 30, 10)
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want 4", len(rows))
	}
	want := []float64{32, 50, 68, 86}
	for i, row := range rows {
		if math.Abs(row.Fahrenheit-want[i]) > 1e-9 {
			t.Fatalf("row %d = %v, want %v", i, row.Fahrenheit, want[i])
		}
	}
}

func TestRowsStayStableOverLongRanges(t *testing.T) {
	rows := Rows(0, 1000, 0.1)
	last := rows[len(rows)-1]
	if math.Abs(last.Celsius-1000) > 1e-6 {
		t.Fatalf("last Celsius = %v, want 1000", last.Celsius)
	}
}

func TestFormatRow(t *testing.T) {
	got := strings.Fields(FormatRow(Row{Celsius: 0, Fahrenheit: 32}))
	if len(got) != 2 || got[0] != "0.0" || got[1] != "32.0" {
		t.Fatalf("FormatRow = %v, want [0.0 32.0]", got)
	}
}

func TestHeader(t *testing.T) {
	got := strings.Fields(Header())
	if len(got) != 2 || got[0] != "C" || got[1] != "F" {
		t.Fatalf("Header = %v, want [C F]", got)
	}
}

func TestValidateRange(t *testing.T) {
	cases := []struct {
		name           string
		from, to, step float64
		wantErr        error
	}{
		{"valid", 0, 100, 10, nil},
		{"zero step", 0, 100, 0, ErrInvalidStep},
		{"negative step", 0, 100, -5, ErrInvalidStep},
		{"inverted", 10, 0, 1, ErrInvertedRange},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRange(tc.from, tc.to, tc.step)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
