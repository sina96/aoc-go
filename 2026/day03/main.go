// Day 3, 2026: https://adventofcode.com/2026/day/3
package main

import (
	"fmt"
	"math"
	"strings"

	"aoc/aoc"
)

type coord struct {
	x int
	y int
}

func paintTheGrid(input string) map[coord]bool {
	gridMap := make(map[coord]bool)

	row := 0
	for str := range strings.SplitSeq(input, "\n") {
		for col, ch := range str {
			if ch == '#' {
				gridMap[coord{x: col, y: row}] = true
			}
		}
		row++
	}
	return gridMap
}

func countAllPossibleStraightTreeSquares(trees map[coord]bool, last_row, last_col int) int {
	squaresFound := 0
	for k, _ := range trees {
		if k.x == last_col {
			continue
		}
		max_square_length := int(math.Min(float64(last_col-k.x), float64(last_row-k.y)))

		for i := range max_square_length {
			addition := i + 1
			if (trees[coord{x: k.x, y: k.y + addition}] && trees[coord{x: k.x + addition, y: k.y + addition}] && trees[coord{x: k.x + addition, y: k.y}]) {
				squaresFound++
			}
		}
	}
	return squaresFound
}

func countAllPossibleRotatedTreeSquares(trees map[coord]bool) int {
	squaresFound := 0
	for k1, _ := range trees {
		for k2, _ := range trees {
			if k1 == k2 {
				continue
			}
			step := coord{x: k2.x - k1.x, y: k2.y - k1.y}
			turn := coord{x: -step.y, y: step.x}

			k3 := coord{x: k2.x + turn.x, y: k2.y + turn.y}
			k4 := coord{x: k1.x + turn.x, y: k1.y + turn.y}

			if trees[k3] && trees[k4] {
				squaresFound++
				/* a check for being topmost or leftmost. deprecated since we can divide to 4
				 * if k1.y < min(k2.y, k3.y, k4.y) {
					squaresFound++
				} else if k1.y == min(k2.y, k3.y, k4.y) {
					others := [3]coord{k2,k3, k4}
					for idx := range others {
						if others[idx].y == k1.y && k1.x < others[idx].x {
							squaresFound++
							break
						}
					}
					}*/
			}
		}
	}
	return squaresFound / 4 //because we count each square four times with this clockwise rotation
}

func part1(input string) int {
	lines := strings.Split(input, "\n")
	last_row := len(lines) - 1
	last_col := len(lines[0]) - 1
	trees := paintTheGrid(input)

	straightSquareCount := countAllPossibleStraightTreeSquares(trees, last_row, last_col)
	return straightSquareCount
}

func part2(input string) int {
	trees := paintTheGrid(input)
	rotatedSquareCount := countAllPossibleRotatedTreeSquares(trees)
	return rotatedSquareCount
}

func main() {
	input := aoc.ReadInput(2026, 3)
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
