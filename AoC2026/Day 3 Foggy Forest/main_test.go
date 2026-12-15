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

func TestSquaresBonus(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "1_square_axis_aligned",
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
			name: "1_square_tilted_knight_move",
			input: strings.TrimSpace(`
.#...
....#
.....
#....
...#.
`),
			expected: 1,
		},
		{
			name: "1_square_diamond_45_deg",
			input: strings.TrimSpace(`
..#..
.....
#...#
.....
..#..
`),
			expected: 1,
		},
		{
			name: "1_square_tilted_7x7",
			input: strings.TrimSpace(`
....#..
.......
#......
.......
......#
.......
..#....
`),
			expected: 1,
		},
		{
			name: "1_square_smallest_tilted_3x3",
			input: strings.TrimSpace(`
.#.
#.#
.#.
`),
			expected: 1,
		},
		{
			name: "0_squares_tilted_rectangle_not_square",
			input: strings.TrimSpace(`
.#....
#.....
...#..
..#...
`),
			expected: 0,
		},
		{
			name: "6_squares_axis_grid",
			input: strings.TrimSpace(`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`),
			expected: 6,
		},
		{
			name: "6_squares_tilted_grid",
			input: strings.TrimSpace(`
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`),
			expected: 6,
		},
		{
			name: "5_squares_with_noise",
			input: strings.TrimSpace(`
#.###
.##.#
##.##
.#.#.
.##.#
`),
			expected: 5,
		},
		{
			name: "50_squares_full_5x5",
			input: strings.TrimSpace(`
#####
#####
#####
#####
#####
`),
			expected: 50,
		},
		{
			name: "196_squares_full_7x7",
			input: strings.TrimSpace(`
#######
#######
#######
#######
#######
#######
#######
`),
			expected: 196,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SolveFoggyForest([]byte(tc.input))
			got += SolveFoggyForestBonus([]byte(tc.input))

			if got != tc.expected {
				t.Errorf("got %d; want %d", got, tc.expected)
			}
		})
	}
}
