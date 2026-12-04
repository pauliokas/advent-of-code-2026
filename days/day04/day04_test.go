package day04

import (
	"testing"

	"github.com/pauliokas/advent-of-code-2026/internal/aoctest"
)

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, []aoctest.Case[int]{
		{Name: "example_0", Input: "rgbrgbrgbr", Want: 3},
		{Name: "example_1", Input: "?rv", Want: 2},
		{Name: "example_2", Input: "o??v???y", Want: 5},
		{Name: "example_3", Input: "??bg?v??", Want: 4},
		{Name: "example_4", Input: "??b?????", Want: 1},
		{Name: "example_5", Input: "???", Want: 1},
		{Name: "input", File: "input.txt", Want: 8142},
	})
}

const example = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2, []aoctest.Case[int]{
		{Name: "example", Input: example, Want: 16},
		{Name: "input", File: "input.txt", Want: 1799},
	})
}

func BenchmarkPart1(b *testing.B) { aoctest.Bench(b, Part1) }
func BenchmarkPart2(b *testing.B) { aoctest.Bench(b, Part2) }
