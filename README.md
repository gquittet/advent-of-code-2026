# aoc-2026

<!--toc:start-->

- [aoc-2026](#aoc-2026)
  - [Requirements](#requirements)
  - [Structure](#structure)
  - [Run](#run)
  - [Adding a new day](#adding-a-new-day)

<!--toc:end-->

Go solutions for [Advent of Code 2026](https://adventofcode.com/2026).

## Requirements

- Go >=1.27.4

## Structure

```text
aoc-2026/
├── go.mod
├── main.go        # runner: CLI flags + list of days
├── util/          # shared helpers (input loading, error handling)
├── day1/          # one package per day
│   └── day1.go    # Part1(), Part2()
└── day2/
    └── day2.go
```

Each day is an independent package exposing `Part1() int` and `Part2() int`.

## Run

From the project root:

```bash
go run .                 # all days, both parts
go run . -d 2            # day 2, both parts
go run . -d 2 -p 1       # day 2, part 1 only
go run . --help          # usage
```

| Flag           | Description                               |
| -------------- | ----------------------------------------- |
| `-d`, `--day`  | Run a single day (default: all)           |
| `-p`, `--part` | Run a single part, 1 or 2 (default: both) |

Output format: `[Day 2] Part 1: 1234`. An out-of-range day or part runs nothing.

Flag parsing uses [`spf13/pflag`](https://github.com/spf13/pflag), which allows
`-d2`, `-d 2` and `--day=2`. Run `go mod tidy` after cloning to fetch it.

## Adding a new day

1. Create a `dayN/` directory with a `dayN.go` file declaring `package dayN`.
1. Put the day's input where `util.LoadFileData` expects it.
1. Expose `Part1()` and `Part2()` returning `int` (capitalized so they are exported).
1. Import the package in `main.go` (`aoc-2026/dayN`) and add
   `{dayN.Part1, dayN.Part2}` to the `days` slice.
