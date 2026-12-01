package day01

import (
	"testing"

	"advent_of_code/internal/aoc"
)

// Tests run with the package dir as cwd, hence the ../ prefix.
func example() []string {
	return aoc.ReadLines("../" + aoc.InputPath(1, true))
}

func TestPart1(t *testing.T) {
	want := 0 // TODO: expected answer from the puzzle text
	if got := Part1(aoc.Ints(example())); got != want {
		t.Errorf("Part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 0 // TODO: unlocked after part 1
	if got := Part2(aoc.Ints(example())); got != want {
		t.Errorf("Part2 = %d, want %d", got, want)
	}
}
