// Day 2, 2026: https://adventofcode.com/2026/day/2
package main

import (
	"fmt"
	"strings"

	"aoc/aoc"
)

func countDistance(current, next rune) int {
	if next == current {
		return 6
	}

	sequence := "roygbv"
	currentIndex := strings.Index(sequence, string(current))
	nextIndex := strings.Index(sequence, string(next))

	if nextIndex > currentIndex {
		return nextIndex - currentIndex
	} else {
		return len(sequence) - currentIndex + nextIndex
	}
}

func mapOfOccurences(str string) map[rune]int {
	counts := make(map[rune]int)
	for _, ch := range str {
		counts[ch]++
	}

	return counts
}

func findNextBestChar(current rune, counts map[rune]int) rune {
	bestDistance := 0
	var candidate rune
	for k, v := range counts {
		if v != 0 {
			candidateDistance := countDistance(current, k)
			if candidateDistance > bestDistance {
				candidate = k
				bestDistance = candidateDistance
			}
		}
	}

	return candidate
}

func part1(input string) int {
	startingChar := 'r'
	distanceSum := 0
	for _, ch := range input {
		distanceSum += countDistance(startingChar, ch)
		startingChar = ch
	}
	return distanceSum
}

func part2(input string) int {
	currentChar := 'r'
	distanceSum := 0
	counts := mapOfOccurences(input)

	for range len(input) {
		var nextBestChar rune
		if counts[currentChar] > 0 {
			nextBestChar = currentChar
		} else {
			nextBestChar = findNextBestChar(currentChar, counts)
		}
		distanceSum += countDistance(currentChar, nextBestChar)
		currentChar = nextBestChar
		counts[nextBestChar]--
	}
	return distanceSum
}

func main() {
	input := aoc.ReadInput(2026, 2)
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
