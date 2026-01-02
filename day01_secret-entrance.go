package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	bytes, err := os.ReadFile("inputs/day1.txt")
	if err != nil {
		log.Fatal(err)
	}

	text := string(bytes)

	dial := 50
	dialMax := 99
	part1Count := 0
	part2Count := 0

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		direction := string(line[0])

		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Fatal(err)
		}

		points := make([]int, 0, distance)
		for i := 1; i <= distance; i++ {
			switch direction {
			case "L":
				dial -= 1
			case "R":
				dial += 1
			default:
				log.Fatal("Unknown direction")
			}

			switch dial {
			case -1:
				dial = 99
			case dialMax + 1:
				dial = 0
			}

			points = append(points, dial)
		}

		if points[len(points)-1] == 0 {
			part1Count += 1
		}

		for _, v := range points {
			if v == 0 {
				part2Count += 1
			}
		}
	}

	fmt.Printf("Part 1: %d\n", part1Count)
	fmt.Printf("Part 2: %d\n", part2Count)
}
