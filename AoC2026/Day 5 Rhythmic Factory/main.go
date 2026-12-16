package main

import (
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

type Transform func(int) int

var (
	reInstructions = regexp.MustCompile(`\[([^\[\]]*)\]`)
	reNumber       = regexp.MustCompile(`^\d+$`)
	reUnaryOp      = regexp.MustCompile(`^([*/])(\d+)$`)
	reBinaryOp     = regexp.MustCompile(`^(\d+)->(\d+)$`)
)

func ParseInstruction(inst string) Transform {
	slog.Debug("parsing instruction", "instruction", inst)

	switch {
	case inst == "oct":
		return func(n int) int {
			if n == 0 {
				return 0
			}
			res, mult := 0, 1
			for n > 0 {
				res += (n % 8) * mult
				n /= 8
				mult *= 10
			}
			return res
		}

	case inst == "bksp":
		return func(n int) int { return n / 10 }

	case reNumber.MatchString(inst):
		num := Must(strconv.Atoi(inst))
		return func(input int) int {
			if input < 0 {
				return input*10 - num
			}
			return input*10 + num
		}

	case reUnaryOp.MatchString(inst):
		ops := reUnaryOp.FindStringSubmatch(inst)
		operator := ops[1]
		number := Must(strconv.Atoi(ops[2]))

		switch operator {
		case "*":
			return func(n int) int { return n * number }
		case "/":
			return func(n int) int { return n / number }
		}

	case reBinaryOp.MatchString(inst):
		ops := reBinaryOp.FindStringSubmatch(inst)
		oldStr, newStr := ops[1], ops[2]

		return func(n int) int {
			nStr := strconv.Itoa(n)
			nStr = strings.ReplaceAll(nStr, oldStr, newStr)
			return Must(strconv.Atoi(nStr))
		}
	}
	panic("unreachable")
}

func ParseSequence(instructions []string) []Transform {
	transforms := make([]Transform, len(instructions))
	for i, inst := range instructions {
		transforms[i] = ParseInstruction(inst)
	}
	return transforms
}

func ParseInstructionsFromBytes(input []byte) []Transform {
	matches := reInstructions.FindAllStringSubmatch(string(input), -1)
	rawInstructions := make([]string, 0, len(matches))
	for _, m := range matches {
		rawInstructions = append(rawInstructions, m[1])
	}
	return ParseSequence(rawInstructions)
}

func ApplyRhythmicFactorySequence(start int, sequence []string) int {
	val := start
	for _, inst := range sequence {
		val = ParseInstruction(inst)(val)
	}
	return val
}

func SolveRhythmicFactory(instructions []Transform) int {
	n := len(instructions)
	if n == 0 {
		return 0
	}

	unique := make(map[int]bool, n*n)
	var sum int
	add := func(v int) {
		if _, exists := unique[v]; !exists {
			unique[v] = true
			sum += v
		}
	}

	layer1 := make([]int, n)
	for i, a := range instructions {
		v1 := a(0)
		layer1[i] = v1
		add(v1)
	}

	for _, v1 := range layer1 {
		for _, b := range instructions {
			v2 := b(v1)
			add(v2)
			for _, c := range instructions {
				add(c(v2))
			}
		}
	}

	return sum
}

func SolveRhythmicFactoryBonus(instructions []Transform, maxSteps int) int {
	var visited [10000]bool
	currentLayer := make([]int, 0, 256)
	nextLayer := make([]int, 0, 256)
	currentLayer = append(currentLayer, 0)

	var sum int

	for step := 1; step <= maxSteps; step++ {
		nextLayer = nextLayer[:0]

		for _, val := range currentLayer {
			for _, inst := range instructions {
				next := inst(val)

				if val == 0 && next == 0 {
					continue
				}

				if next >= 0 && next < 10000 && !visited[next] {
					visited[next] = true
					nextLayer = append(nextLayer, next)
					sum += next
				}
			}
		}

		if len(nextLayer) == 0 {
			break
		}
		currentLayer, nextLayer = nextLayer, currentLayer
	}

	return sum
}

func main() {
	startTime := time.Now()
	file, _ := os.ReadFile("input.txt")

	result := SolveRhythmicFactory(ParseInstructionsFromBytes(file))

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed: ", time.Since(startTime))

	startTimeBonus := time.Now()
	resultBonus := SolveRhythmicFactoryBonus(ParseInstructionsFromBytes(file), 5000)

	fmt.Printf("result Bonus: %d\n", resultBonus)
	fmt.Println("Time elapsed only for bonus: ", time.Since(startTimeBonus))
	fmt.Println("Time elapsed: ", time.Since(startTime))
}
