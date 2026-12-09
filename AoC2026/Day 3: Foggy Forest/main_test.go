package main

import (
	"log/slog"
	"strings"
	"testing"
)

func init() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
}

func TestSquares(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "1_square_corners",
			input: strings.TrimSpace(`
#...#
.....
.....
.....
#...#
`),
			expected: 1,
		},
		{
			name: "1_square_rectangular_map",
			input: strings.TrimSpace(`
.#..#
.....
.....
.#..#
`),
			expected: 1,
		},
		{
			name: "1_square_small_2x2",
			input: strings.TrimSpace(`
.....
.....
.##..
.##..
.....
`),
			expected: 1,
		},
		{
			name: "1_square_with_noise",
			input: strings.TrimSpace(`
#.###
.##.#
##.##
.#.#.
.##.#
`),
			expected: 1,
		},
		{
			name: "2_squares_nested",
			input: strings.TrimSpace(`
#..#
.##.
.##.
#..#
`),
			expected: 2,
		},
		{
			name: "2_squares_overlapping",
			input: strings.TrimSpace(`
#...#
.....
..#.#
.....
#.#.#
`),
			expected: 2,
		},
		{
			name: "2_squares_offset",
			input: strings.TrimSpace(`
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`),
			expected: 2,
		},
		{
			name: "2_squares_two_2x2",
			input: strings.TrimSpace(`
.##..
.##.#
.....
#.##.
..##.
`),
			expected: 2,
		},
		{
			name: "5_squares_grid",
			input: strings.TrimSpace(`
#.#.#
.....
#.#.#
.....
#.#.#
`),
			expected: 5,
		},
		{
			name: "30_squares_full_5x5",
			input: strings.TrimSpace(`
#####
#####
#####
#####
#####
`),
			expected: 30,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Replace with your solver function call (or []byte(tc.input) if it takes bytes)
			got := SolveFoggyForest([]byte(tc.input))

			if got != tc.expected {
				t.Errorf("got %d; want %d", got, tc.expected)
			}
		})
	}
}
