package main

import (
	"log/slog"
	"testing"
)

func init() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
}
func TestSolveRhythmicFactory(t *testing.T) {
	buttons := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	maxPresses := 3
	expectedSum := 4268

	got := SolveRhythmicFactory(ParseSequence(buttons))
	if got != expectedSum {
		t.Errorf("SolveRhythmicFactory(%v, %d) = %d; want %d", buttons, maxPresses, got, expectedSum)
	}
}

func TestSolveRhythmicFactoryBonus(t *testing.T) {
	buttons := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	expectedSum := 35332647
	maxPresses := 5000

	got := SolveRhythmicFactoryBonus(ParseSequence(buttons), maxPresses)
	if got != expectedSum {
		t.Errorf("SolveRhythmicFactoryBonus(%v, %d) = %d; want %d", buttons, maxPresses, got, expectedSum)
	}
}

func TestRhythmicFactoryButtonSequences(t *testing.T) {
	tests := []struct {
		name     string
		start    int
		sequence []string
		expected int
	}{
		// Examples from button descriptions
		{name: "append to 0", start: 0, sequence: []string{"3"}, expected: 3},
		{name: "append to non-zero", start: 0, sequence: []string{"3", "3"}, expected: 33},
		{name: "multiply 0", start: 0, sequence: []string{"*11"}, expected: 0},
		{name: "multiply non-zero", start: 123, sequence: []string{"*11"}, expected: 1353},
		{name: "divide rounded down once", start: 118, sequence: []string{"/7"}, expected: 16},
		{name: "divide rounded down twice", start: 118, sequence: []string{"/7", "/7"}, expected: 2},
		{name: "replace digits", start: 101, sequence: []string{"1->8"}, expected: 808},
		{name: "replace 0", start: 0, sequence: []string{"0->8"}, expected: 8},
		{name: "octal once", start: 123, sequence: []string{"oct"}, expected: 173},
		{name: "octal twice", start: 123, sequence: []string{"oct", "oct"}, expected: 255},
		{name: "backspace once", start: 26, sequence: []string{"bksp"}, expected: 2},
		{name: "backspace to 0", start: 26, sequence: []string{"bksp", "bksp"}, expected: 0},
		{name: "backspace on 0", start: 26, sequence: []string{"bksp", "bksp", "bksp"}, expected: 0},

		// Examples from the full walkthrough (starting from 0)
		{name: "0: no buttons pushed", start: 0, sequence: []string{}, expected: 0},
		{name: "1: [9][oct][bksp]", start: 0, sequence: []string{"9", "oct", "bksp"}, expected: 1},
		{name: "2: [9][/2][/2]", start: 0, sequence: []string{"9", "/2", "/2"}, expected: 2},
		{name: "4: [9][/2]", start: 0, sequence: []string{"9", "/2"}, expected: 4},
		{name: "5: [9][oct][/2]", start: 0, sequence: []string{"9", "oct", "/2"}, expected: 5},
		{name: "8: [9][*9][bksp]", start: 0, sequence: []string{"9", "*9", "bksp"}, expected: 8},
		{name: "9: [9]", start: 0, sequence: []string{"9"}, expected: 9},
		{name: "11: [9][oct]", start: 0, sequence: []string{"9", "oct"}, expected: 11},
		{name: "13: [9][oct][oct]", start: 0, sequence: []string{"9", "oct", "oct"}, expected: 13},
		{name: "36: [9][/2][*9]", start: 0, sequence: []string{"9", "/2", "*9"}, expected: 36},
		{name: "40: [9][*9][/2]", start: 0, sequence: []string{"9", "*9", "/2"}, expected: 40},
		{name: "49: [9][9][/2]", start: 0, sequence: []string{"9", "9", "/2"}, expected: 49},
		{name: "81: [9][*9]", start: 0, sequence: []string{"9", "*9"}, expected: 81},
		{name: "89: [9][*9][1->9]", start: 0, sequence: []string{"9", "*9", "1->9"}, expected: 89},
		{name: "99: [9][9]", start: 0, sequence: []string{"9", "9"}, expected: 99},
		{name: "119: [9][oct][9]", start: 0, sequence: []string{"9", "oct", "9"}, expected: 119},
		{name: "121: [9][*9][oct]", start: 0, sequence: []string{"9", "*9", "oct"}, expected: 121},
		{name: "143: [9][9][oct]", start: 0, sequence: []string{"9", "9", "oct"}, expected: 143},
		{name: "729: [9][*9][*9]", start: 0, sequence: []string{"9", "*9", "*9"}, expected: 729},
		{name: "819: [9][*9][9]", start: 0, sequence: []string{"9", "*9", "9"}, expected: 819},
		{name: "891: [9][9][*9]", start: 0, sequence: []string{"9", "9", "*9"}, expected: 891},
		{name: "999: [9][9][9]", start: 0, sequence: []string{"9", "9", "9"}, expected: 999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyRhythmicFactorySequence(tt.start, tt.sequence)
			if got != tt.expected {
				t.Errorf("ApplyRhythmicFactorySequence(%d, %v) = %d; want %d", tt.start, tt.sequence, got, tt.expected)
			}
		})
	}
}
