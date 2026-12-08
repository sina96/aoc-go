// Day 4, 2026: https://adventofcode.com/2026/day/4
package main

import (
	"fmt"
	"strings"

	"aoc/aoc"
)

func countMinInstruction(barcode string) int {
	max_length := len(barcode)
	for i := range max_length {
		candidate_instruction_length := i + 1
		if candidate_instruction_length == max_length {
			return max_length
		}
		if canFill(candidate_instruction_length, barcode) {
			return candidate_instruction_length
		}
	}
	return max_length
}

func canFill(candidate_instruction_length int, barcode string) bool {
	candidate_instruction_list := make([]byte, candidate_instruction_length)
	for idx := range barcode {
		filling_index := idx % candidate_instruction_length
		candidate_filler := candidate_instruction_list[filling_index]
		if barcode[idx] != '?' {
			if candidate_filler == 0 {
				candidate_instruction_list[filling_index] = barcode[idx]
			} else {
				if candidate_filler == barcode[idx] {
					continue
				} else {
					return false
				}
			}
		}
	}
	return true
}

func part1(input string) int {
	min_instructions := 0
	for barcode := range strings.SplitSeq(input, "\n") {
		min_instructions += countMinInstruction(barcode)
	}
	return min_instructions
}

func part2(input string) int {
	big_barcode := strings.ReplaceAll(input, "\n", "")
	return countMinInstruction(big_barcode)
}

func main() {
	input := aoc.ReadInput(2026, 4)
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
