package day04

import (
	"strings"
)

func parts(input string) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for length := 1; length <= len(input); length++ {
			if !yield(input[:length]) {
				return
			}
		}
	}
}

type Set[T comparable] map[T]struct{}

const colours = "roygbv"

func isValidPattern(pattern, guess string) bool {
	availabilities := make(map[int]Set[rune], len(guess))
	for i, c := range guess {
		availabilities[i] = make(Set[rune], len(colours))
		if c != '?' {
			availabilities[i][c] = struct{}{}
		} else {
			for _, c := range colours {
				availabilities[i][c] = struct{}{}
			}
		}
	}

	for i, c := range pattern {
		if c == '?' {
			continue
		}

		candidates := availabilities[i%len(guess)]

		if _, ok := candidates[c]; !ok {
			return false
		}

		for availableColour := range candidates {
			if availableColour != c {
				delete(candidates, availableColour)
			}
		}
	}

	return true
}

func findShortestBarcode(pattern string) int {
	for barcode := range parts(pattern) {
		if isValidPattern(pattern, barcode) {
			return len(barcode)
		}
	}

	panic("no valid barcode found")
}

func Part1(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	sum := 0
	for _, pattern := range lines {
		sum += findShortestBarcode(pattern)
	}

	return sum
}

func Part2(input string) int {
	pattern := strings.Join(strings.Split(strings.TrimSpace(input), "\n"), "")
	return findShortestBarcode(pattern)
}
