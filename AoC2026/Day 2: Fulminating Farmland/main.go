package main

import (
	"fmt"
	"log/slog"
	"os"
)

func SolveFulminatingFarmland() int {
	return 0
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
		slog.Debug("StepIndex %d: Step:%c\n", stepIndex, step)
		pointerIndex := p.pointer
		slog.Debug("PointerIndex %d\n", pointerIndex)

		if stepIndex > pointerIndex {
			stepsSum += int(stepIndex - pointerIndex)
			p.pointer = p._path[step]
			slog.Debug("StepsSum %d, p.pointer: %d\n", stepsSum, p.pointer)
			continue
		}
		stepIndex += 6
		stepsSum += int(stepIndex - pointerIndex)
		p.pointer = p._path[step]
		slog.Debug("StepsSum %d, p.pointer: %d\n", stepsSum, p.pointer)
	}

	return stepsSum
}

func main() {

	path := map[byte]byte{
		'r': 0,
		'o': 1,
		'y': 2,
		'b': 3,
		'g': 4,
		'v': 5,
	}

	file, _ := os.ReadFile("input.txt")

	result := SolveFarmland(robot{
		_path:   path,
		program: file,
		pointer: 0,
	})

	fmt.Printf("result %d\n", result)

}
