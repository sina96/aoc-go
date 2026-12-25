// Day 5, 2026: https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"aoc/aoc"
)

type Button func(int) int

func nrOfDigits(i int) int {
	if i == 0 {
		return 1
	}
	count := 0
	for i != 0 {
		i /= 10
		count++
	}
	return count
}

func parseButtons(input string) []Button {
	buttons := make([]Button, 0)
	splitted := strings.FieldsSeq(input)
	for token := range splitted {
		var btn Button
		body := strings.TrimSuffix(strings.TrimPrefix(token, "["), "]")
		if body[:1] == "*" || body[:1] == "/" {
			// *A or /A
			operator := body[:1]
			operand := body[1:]
			v, err := strconv.Atoi(operand)
			if err != nil {
				panic(err)
			}

			btn = func(i int) int {
				if operator == "/" {
					return i / v
				}
				return i * v
			}
		} else if body[:1] == "o" {
			// oct
			btn = func(i int) int {
				// could also use strconv.FormatInt(int64(n), 8) but nah
				if i == 0 {
					return 0
				}
				octalStr := ""

				for i > 0 {
					remainder := i % 8
					octalStr = strconv.Itoa(remainder) + octalStr
					i = i / 8
				}

				octaldigits, err := strconv.Atoi(octalStr)

				if err != nil {
					panic(err)
				}

				return octaldigits
			}
		} else if body[:1] == "b" {
			btn = func(i int) int {
				digits := nrOfDigits(i)

				if digits == 1 {
					return 0
				}

				return (i - (i % 10)) / 10
			}
		} else if from, to, ok := strings.Cut(body, "->"); ok {
			btn = func(i int) int {
				digits := strings.ReplaceAll(strconv.Itoa(i), from, to)
				n, err := strconv.Atoi(digits)
				if err != nil {
					panic(err)
				}
				return n
			}
		} else {
			digits := len(body)
			v, err := strconv.Atoi(body)
			if err != nil {
				panic(err)
			}

			scale := int(math.Pow(10, float64(digits)))
			btn = func(i int) int {
				return i*scale + v
			}
		}

		buttons = append(buttons, btn)

	}

	return buttons
}

func bfs(buttons []Button, threePressLimit, fourDigitLimit bool) int {
	seen := make(map[int]struct{}, 0)
	current := make([]int, 0)
	current = append(current, 0)
	seen[0] = struct{}{}
	var count int
	if threePressLimit {
		count = 3
	}
	loop := true

	for loop {
		next := make([]int, 0)

		for i := range current {
			for b := range buttons {
				val := buttons[b](current[i])
				_, exists := seen[val]

				if !exists {
					if fourDigitLimit {
						if val > 9999 {
							continue
						}
					}
					seen[val] = struct{}{}
					next = append(next, val)
				}
			}
		}
		current = next
		if threePressLimit {
			count--
			loop = count > 0
		} else {
			loop = len(current) > 0
		}
	}
	total := 0
	for key := range seen {
		total += key
	}
	return total
}

func part1(input string) int {
	buttons := parseButtons(input)
	total := bfs(buttons, true, false)
	return total
}

func part2(input string) int {
	buttons := parseButtons(input)
	total := bfs(buttons, false, true)
	return total
}

func main() {
	input := aoc.ReadInput(2026, 5)
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
