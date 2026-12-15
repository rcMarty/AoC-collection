package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func init() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
}
func TestSolvePerilousPierLine(t *testing.T) {
	tests := []struct {
		name     string
		barcode  string
		expected int
	}{
		// Examples from the problem description
		{
			name:     "repeating exact pattern",
			barcode:  "rgbrgbrgbr",
			expected: 3, // "rgb" -> rgbrgbrgbr
		},
		{
			name:     "leading wildcard allowing period 2",
			barcode:  "?rv",
			expected: 2, // "vr" -> vrv
		},
		{
			name:     "period 5 with wildcards",
			barcode:  "o??v???y",
			expected: 5, // e.g., "ovyvo" -> ovyvoovy
		},
		{
			name:     "period 4 with wildcards",
			barcode:  "??bg?v??",
			expected: 4, // e.g., "bvbg" -> bvbgbvbg
		},
		{
			name:     "single known character",
			barcode:  "??b?????",
			expected: 1, // "b" -> bbbbbbbb
		},
		{
			name:     "all wildcards",
			barcode:  "???",
			expected: 1, // any color, e.g., "r" -> rrr
		},

		// Edge and special cases
		{
			name:     "single character known",
			barcode:  "g",
			expected: 1,
		},
		{
			name:     "single character unknown",
			barcode:  "?",
			expected: 1,
		},
		{
			name:     "no compression possible",
			barcode:  "roygbv",
			expected: 6,
		},
		{
			name:     "conflict forces full length",
			barcode:  "r?????o",
			expected: 4, // rroo -> r??? ??o?
		},
		{
			name:     "conflict at the very end",
			barcode:  "rgbrgbrgbo",
			expected: 10, // last character breaks periods 3, 6, and 9
		},
		{
			name:     "wildcards bridging two parts of pattern",
			barcode:  "r?b?g?r?b?",
			expected: 3, // "rgb" -> rgbrgbrgbr
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SolvePerilousPierLine([]byte(tt.barcode))
			if got != tt.expected {
				t.Errorf("MinInstructions(%q) = %d; want %d", tt.barcode, got, tt.expected)
			}
		})
	}
}

func TestPerilousPier(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	barcodes := strings.Split(strings.TrimSpace(input), "\n")
	expectedTotal := 16 // 3 + 2 + 5 + 4 + 1 + 1

	got := SolvePerilousPier(barcodes)
	if got != expectedTotal {
		t.Errorf("TotalInstructions() = %d; want %d", got, expectedTotal)
	}
}

func TestPerilousPierBonus(t *testing.T) {
	rawInput := `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

	cleaned := bytes.ReplaceAll([]byte(rawInput), []byte("\n"), nil)
	expected := 16 // e.g., "rrovbrgogryybvro"

	got := SolvePerilousPierLine(cleaned)
	if got != expected {
		t.Errorf("SolvePerilousPierLine(%q) = %d; want %d", cleaned, got, expected)
	}
}
