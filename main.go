package main

import (
	"fmt"
	"os"
	"strconv"

	"advent_of_code/day01"
	"advent_of_code/internal/aoc"
)

type solution struct {
	part1, part2 func([]string) int
}

// Register each new day here.
var days = map[int]solution{
	1: {
		func(l []string) int { return day01.Part1(aoc.Ints(l)) },
		func(l []string) int { return day01.Part2(aoc.Ints(l)) },
	},
}

// Usage: go run . <day>
func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <day>")
		os.Exit(1)
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("day must be a number:", os.Args[1])
		os.Exit(1)
	}
	s, ok := days[day]
	if !ok {
		fmt.Printf("day %d is not registered in main.go\n", day)
		os.Exit(1)
	}

	lines := aoc.ReadLines(aoc.InputPath(day, false))
	fmt.Println("Part 1:", s.part1(lines))
	fmt.Println("Part 2:", s.part2(lines))
}
