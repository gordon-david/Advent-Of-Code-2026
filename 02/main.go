package main

import (
	"fmt"
	"strings"
)

func main() {
	part_1()
	part_2()
}

func part_1() {
	var positionsMap = "roygbv"
	var distances = [6][6]int{
		{6, 1, 2, 3, 4, 5}, // r
		{5, 6, 1, 2, 3, 4}, // o
		{4, 5, 6, 1, 2, 3}, // y
		{3, 4, 5, 6, 1, 2}, // g
		{2, 3, 4, 5, 6, 1}, // b
		{1, 2, 3, 4, 5, 6}, // v
	}
	// current_position := 0
	current_instruction := 'r'
	distance := 0

	// loop instructions
	for _, next_instruction := range day_2_input_1 {
		current_index := strings.IndexRune(positionsMap, current_instruction)
		next_index := strings.IndexRune(positionsMap, next_instruction)
		distance += distances[current_index][next_index]
		current_instruction = next_instruction
	}

	fmt.Printf("\nPart 1 Distance: %d\n", distance)
}

func part_2() {
	// roygbv
	// r v b g y o?

	var positionsMap = "roygbv"
	reordered_input := part_2_reorder(day_2_input_1, "rvbgyo")

	var distances = [6][6]int{
		{6, 1, 2, 3, 4, 5}, // r
		{5, 6, 1, 2, 3, 4}, // o
		{4, 5, 6, 1, 2, 3}, // y
		{3, 4, 5, 6, 1, 2}, // g
		{2, 3, 4, 5, 6, 1}, // b
		{1, 2, 3, 4, 5, 6}, // v
	}
	current_instruction := 'r'
	distance := 0

	for _, next_instruction := range reordered_input {
		current_index := strings.IndexRune(positionsMap, current_instruction)
		next_index := strings.IndexRune(positionsMap, next_instruction)
		distance += distances[current_index][next_index]
		current_instruction = next_instruction
	}

	fmt.Printf("\nPart 2 Distance: %d\n", distance)
}

func part_2_reorder(toReorder string, ordering string) string {

	// collect number of each character in input
	counts := make(map[rune]int)

	for _, char := range toReorder {
		counts[char]++
	}

	// build output string using counts and ordering
	var output strings.Builder

	for _, char := range ordering {
		for i := 0; i < counts[char]; i++ {
			output.WriteRune(char)
		}
	}

	return output.String()
}
