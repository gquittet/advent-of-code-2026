// Package day1
package day1

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"aoc-2026/util"
)

func pick(counts map[string]int, n int, order func(a, b int) int) []string {
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(
			order(counts[a], counts[b]),
			cmp.Compare(a, b),
		)
	})
	return sorted[:min(n, len(sorted))]
}

func ascending(a, b int) int  { return cmp.Compare(a, b) }
func descending(a, b int) int { return cmp.Compare(b, a) }

func product(keys []string) int {
	result := 1
	for _, value := range keys {
		v, err := strconv.Atoi(value)
		util.Check(err)
		result *= v
	}
	return result
}

func countValues() map[string]int {
	data := util.LoadFileData("day1")
	counts := map[string]int{}
	for value := range strings.FieldsSeq(data) {
		counts[value]++
	}
	return counts
}

func Part1() int {
	return product(pick(countValues(), 3, descending))
}

func Part2() int {
	return product(pick(countValues(), 3, ascending))
}
