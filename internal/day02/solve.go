package day02

import (
	"os"
	"strconv"
	"strings"
)

type Solver struct{}

func (v Solver) Part1() (int, error) {
	return getAnswer(isValidIDPart1)
}

func (v Solver) Part2() (int, error) {
	return getAnswer(isValidIDPart2)
}

func getAnswer(isValidIdFunc func(string) bool) (int, error) {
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
			if idStr := strconv.Itoa(id); isValidIdFunc(idStr) {
				answer += id
			}
		}
	}
	return answer, nil
}

func isValidIDPart1(id string) bool {
	midpoint := len(id) / 2
	firstHalf := id[:midpoint]
	secondHalf := id[midpoint:]
	return firstHalf == secondHalf
}

func isValidIDPart2(id string) bool {
	for partsCount := 2; partsCount <= len(id); partsCount++ {
		if len(id)%partsCount != 0 {
			continue
		}
		partLength := len(id) / partsCount
		start := 0
		end := partLength
		firstPart := id[start:end]
		isValid := true
		for end < len(id) {
			start += partLength
			end += partLength
			part := id[start:end]
			if part != firstPart {
				isValid = false
				break
			}
		}
		if isValid {
			return true
		}
	}
	return false
}
