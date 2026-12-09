package main

import (
	"log/slog"
	"testing"
)

func init() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
}

func TestDustyShed1(t *testing.T) {
	program := "roygbv"
	expSteps := 11

	result := SolveFarmland(robot{
		_path:   path,
		program: []byte(program),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}

func TestDustyShed2(t *testing.T) {
	program := "vbgyor"
	expSteps := 30

	result := SolveFarmland(robot{
		_path:   path,
		program: []byte(program),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}

func TestDustyShed3(t *testing.T) {
	program := "vvvvvv"
	expSteps := 35

	result := SolveFarmland(robot{
		_path:   path,
		program: []byte(program),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}

// BONUS

func TestDustyShedBonus1(t *testing.T) {
	program := "rybryb"
	expSteps := 32

	result := SolveFarmland(robot{
		_path:   path,
		program: rearrangeCode([]byte(program)),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}

func TestDustyShedBonus2(t *testing.T) {
	program := "vrvbvg"
	expSteps := 33

	result := SolveFarmland(robot{
		_path:   path,
		program: rearrangeCode([]byte(program)),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}

func TestDustyShedBonus3(t *testing.T) {
	program := "groovyyoyo"
	expSteps := 55

	result := SolveFarmland(robot{
		_path:   path,
		program: rearrangeCode([]byte(program)),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}

func TestDustyShedBonus4(t *testing.T) {
	program := "roygbvroygbvroygbv"
	expSteps := 103

	result := SolveFarmland(robot{
		_path:   path,
		program: rearrangeCode([]byte(program)),
		pointer: 0,
	})

	if result != expSteps {
		t.Errorf("got %d, want %d", result, expSteps)
	}
}
