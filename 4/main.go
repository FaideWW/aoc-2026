package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	io "github.com/faideww/aoc-2026/lib"
)

func main() {
	input := io.ReadInputFile(os.Args[1])
	lines := io.TrimAndSplit(input)

	instructions := countInstructions(lines)
	fmt.Printf("instructions: %d\n", instructions)

	oneLine := strings.Join(lines, "")
	instructions2 := countInstructions([]string{oneLine})
	fmt.Printf("instructions 2: %d\n", instructions2)
}

func countInstructions(lines []string) int {
	total := 0

	for _, line := range lines {
		match := true
		for seqLen := 1; seqLen < len(line)+1; seqLen++ {
			pattern := line[:seqLen]
			lineCurrent := 0
			match = true
			for lineCurrent < len(line) {
				patternCurrent := lineCurrent % len(pattern)
				lineChar := line[lineCurrent]
				patternChar := pattern[patternCurrent]
				if patternChar == '?' && lineChar != '?' {
					// resolve the patternChar to the lineChar's value
					pattern = fmt.Sprintf("%s%c%s", pattern[:patternCurrent], lineChar, pattern[patternCurrent+1:])
					patternChar = pattern[patternCurrent]
				}
				if lineChar != patternChar && lineChar != '?' {
					match = false
					break
				}
				lineCurrent++
			}
			if match {
				total += seqLen
				break
			}
		}
		if !match {
			log.Fatalf("line %s -> no match\n", line)
		}
	}

	return total
}
