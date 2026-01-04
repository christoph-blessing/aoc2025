package day02

import (
	"os"
	"strconv"
	"strings"
)

type Solver struct{}

func (v Solver) Part1() (int, error) {
	bytes, err := os.ReadFile("inputs/day02.txt")
	if err != nil {
		return 0, err
	}
	input := strings.Trim(string(bytes), "\n")

	answer := 0

	ranges := strings.Split(input, ",")
	for _, r := range ranges {
		boundsStr := strings.Split(r, "-")
		bounds := make([]int, 0, len(boundsStr))
		for _, bStr := range boundsStr {
			b, err := strconv.Atoi(bStr)
			if err != nil {
				return 0, err
			}
			bounds = append(bounds, b)
		}

		start := bounds[0]
		end := bounds[1]
		for id := start; id <= end; id++ {
			idStr := strconv.Itoa(id)
			midpoint := len(idStr) / 2
			firstHalf := idStr[:midpoint]
			secondHalf := idStr[midpoint:]
			if firstHalf == secondHalf {
				answer += id
			}
		}
	}
	return answer, nil
}

func (v Solver) Part2() (int, error) {
	return 42, nil
}
