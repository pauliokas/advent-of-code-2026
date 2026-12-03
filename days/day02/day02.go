package day02

import (
	"strings"
)

const waypoints = "roygbv"

func Part1(program string) int {
	pos := 0

	posMap := make(map[rune]int, len(waypoints))
	for i, c := range waypoints {
		posMap[c] = i
	}

	for _, c := range strings.TrimSpace(program) {
		cur := pos % len(waypoints)
		target := posMap[c]

		diff := (target-cur-1+len(waypoints))%len(waypoints) + 1

		pos += diff
	}

	return pos
}

func Part2(program string) int {
	counts := make(map[rune]int, len(waypoints))
	for _, c := range strings.TrimSpace(program) {
		counts[c]++
	}

	steps := 0
	for i := 6; i > 0; i-- {
		waypoint := rune(waypoints[i%len(waypoints)])
		if _, ok := counts[waypoint]; !ok {
			continue
		}

		steps += 6 * counts[waypoint]

		var next int
		for next = i - 1; next >= 0; next-- {
			if _, ok := counts[rune(waypoints[next%len(waypoints)])]; ok {
				break
			}
		}

		if next > 0 {
			diff := (next-i-1+len(waypoints))%len(waypoints) + 1
			steps += diff
			counts[rune(waypoints[next%len(waypoints)])] -= 1
		}
	}

	return steps
}
