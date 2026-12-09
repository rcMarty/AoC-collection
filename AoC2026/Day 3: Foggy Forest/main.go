package main

import (
	"fmt"
	"os"
	"time"
)

func SolveFoggyForest(input []byte) int {
	return 0
}

func main() {
	startTime := time.Now()
	file, _ := os.ReadFile("input.txt")

	result := SolveFoggyForest(file)

	fmt.Printf("result %d\n", result)
	fmt.Println("Time elapsed: ", time.Since(startTime))
}
