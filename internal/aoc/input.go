// Package aoc holds helpers shared by every day's solution.
package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// InputPath builds the path to a day's puzzle input, e.g. InputPath(1, false) -> input/day01.txt
// and InputPath(1, true) -> input/day01_example.txt.
func InputPath(day int, example bool) string {
	name := fmt.Sprintf("day%02d", day)
	if example {
		name += "_example"
	}
	return filepath.Join("input", name+".txt")
}

// ReadLines returns the file's lines with line endings (\n or \r\n) and the
// trailing newline removed. It panics on error: for AoC, failing loudly beats
// threading errors through every solution.
func ReadLines(path string) []string {
	return strings.Split(ReadString(path), "\n")
}

// ReadString returns the whole file as a string, normalized to \n line endings
// and with trailing newlines trimmed.
func ReadString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("aoc: reading %s: %v", path, err))
	}
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.TrimRight(s, "\n")
}

// ReadBlocks splits the input on blank lines, returning each block's lines.
// Handy for days where the input is groups separated by an empty line.
func ReadBlocks(path string) [][]string {
	var blocks [][]string
	for _, b := range strings.Split(ReadString(path), "\n\n") {
		blocks = append(blocks, strings.Split(b, "\n"))
	}
	return blocks
}

// Ints converts each line to an int. It panics if a line isn't a number.
func Ints(lines []string) []int {
	nums := make([]int, len(lines))
	for i, l := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(l))
		if err != nil {
			panic(fmt.Sprintf("aoc: line %d (%q) is not an int: %v", i+1, l, err))
		}
		nums[i] = n
	}
	return nums
}
