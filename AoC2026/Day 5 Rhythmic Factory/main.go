package main

import (
	"bytes"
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

func Pipe(fns ...Transform) Transform {
	return func(initial int) int {
		val := initial
		for _, fn := range fns {
			val = fn(val)
		}
		return val
	}
}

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
		return func(n int) int {
			str := strconv.Itoa(n)
			if len(str) <= 1 {
				return 0
			}
			return Must(strconv.Atoi(str[:len(str)-1]))
		}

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
	transforms := make([]Transform, 0, len(instructions))
	for _, inst := range instructions {
		fn := ParseInstruction(inst)
		transforms = append(transforms, fn)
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
	transforms := ParseSequence(sequence)
	return Pipe(transforms...)(start)
}

func SolveRhythmicFactory(buttons []string, maxPresses int) int {
	return 0
}

func SolveRhythmicFactoryBonus(input []byte) int {
	return -1
}

func main() {
	startTime := time.Now()
	file, _ := os.ReadFile("input.txt")

	result := 0 //SolveRhythmicFactory()

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed: ", time.Since(startTime))

	startTimeBonus := time.Now()
	resultBonus := SolveRhythmicFactoryBonus(bytes.ReplaceAll(file, []byte("\n"), nil))

	fmt.Printf("result Bonus: %d\n", resultBonus)
	fmt.Println("Time elapsed only for bonus: ", time.Since(startTimeBonus))
	fmt.Println("Time elapsed: ", time.Since(startTime))
}
