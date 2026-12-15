package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

func SolvePerilousPierLine(input []byte) int {
outer:
	for L := 1; L < len(input); L++ {
		pattern := bytes.Repeat([]byte{'?'}, L)
		slog.Debug("_________________________ L updated __________________", "L", L)
	inner:
		for i, char := range input {
			if char == '?' {
				slog.Debug("'?' found in input, skipping", "input", input)
				continue inner
			} else if pattern[i%L] == '?' {
				pattern[i%L] = char
			}

			slog.Debug("char found in input", "input", input, "pattern", pattern)
			if pattern[i%L] != input[i] {
				slog.Debug("not matching pattern", "pattern", pattern, "input", input)
				continue outer
			}
		}
		return L
	}
	return len(input)
}

func SolvePerilousPier(inputRaw []string) int {
	var sum int
	for _, line := range inputRaw {
		sum += SolvePerilousPierLine([]byte(line))
	}
	return sum
}

func SolvePerilousPierBonus(input []byte) int {
	return SolvePerilousPierLine(input)
}

func main() {
	startTime := time.Now()
	file, _ := os.ReadFile("input.txt")
	lines := strings.Split(string(file), "\n")

	result := SolvePerilousPier(lines)

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed: ", time.Since(startTime))

	startTimeBonus := time.Now()
	resultBonus := SolvePerilousPierBonus(bytes.ReplaceAll(file, []byte("\n"), nil))

	fmt.Printf("result Bonus: %d\n", resultBonus)
	fmt.Println("Time elapsed only for bonus: ", time.Since(startTimeBonus))
	fmt.Println("Time elapsed: ", time.Since(startTime))
}
