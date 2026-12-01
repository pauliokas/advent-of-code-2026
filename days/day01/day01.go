package day01

import (
	"slices"
	"strconv"
	"strings"
)

func parse(input string) []int {
	strs := strings.Split(strings.TrimSpace(input), "\n")
	parsed := make([]int, 0, len(strs))
	for _, s := range strs {
		num, _ := strconv.Atoi(s)
		parsed = append(parsed, num)
	}
	return parsed
}

func orderByCount(numbers []int) []int {
	counts := make(map[int]int)
	for _, num := range numbers {
		counts[num]++
	}

	keys := make([]int, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return counts[b] - counts[a]
	})

	return keys
}

func Part1(input string) int {
	parsed := parse(input)
	ordered := orderByCount(parsed)

	product := 1
	for _, num := range ordered[:3] {
		product *= num
	}

	return product
}

func Part2(input string) int {
	parsed := parse(input)
	ordered := orderByCount(parsed)

	product := 1
	for _, num := range ordered[len(ordered)-3:] {
		product *= num
	}

	return product
}
