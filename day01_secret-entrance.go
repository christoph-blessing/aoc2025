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
	dialMax := 100
	count := 0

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

		remainder := distance % dialMax
		if direction == "L" {
			dial -= remainder
		} else {
			dial += remainder
		}

		if dial < 0 {
			dial += dialMax
		} else if dial >= dialMax {
			dial -= dialMax
		}

		if dial == 0 {
			count += 1
		}
	}

	fmt.Printf("Answer: %d\n", count)
}
