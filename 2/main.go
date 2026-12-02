package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
)

var waypoints = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func getTotalSteps(instructions []byte) int {
	var sum int
	pos := 0

	for _, val := range instructions {
		next := waypoints[val]
		sum += (next-pos+5)%6 + 1
		pos = next
	}
	return sum
}

func getMaxSteps(instructions []byte) int {
	var counts [6]int

	for _, val := range instructions {
		counts[waypoints[val]] += 1
	}

	maxInstruction := strings.Repeat("r", counts[0]) +
		strings.Repeat("v", counts[5]) +
		strings.Repeat("b", counts[4]) +
		strings.Repeat("g", counts[3]) +
		strings.Repeat("y", counts[2]) +
		strings.Repeat("o", counts[1])

	return getTotalSteps([]byte(maxInstruction))
}

func main() {
	data, err := os.ReadFile("./2/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	data = bytes.TrimSpace(data)

	fmt.Println(getTotalSteps(data))
	fmt.Println(getMaxSteps(data))
}
