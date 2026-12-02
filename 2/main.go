package main

import (
	"fmt"
	"os"

	io "github.com/faideww/aoc-2026/lib"
)

const pattern = "roygbv"

func main() {
	input := io.ReadInputFile(os.Args[1])

	distance := run(input)
	fmt.Printf("distance: %d\n", distance)

	distanceMax := runMax(input)
	fmt.Printf("max distance: %d\n", distanceMax)

}

func run(program string) int {
	dist := 0
	for i := range len(program) {
		c := program[i]
		if pattern[dist%len(pattern)] == c {
			dist += 6
		}
		for pattern[dist%len(pattern)] != c {
			dist++
		}
	}

	return dist
}

func runeToIndex(c rune) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return 0
	}
}

func runMax(program string) int {
	dist := 0

	occurrences := make(map[rune]int)
	for _, c := range program {
		occurrences[c]++
	}

	current := 'r'
	seenAll := false
	for !seenAll {
		currentIdx := runeToIndex(current)

		bestNext := '0'
		bestDist := 0
		for next := range occurrences {
			if occurrences[next] == 0 {
				continue
			}
			nextIdx := runeToIndex(next)
			dist := (nextIdx + 6 - currentIdx) % 6
			if dist == 0 {
				dist += 6
			}
			if dist > bestDist {
				bestDist = dist
				bestNext = next
			}
		}
		if bestDist == 0 {
			break
		}

		dist += bestDist + (occurrences[bestNext]-1)*6
		occurrences[bestNext] = 0
		current = bestNext
	}

	return dist
}
