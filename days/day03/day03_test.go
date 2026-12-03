package day03

import (
	"testing"

	"github.com/pauliokas/advent-of-code-2026/internal/aoctest"
)

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, []aoctest.Case[int]{
		{Name: "example_0", File: "example_1_0.txt", Want: 1},
		{Name: "example_1", File: "example_1_1.txt", Want: 1},
		{Name: "example_2", File: "example_1_2.txt", Want: 1},
		{Name: "example_3", File: "example_1_3.txt", Want: 1},
		{Name: "example_4", File: "example_1_4.txt", Want: 2},
		{Name: "example_5", File: "example_1_5.txt", Want: 2},
		{Name: "example_6", File: "example_1_6.txt", Want: 2},
		{Name: "example_7", File: "example_1_7.txt", Want: 2},
		{Name: "example_8", File: "example_1_8.txt", Want: 5},
		{Name: "example_9", File: "example_1_9.txt", Want: 30},
		{Name: "input", File: "input.txt", Want: 327},
	})
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2, []aoctest.Case[int]{
		{Name: "example_0", File: "example_2_0.txt", Want: 1},
		{Name: "example_1", File: "example_2_1.txt", Want: 1},
		{Name: "example_2", File: "example_2_2.txt", Want: 1},
		{Name: "example_3", File: "example_2_3.txt", Want: 1},
		{Name: "example_4", File: "example_2_4.txt", Want: 6},
		{Name: "example_5", File: "example_2_5.txt", Want: 6},
		{Name: "example_6", File: "example_2_6.txt", Want: 5},
		{Name: "example_7", File: "example_2_7.txt", Want: 196},
		{Name: "input", File: "input.txt", Want: 1242},
	})
}

func BenchmarkPart1(b *testing.B) { aoctest.Bench(b, Part1) }
func BenchmarkPart2(b *testing.B) { aoctest.Bench(b, Part2) }
