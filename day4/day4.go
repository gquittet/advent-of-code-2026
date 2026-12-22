// Package day4
package day4

import (
	"strings"

	"aoc-2026/util"
)

func load() []string {
	return strings.Fields(util.LoadFileData("day4"))
}

func matchesPattern(s string, length int) bool {
	for column := range length {
		color := s[column]
		for i := column + length; i < len(s); i += length {
			if s[i] == '?' {
				continue
			}
			if color != '?' && s[i] != color {
				return false
			}
			color = s[i]
		}
	}
	return true
}

func pattern(s string) int {
	for length := 1; length < len(s); length++ {
		if matchesPattern(s, length) {
			return length
		}
	}
	return len(s)
}

func Part1() int {
	total := 0
	for _, s := range load() {
		total += pattern(s)
	}
	return total
}

func Part2() int {
	return pattern(strings.Join(load(), ""))
}
