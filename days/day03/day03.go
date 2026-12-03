package day03

import (
	"strings"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Part1(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	squares := 0

	for y := range lines {
		for x, char := range lines[y] {
			if char == '.' {
				continue
			}

			for dx := 1; x+dx < len(lines[y]) && y+dx < len(lines); dx++ {
				if lines[y][x+dx] == '#' && lines[y+dx][x] == '#' && lines[y+dx][x+dx] == '#' {
					squares += 1
				}
			}
		}
	}

	return squares
}

type Coords struct {
	x, y int
}

func Part2(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	width, height := len(lines[0]), len(lines)

	isVertex := func(x, y int) bool {
		return x >= 0 && x < width && y >= 0 && y < height && lines[y][x] == '#'
	}

	squares := 0

	for y := range height {
		for x := range width {
			if lines[y][x] == '.' {
				continue
			}

			maxSize := width - x + height - y
			for size := 1; size < maxSize; size++ {
				for dy := 0; dy < size; dy += 1 {
					dx := size - dy

					if isVertex(x+dx, y+dy) && isVertex(x+dx-dy, y+dy+dx) && isVertex(x-dy, y+dx) {
						squares += 1
					}
				}
			}
		}
	}

	return squares
}
