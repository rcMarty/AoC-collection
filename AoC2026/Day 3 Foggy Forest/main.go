package main

import (
	"bytes"
	"fmt"
	"os"
	"time"
)

type Point struct {
	X, Y int
}

func (p Point) Add(other Point) Point {
	return Point{p.X + other.X, p.Y + other.Y}
}

func (p Point) Rotate90() Point {
	return Point{-p.Y, p.X}
}

func parseGrid(input []byte) (map[Point]byte, int, int) {
	grid := make(map[Point]byte)
	input2D := bytes.Split(input, []byte("\n"))
	for y, line := range input2D {
		for x, char := range line {
			grid[Point{x, y}] = char
		}
	}
	return grid, len(input2D[0]), len(input2D)
}

func SolveFoggyForest(inputRaw []byte) int {
	grid, xMax, yMax := parseGrid(inputRaw)

	var rectCount int

	for y := range yMax {
		for x := range xMax {
			currentPoint := Point{x, y}
			switch grid[currentPoint] {
			case '.':
				continue
			case '#':
				for d := 1; d < xMax; d++ {
					dia := currentPoint.Add(Point{d, d})

					if grid[dia] == '#' {

						cornerX := currentPoint.Add(Point{d, 0})
						cornerY := currentPoint.Add(Point{0, d})

						if grid[cornerX] == '#' && grid[cornerY] == '#' {
							rectCount++
						}
					}

				}
			}
		}
	}

	return rectCount
}

func SolveFoggyForestBonus(inputRaw []byte) int {
	grid, xMax, yMax := parseGrid(inputRaw)

	var rectCount int

	for y := range yMax {
		for x := range xMax {
			currentPoint := Point{x, y}
			switch grid[currentPoint] {
			case '.':
				continue
			case '#':
				for dx := 1; dx < xMax; dx++ {
					for dy := 1; dy < yMax; dy++ {
						side := Point{dx, dy}
						side90 := side.Rotate90()

						p2 := currentPoint.Add(side)
						p3 := p2.Add(side90)
						p4 := currentPoint.Add(side90)
						if grid[p2] == '#' && grid[p3] == '#' && grid[p4] == '#' {
							rectCount++
						}
					}
				}
			}
		}
	}

	return rectCount
}

func main() {
	startTime := time.Now()
	file, _ := os.ReadFile("input.txt")

	result := SolveFoggyForest(file)

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed: ", time.Since(startTime))

	startTimeBonus := time.Now()
	result += SolveFoggyForestBonus(file)

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed only for bonus: ", time.Since(startTimeBonus))
	fmt.Println("Time elapsed: ", time.Since(startTime))
}
