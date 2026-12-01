package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"

	io "github.com/faideww/aoc-2026/lib"
)

func main() {
	input := io.ReadInputFile(os.Args[1])
	lines := io.TrimAndSplit(input)

	groups := groupAndCount(lines)

	most := 1
	for _, g := range groups[:3] {
		most *= g.Id
	}
	fmt.Printf("most commont:%d\n", most)

	least := 1
	for _, g := range groups[len(groups)-3:] {
		least *= g.Id
	}
	fmt.Printf("least commont:%d\n", least)

}

type IdCount struct {
	Id    int
	Count int
}

func groupAndCount(lines []string) []IdCount {
	counts := make(map[int]int)
	groups := []IdCount{}

	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		counts[id]++
	}

	for id, count := range counts {
		groups = append(groups, IdCount{id, count})
	}

	slices.SortFunc(groups, func(a, b IdCount) int {
		return b.Count - a.Count
	})
	return groups
}
