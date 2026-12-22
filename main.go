package main

import (
	"fmt"

	"aoc-2026/day1"
	"aoc-2026/day2"
	"aoc-2026/day3"
	"aoc-2026/day4"
	"aoc-2026/day5"
)

var days = [][2]func() int{
	{day1.Part1, day1.Part2},
	{day2.Part1, day2.Part2},
	{day3.Part1, day3.Part2},
	{day4.Part1, day4.Part2},
	{day5.Part1, day5.Part2},
}

func run(day, part int) {
	for i, parts := range days {
		if day != 0 && day != i+1 {
			continue
		}
		for j, fn := range parts {
			if part != 0 && part != j+1 {
				continue
			}
			fmt.Printf("[Day %d] Part %d: %d\n", i+1, j+1, fn())
		}
	}
}

func main() {
	day, part := parseCli()
	run(day, part)
}
