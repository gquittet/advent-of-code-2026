// Package day5
package day5

import (
	"math"
	"strconv"
	"strings"

	"aoc-2026/util"
)

func load() []string {
	return strings.Fields(util.LoadFileData("day5"))
}

func number(s string) int {
	n, err := strconv.Atoi(s)
	util.Check(err)
	return n
}

func press(value int, button string) int {
	key := button[1 : len(button)-1]
	switch key {
	case "bksp":
		return value / 10
	case "oct":
		return number(strconv.FormatInt(int64(value), 8))
	}
	switch key[0] {
	case '*':
		return value * number(key[1:])
	case '/':
		return value / number(key[1:])
	}
	if from, to, ok := strings.Cut(key, "->"); ok {
		return number(strings.ReplaceAll(strconv.Itoa(value), from, to))
	}
	return number(strconv.Itoa(value) + key)
}

func reachableSum(buttons []string, presses, maxValue int) int {
	seen := map[int]bool{0: true}
	current := []int{0}
	total := 0
	for len(current) > 0 && presses > 0 {
		var next []int
		for _, value := range current {
			for _, button := range buttons {
				n := press(value, button)
				if n > maxValue || seen[n] {
					continue
				}
				seen[n] = true
				total += n
				next = append(next, n)
			}
		}
		current = next
		presses--
	}
	return total
}

func Part1() int {
	return reachableSum(load(), 3, math.MaxInt)
}

func Part2() int {
	return reachableSum(load(), math.MaxInt, 9999)
}
