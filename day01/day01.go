package day01

import (
	"cmp"
	"maps"
	"slices"
)

// Part1 solves part 1 of the puzzle.
func Part1(lines []int) int {
	counts := make(map[int]int)

	// gets the occurrences
	for _, value := range lines {
		counts[value]++
	}

	vals := organizer(counts, true)

	// sort and return the three most
	result := 1
	for _, id := range vals[:min(3, len(vals))] {
		result *= id
	}

	return result

}

// Part2 solves part 2 of the puzzle.
func Part2(lines []int) int {
	counts := make(map[int]int)

	for _, value := range lines {
		counts[value]++
	}
	vals := organizer(counts, false)
	result := 1
	for _, id := range vals[:min(3, len(vals))] {
		result *= id
	}
	return result
}

// organizer returns the numbers sorted by count: most frequent first if
// mostFirst is true, least frequent first otherwise.
func organizer(counts map[int]int, mostFirst bool) []int {
	// transform the map into a slice
	vals := slices.Collect(maps.Keys(counts))

	// sort it
	slices.SortFunc(vals, func(a, b int) int {
		if mostFirst {
			return cmp.Compare(counts[b], counts[a])
		}
		return cmp.Compare(counts[a], counts[b])
	})

	return vals
}
