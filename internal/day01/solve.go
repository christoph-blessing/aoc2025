package day01

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const Start = 50
const Max = 99

type Solver struct{}

func (v Solver) Part1() (int, error) {
	lines, err := readInputLines()
	if err != nil {
		return 0, err
	}

	dial := Start
	count := 0
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		direction, distance, err := parseLine(line)
		if err != nil {
			return 0, err
		}

		points, err := getDialPositions(dial, direction, distance)
		if err != nil {
			return 0, err
		}

		dial = points[len(points)-1]

		if dial == 0 {
			count += 1
		}
	}

	return count, nil
}

func (v Solver) Part2() (int, error) {
	lines, err := readInputLines()
	if err != nil {
		return 0, err
	}

	dial := Start
	count := 0
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		direction, distance, err := parseLine(line)
		if err != nil {
			return 0, err
		}

		points, err := getDialPositions(dial, direction, distance)
		if err != nil {
			return 0, err
		}

		dial = points[len(points)-1]

		for _, v := range points {
			if v == 0 {
				count += 1
			}
		}
	}

	return count, nil
}

func readInputLines() ([]string, error) {
	bytes, err := os.ReadFile("inputs/day01.txt")
	if err != nil {
		return nil, err
	}

	text := string(bytes)

	lines := strings.Split(text, "\n")
	return lines, nil
}

func parseLine(line string) (string, int, error) {
	direction := string(line[0])

	distance, err := strconv.Atoi(line[1:])
	if err != nil {
		return "", 0, err
	}

	return direction, distance, nil
}

type unknownDirection string

func (e unknownDirection) Error() string {
	return fmt.Sprintf("Unknown direction: %s", string(e))
}

func getDialPositions(start int, direction string, count int) ([]int, error) {
	current := start
	positions := make([]int, 0, count)
	for i := 1; i <= count; i++ {
		switch direction {
		case "L":
			current -= 1
		case "R":
			current += 1
		default:
			return nil, unknownDirection(direction)
		}

		switch current {
		case -1:
			current = Max
		case Max + 1:
			current = 0
		}

		positions = append(positions, current)
	}
	return positions, nil
}
