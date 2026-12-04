package main

import (
	"fmt"
	"os"

	flag "github.com/spf13/pflag"
)

func parseCli() (day, part int) {
	flag.IntVarP(&day, "day", "d", 0, "run a single day (default: all)")
	flag.IntVarP(&part, "part", "p", 0, "run a single part, 1 or 2 (default: both)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "aoc-2026 - Advent of Code 2026 runner")
		fmt.Fprintln(os.Stderr, "\nUsage: aoc-2026 [options]\n\nOptions:")
		flag.PrintDefaults()
	}
	flag.Parse()
	return day, part
}
