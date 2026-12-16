package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strconv"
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

func parseInstructions(input []byte) []Transform {
	reInstructions := regexp.MustCompile(`\[([^\[\]]*)\]`)

	reNumber := regexp.MustCompile(`\d+`)
	reUnaryOp := regexp.MustCompile(`(?s)(.+?)(\d+)`)
	reBinaryOp := regexp.MustCompile(`(?s)(\d+)(.*?)(\d+)`)

	var ret []Transform
	for _, match := range reInstructions.FindAllStringSubmatch(string(input), -1) {
		match := match[1]
		slog.Debug("instruction parsed", "instruction", match)

		switch {
		case match == "oct":
			fn := func(n int) int {
				res, mult := 0, 1
				for n > 0 {
					res += (n % 8) * mult
					n /= 8
					mult *= 10
				}
				return res
			}
			ret = append(ret, fn)
		case match == "bksp":
			fn := func(n int) int {
				str := strconv.Itoa(n)
				if len(str) > 0 {
					return Must(strconv.Atoi(str[:len(str)-1]))
				} else {
					return 0
				}
			}
			ret = append(ret, fn)
		case reNumber.MatchString(match):
			fn := func(input int) int {
				num := Must(strconv.Atoi(match))
				if input < 0 {
					return input*10 - num
				}
				return input*10 + num
			}
			ret = append(ret, fn)
		case reUnaryOp.MatchString(match):
			ops := reUnaryOp.FindStringSubmatch(match)
			if len(ops) < 2 {
				panic("few arguments")
			}
			operator := ops[1]
			number := Must(strconv.Atoi(ops[2]))
			switch operator {
			case "*":
				ret = append(ret, func(n int) int { return number * n })
			case "/":
				ret = append(ret, func(n int) int { return number / n })
			}
		case reBinaryOp.MatchString(match):
			ops := reBinaryOp.FindStringSubmatch(match)
			if len(ops) < 3 {
				panic("few arguments")
			}
			operator := ops[2]
			number1 := ops[1]
			number2 := ops[3]
			switch operator {
			case "->":
				ret = append(ret, func(n int) int {
					n_str := strconv.Itoa(n)
					n_str = string(bytes.ReplaceAll([]byte(n_str), []byte(number1), []byte(number2)))
					return Must(strconv.Atoi(n_str))
				})

			}
		}
	}
	return ret
}

func ApplyRhythmicFactorySequence(start int, sequence []Transform) int {
	return Pipe(sequence...)(start)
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
