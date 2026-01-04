package aoc

import (
	"fmt"
	"github.com/christoph-blessing/aoc2025/internal/day01"
	"github.com/christoph-blessing/aoc2025/internal/day02"
)

type UnknownPart int

func (e UnknownPart) Error() string {
	return fmt.Sprintf("Unknown part: %d", e)
}

type UnknownDay int

func (e UnknownDay) Error() string {
	return fmt.Sprintf("Unknown day: %d", e)
}

func Run(day int, part int) (int, error) {
	solver, ok := registry[day]
	if !ok {
		return 0, UnknownDay(day)
	}

	switch part {
	case 1:
		return solver.Part1()
	case 2:
		return solver.Part2()
	default:
		return 0, UnknownPart(part)
	}
}

type Solver interface {
	Part1() (int, error)
	Part2() (int, error)
}

var registry = map[int]Solver{
	1: day01.Solver{},
	2: day02.Solver{},
}
