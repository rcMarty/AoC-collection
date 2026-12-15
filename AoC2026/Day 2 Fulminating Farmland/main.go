package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"time"
)

var path = map[byte]byte{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

type robot struct {
	_path   map[byte]byte
	program []byte
	pointer byte
}

func SolveFarmland(p robot) int {
	stepsSum := 0

	for _, step := range p.program {
		slog.Debug("------ nový krok ------", "step", string(step))

		stepIndex := p._path[step]
		slog.Debug("načten index kroku", "step", string(step), "stepIndex", stepIndex)

		pointerIndex := p.pointer
		slog.Debug("aktuální pointer", "pointerIndex", pointerIndex)

		if stepIndex > pointerIndex {
			stepsSum += int(stepIndex - pointerIndex)
			p.pointer = p._path[step]
			slog.Debug("posun vpřed", "stepsSum", stepsSum, "pointer", p.pointer)
			continue
		}

		stepIndex += 6
		stepsSum += int(stepIndex - pointerIndex)
		p.pointer = p._path[step]
		slog.Debug("posun přes konec", "stepsSum", stepsSum, "pointer", p.pointer)
	}

	return stepsSum
}

func rearrangeCode(s []byte) []byte {
	count := make(map[byte]int)
	for _, char := range s {
		count[char]++
	}

	order := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	result := make([]byte, 0, len(s))

	for _, ch := range order {
		result = append(result, bytes.Repeat([]byte{ch}, count[ch])...)
	}
	return result
}

func main() {
	startTime := time.Now()
	file, _ := os.ReadFile("input.txt")

	result := SolveFarmland(robot{
		_path:   path,
		program: rearrangeCode(file),
		pointer: 0,
	})

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed: ", time.Since(startTime))
}
