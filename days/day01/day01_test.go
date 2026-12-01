package day01

import (
	"testing"

	"github.com/pauliokas/advent-of-code-2026/internal/aoctest"
)

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, []aoctest.Case[int]{
		{Name: "example", Input: example, Want: 186276},
		{Name: "input", File: "input.txt", Want: 687028804},
	})
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2, []aoctest.Case[int]{
		{Name: "example", Input: example, Want: 193050},
		{Name: "input", File: "input.txt", Want: 312967830},
	})
}

func BenchmarkPart1(b *testing.B) { aoctest.Bench(b, Part1) }
func BenchmarkPart2(b *testing.B) { aoctest.Bench(b, Part2) }
