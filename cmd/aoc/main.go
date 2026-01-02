package main

import (
	"flag"
	"fmt"
	"github.com/christoph-blessing/aoc2025/pkg/aoc"
)

func main() {
	var day int
	flag.IntVar(&day, "day", 1, "day to solve")

	var part int
	flag.IntVar(&part, "part", 1, "part to solve")

	flag.Parse()

	fmt.Printf("Solving part %d of day %d\n", part, day)
	answer, err := aoc.Run(day, part)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Answer: %d\n", answer)
	}
}
