package day02

import (
	"testing"

	"github.com/pauliokas/advent-of-code-2026/internal/aoctest"
)

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, []aoctest.Case[int]{
		{Name: "example_0", Input: "obbvb", Want: 16},
		{Name: "example_1", Input: "roygbv", Want: 11},
		{Name: "example_2", Input: "vbgyor", Want: 30},
		{Name: "example_3", Input: "vvvvvv", Want: 35},
		{Name: "input", File: "input.txt", Want: 3600},
	})
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2, []aoctest.Case[int]{
		{Name: "example_0", Input: "rybryb", Want: 32},
		{Name: "example_1", Input: "vrvbvg", Want: 33},
		{Name: "example_2", Input: "groovyyoyo", Want: 55},
		{Name: "example_3", Input: "roygbvroygbvroygbv", Want: 103},
		{Name: "input", File: "input.txt", Want: 5911},
	})
}

func BenchmarkPart1(b *testing.B) { aoctest.Bench(b, Part1) }
func BenchmarkPart2(b *testing.B) { aoctest.Bench(b, Part2) }
