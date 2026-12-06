// Package day3
package day3

import (
	"strings"

	"aoc-2026/util"
)

func all[T any](slice []T, fn func(T) bool) bool {
	for _, item := range slice {
		if !fn(item) {
			return false
		}
	}
	return true
}

type grid []string

func load() grid {
	return strings.Fields(util.LoadFileData("day3"))
}

func (g grid) isTree(y, x int) bool {
	return y >= 0 && y < len(g) && x >= 0 && x < len(g[0]) && g[y][x] == '#'
}

func (g grid) countSquares(rotated bool) int {
	count := 0
	for row := range g {
		for column := range len(g[row]) {
			if rotated {
				count += countSquareWithRotation(g, row, column)
			} else {
				count += countSquares(g, row, column)
			}
		}
	}
	return count
}

func countSquares(g grid, row, column int) int {
	if g[row][column] != '#' {
		return 0
	}

	count := 0
	for distance := 1; row+distance < len(g) && column+distance < len(g[row]); distance++ {
		tiles := []byte{g[row][column+distance], g[row+distance][column], g[row+distance][column+distance]}
		if all(tiles, func(item byte) bool { return item == '#' }) {
			count++
		}
	}
	return count
}

func countSquareWithRotation(g grid, row, column int) int {
	if !g.isTree(row, column) {
		return 0
	}

	count := 0
	for distanceRow := 1; distanceRow < len(g); distanceRow++ {
		for distanceColumn := range len(g[0]) {
			if g.isTree(row+distanceRow, column+distanceColumn) &&
				g.isTree(row+distanceRow-distanceColumn, column+distanceColumn+distanceRow) &&
				g.isTree(row-distanceColumn, column+distanceRow) {
				count++
			}
		}
	}
	return count
}

func Part1() int {
	return load().countSquares(false)
}

func Part2() int {
	return load().countSquares(true)
}
