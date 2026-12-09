package main

import (
	"os"
	"testing"
)

func TestDustyShed(t *testing.T) {
	testFile := "small.txt"
	expected := 186276

	file, err := os.ReadFile("small.txt")
	if err != nil {
		panic(err)
	}

	actual := SolveDustyShed(file, true)
	if actual != expected {
		t.Errorf("SolveDustyShed(%s, true) = %d; expected %d", testFile, actual, expected)
	}

}

func TestDustyShed2(t *testing.T) {
	testFile := "small.txt"
	expected := 193050

	file, err := os.ReadFile("small.txt")
	if err != nil {
		panic(err)
	}

	actual := SolveDustyShed(file, false)
	if actual != expected {
		t.Errorf("SolveDustyShed 2nd star (%s,false) = %d; expected %d", testFile, actual, expected)
	}
}
