package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

var filename string = "./input.txt"

func part1() {
	input, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("Failed to read file. Filename: %s. Error: %s", filename, err)
	}

	s1 := make([]int, 0, 10000)
	s2 := make([]int, 0, 10000)

	for line := range strings.Lines(string(input)) {
		fields := strings.Fields(line)
		a, err := strconv.Atoi(fields[0])
		if err != nil {
			fmt.Println("Error parsing first field. Got:", fields[0])
			continue
		}
		b, err := strconv.Atoi(fields[1])
		if err != nil {
			fmt.Println("Error parsing first field. Got:", fields[1])
			continue
		}
		s1 = append(s1, a)
		s2 = append(s2, b)
	}

	slices.Sort(s1)
	slices.Sort(s2)

	diff := 0.0
	for i := range s1 {
		diff += math.Abs(float64(s1[i] - s2[i]))
	}

	fmt.Println("Answer: %10f", diff)

}

func part2() {
	input, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("Failed to read file. Filename: %s. Error: %s", filename, err)
	}

	s := make([]int, 0, 10000)
	m := make(map[int]int)

	for line := range strings.Lines(string(input)) {
		fields := strings.Fields(line)
		a, err := strconv.Atoi(fields[0])
		if err != nil {
			fmt.Printf("Error: cannot parse atoi. A: %s", fields[0])
		}

		b, err := strconv.Atoi(fields[1])
		if err != nil {
			fmt.Printf("Error: cannot parse atoi. B: %s", fields[1])
		}

		s = append(s, a)
		value, ok := m[b]
		if ok {
			m[b] = value + 1
		} else {
			m[b] = 1
		}
	}

	similarity := 0
	for _, value := range s {
		v, ok := m[value]
		if ok {
			score := v * value
			similarity += score
		}
	}

	fmt.Println("Similarity score: ", similarity)

}

func main() {
	part1()
	part2()
}
