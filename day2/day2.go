// Package day2
package day2

import (
	"strings"

	"aoc-2026/util"
)

const (
	colors  = "roygbv"
	biggest = "rvbgyo" // Biggest: r + [oygbv] in reverse so [vbgyo]
)

func travel(data string) int {
	total, cur := 0, 0
	length := len(colors)
	for _, c := range data {
		pos := strings.IndexRune(colors, c)
		// Score is the forward distance from cur to pos on the colors cycle.
		// Staying on the same color costs a full lap, can't stay on the start color.
		// The -1/+1 shifts the modulo range from [0, 5] to [1, 6].
		score := (pos-cur+length-1)%length + 1
		total += score
		cur = pos
	}
	return total
}

func Part1() int {
	return travel(strings.TrimSpace(util.LoadFileData("day2")))
}

func biggestPath(data string) string {
	var sb strings.Builder
	for _, c := range biggest {
		sb.WriteString(strings.Repeat(string(c), strings.Count(data, string(c))))
	}
	return sb.String()
}

func Part2() int {
	return travel(biggestPath(strings.TrimSpace(util.LoadFileData("day2"))))
}
