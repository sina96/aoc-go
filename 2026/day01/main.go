// Day 1, 2026: https://adventofcode.com/2026/day/1
package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"aoc/aoc"
)

func makeNumberMap(input string) map[int]int {
	numberMap := make(map[int]int)

	for str := range strings.SplitSeq(input, "\n") {
		n, e := strconv.Atoi(str)
		if e != nil {
			//do something
		}
		numberMap[n]++
	}
	return numberMap
}

func getSortedKeys(numberMap map[int]int, desc bool) []int {
	keys := make([]int, 0, len(numberMap))
	for k := range numberMap {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		if desc {
			return numberMap[keys[i]] > numberMap[keys[j]]
		} else {
			return numberMap[keys[i]] < numberMap[keys[j]]
		}

	})
	return keys
}

func part1(input string) int {
	numberMap := makeNumberMap(input)
	keys := getSortedKeys(numberMap, true)
	return keys[0] * keys[1] * keys[2]
}

func part2(input string) int {
	numberMap := makeNumberMap(input)
	keys := getSortedKeys(numberMap, false)
	return keys[0] * keys[1] * keys[2]
}

func main() {
	input := aoc.ReadInput(2026, 1)
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
