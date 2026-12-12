package main

import (
	"fmt"
	"strings"
)

func main() {
	part_1()
}

// const MAX_WIDTH int = 8

func part_1() {
	fmt.Println(part_1_match("ab", "a?ab"))
	// input_rows := strings.Split(day_4_input, "\n")

	shortest := part_1_recurse(0, []int{}, 8, []rune{'r', 'o', 'y', 'g', 'b', 'v'}, "r??")
	fmt.Printf("Shortest: %d", shortest)

}

func part_1_recurse(current_idx int, currentList []int, length int, alphabet []rune, barcode string) int {
	if current_idx > length || len(currentList) > length {
		return -1
	}
	// perform work for this node if list is complete
	if current_idx == length {
		potential_solution := strings.Builder{}

		for i := range currentList {
			potential_solution.WriteRune(alphabet[i])
		}
		if part_1_match(potential_solution.String(), barcode) {
			fmt.Printf("%v\n", potential_solution.String())
			return len(potential_solution.String())
		}
		return -1
	}
	var current_shortest int = -1
	// iterate through values for current depth
	for i := 0; i < len(alphabet); i++ {
		next := append(currentList, i)
		potential_shortest := part_1_recurse(current_idx+1, next, length, alphabet, barcode)
		if current_shortest == -1 || potential_shortest < current_shortest {
			current_shortest = potential_shortest
		}
	}
	return current_shortest
}

// returns true if input is a repeatable substring of barcode...
func part_1_match(input string, barcode string) bool {
	for i := 0; i < len(barcode); i++ {
		in_char := input[i%len(input)]
		if barcode[i] == '?' || in_char == barcode[i] {
			continue
		}
		return false
	}
	return true
}
