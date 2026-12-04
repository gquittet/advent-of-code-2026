package main

import (
	"fmt"
)

var days = [][2]func() int{}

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
