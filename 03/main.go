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
	rows := strings.Split(day_3_part_1_input, "\n")

	num_squares := 0

	for row_idx, row := range rows {
		if row_idx == len(rows)-1 {
			break
		}

		// Potential left edge
		for ul_idx, upper_left := range row {
			if ul_idx == len(row)-1 || upper_left != '#' {
				continue
			}

			// Potential right edges
			for ur_idx := ul_idx + 1; ur_idx < len(row); ur_idx++ {
				if row[ur_idx] != '#' {
					continue
				}

				side_length := ur_idx - ul_idx

				// Check -x dimension for space
				if row_idx+side_length >= len(rows) {
					continue
				}

				if rows[row_idx+side_length][ul_idx] == '#' && rows[row_idx+side_length][ur_idx] == '#' {
					num_squares++
				}
			}
		}
	}

	fmt.Printf("\nDay 3 Part 1 Number of Squares: %d\n", num_squares)
}

func part_2() {
	input_matrix := strings.Split(day_3_part_1_input, "\n")

	num_squares := 0

	for UL_y, row := range input_matrix {
		if UL_y == len(input_matrix)-1 {
			continue
		}

		// Potential left edge
		for UL_x, upper_left := range row {
			if UL_x == len(row)-1 || upper_left != '#' {
				continue
			}

			// Potential right edge
			for UR_y, right_scan_row := range input_matrix {
				if UR_y < UL_y {
					continue
				}
				for UR_x := UL_x + 1; UR_x < len(right_scan_row); UR_x++ {
					if input_matrix[UR_y][UR_x] != '#' {
						continue
					}

					// Coords
					// UL: (UL_x, UL_y)
					// UR: (UR_x, UR_y)
					//
					// Given UR -> UL
					// V_ur-ul = |dx|
					//           |dy|
					//
					// ...mult by 90 degree rotation matrix
					// R = |0 -1|
					//     |1  0|
					//
					// R*V_ur-ul = |0 -1||dx| = |-dy| = V_r
					//             |1  0||dy|   | dx|
					//
					// Translate this matrix to find the 'bottom' edges
					// LL = UL + V_r
					// LR = UR + V_r
					x_dist_UL_UR := UR_x - UL_x
					y_dist_UL_UR := UR_y - UL_y

					LL_x := UL_x - y_dist_UL_UR
					LL_y := UL_y + x_dist_UL_UR

					LR_x := UR_x - y_dist_UL_UR
					LR_y := UR_y + x_dist_UL_UR

					// check out of bounds...
					if LL_x < 0 || LL_x >= len(row) ||
						LL_y < 0 || LL_y >= len(input_matrix) ||
						LR_x < 0 || LR_x >= len(row) ||
						LR_y < 0 || LR_y >= len(input_matrix) {
						continue
					}

					LL_char := input_matrix[LL_y][LL_x]
					LR_char := input_matrix[LR_y][LR_x]

					if LL_char != '#' || LR_char != '#' {
						continue
					}

					num_squares++

					// fmt.Printf("\n%c %d,%d  %c %d,%d\n%c %d,%d  %c %d,%d\n",
					// 	input_matrix[UL_y][UL_x], UL_y, UL_x,
					// 	input_matrix[UR_y][UR_x], UR_y, UR_x,
					// 	LL_char, LL_y, LL_x,
					// 	LR_char, LR_y, LR_x)
				}
			}
		}
	}

	fmt.Printf("\nDay 3 Part 2 Number of Squares: %d\n", num_squares)
}
