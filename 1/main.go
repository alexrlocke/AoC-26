package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const maxID = 1000

func countIDs(lines []string) []int {
	idCounts := make([]int, maxID)
	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		idCounts[num]++
	}
	return idCounts
}

func byFrequency(counts []int) []int {
	ids := make([]int, 0, len(counts))
	for id, count := range counts {
		if count > 0 {
			ids = append(ids, id)
		}
	}

	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})

	return ids
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Fields(string(data))

	counts := countIDs(lines)
	sorted := byFrequency(counts)

	n := len(sorted)
	fmt.Printf("Min product: %d\n",
		sorted[0]*sorted[1]*sorted[2])
	fmt.Printf("Max product: %d\n",
		sorted[n-1]*sorted[n-2]*sorted[n-3])
}
