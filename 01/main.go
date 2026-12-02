package main

import (
	"fmt"
)

func main() {
	part_1()
	part_2()
}

func part_1() {
	num_counts := make(map[int]int)
	var highest [3]int

	// Collect counts for all numbers
	for _, i := range part_1_input_list {
		num_counts[i]++
	}

	// Naively finding the highest 3 counted numbers
	for i := 0; i < 3; i++ {
		current_highest_number := 0

		for number, count := range num_counts {
			if count > num_counts[current_highest_number] {
				current_highest_number = number
			}
		}

		// clear the current highest number from the counted set
		num_counts[current_highest_number] = -1

		// track current highest numbers
		highest[i] = current_highest_number
	}

	fmt.Printf("Highest: %v\nMultiplicative Result: %d\n", highest, highest[0]*highest[1]*highest[2])
}

func part_2() {
	num_counts := make(map[int]int)
	count_nums := make(map[int][]int)
	var lowest []int
	current_lowest := 1

	// Collect counts for all numbers
	for _, i := range part_1_input_list {
		num_counts[i]++
	}

	// Collect number to counts
	for key, value := range num_counts {
		count_nums[value] = append(count_nums[value], key)
	}

	for {
		if len(lowest) >= 3 {
			break
		}
		lowest = append(lowest, count_nums[current_lowest]...)

		current_lowest++
	}

	fmt.Printf("Lowest: %v\nMultiplicative Result: %d\n", lowest, lowest[0]*lowest[1]*lowest[2])
}
