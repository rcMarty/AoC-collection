package main

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type item struct {
	key int
	val int
}

func SolveDustyShed(file []byte, max bool) int {

	count := make(map[int]int)

	scanner := bufio.NewScanner(bytes.NewReader(file))
	for scanner.Scan() {
		num, _ := strconv.Atoi(scanner.Text())
		count[num]++
	}

	results := make([]item, 0, len(count))
	for num, count := range count {
		results = append(results, item{num, count})
	}
	slices.SortFunc(results, func(i, j item) int {
		return cmp.Compare(j.val, i.val)
	})

	multiply := 1
	if max {
		for _, p := range results[:3] {
			fmt.Printf("%d %d\n", p.key, p.val)
			multiply *= p.key
		}
	} else {
		for _, p := range results[len(results)-3:] {
			fmt.Printf("%d %d\n", p.key, p.val)
			multiply *= p.key
		}
	}

	return multiply
}

func main() {

	file, err := os.ReadFile("input.txt")
	fmt.Println("number of lines:", len(strings.Split(strings.TrimSpace(string(file)), "\n")))
	if err != nil {
		panic(err)
	}

	startTime := time.Now()

	result := SolveDustyShed(file, true)
	resultLeast := SolveDustyShed(file, false)

	endTime := time.Now()

	fmt.Printf("RESULT: `%d`", result)
	fmt.Printf("\nRESULT 2nd star: `%d`", resultLeast)
	fmt.Printf("\n Elapsed time: %s\n", endTime.Sub(startTime))
}
