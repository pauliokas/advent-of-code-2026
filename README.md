# Advent of Code 2026

Solutions for [Advent of Code 2026](https://adventofcode.com/2026) written in Go.

## Layout

```
days/dayNN/
  dayNN.go           Part1 / Part2 (func(input string) T) and parsing
  dayNN_test.go      expected answers as table rows, plus benchmarks
  testdata/
    input.txt        personal puzzle input, not committed
internal/aoctest/    shared test helpers
```

Puzzle inputs are not committed ([as requested by AoC](https://adventofcode.com/2026/about)).
Without `testdata/input.txt`, the `input` cases are skipped and the examples still run.

## Running

```bash
make test                                   # all days
go test ./days/day01                        # one day
go test ./days/day01 -run 'TestPart2/example' -v   # one case
make bench                                  # benchmarks on the real inputs
```

## Adding a day

Copy an existing day, rename the package, and fill in `example` and the expected answers.
Until an answer is known, leave `Want` at `0`: the failure message prints the computed value.

Extra tests go in as more rows in the same table, or as ordinary `TestXxx` functions for helpers.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
