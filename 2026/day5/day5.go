package main

import (
	"os"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
)


func readInput(filePath string) []string {
	readFile, e := os.ReadFile(filePath)
	if e != nil {
		fmt.Println(e)
	}
	return strings.Split(strings.Trim(string(readFile), "\n"), " ")
}

func pressDigit(input int, button string) int {
	return input*10 + int(button[1] - '0')
}

func multiply(input int, button string) int {
	btnValue := int(button[2] - '0')
	return input * btnValue
}

func divide(input int, button string) int {
	btnValue := int(button[2] - '0')
	return int(math.Floor(float64(input) / float64(btnValue)))
}

func replace(input int, button string) int {
	inputStr := strconv.Itoa(input)
	old, new := button[1], button[4]
	replaced := strings.ReplaceAll(inputStr, string(old), string(new))
	res, err := strconv.Atoi(replaced)
	if err != nil {
		log.Fatalf("Error converting %s to int", replaced)
	}
	return res
}

func octal(input int) int {
	res, err := strconv.Atoi(strconv.FormatInt(int64(input), 8))
	if err != nil {
		log.Fatalf("Error converting %v to octal", input)
	}
	return res
}

func bksp(input int) int {
	inputStr := strconv.Itoa(input)
	length := len(inputStr)
	if length == 1 {
		return 0
	}
	res, err := strconv.Atoi(inputStr[0:length-1])
	if err != nil {
		log.Fatalf("Error converting %v to octal", input)
	}
	return res
}

func compute(input int, button string) int {
	if strings.ContainsRune(button, '*') {
		return multiply(input, button)
	}
	if strings.ContainsRune(button, '/') {
		return divide(input, button)
	}
	if strings.Contains(button, "->"){
		return replace(input, button)
	}
	if strings.Contains(button, "oct") {
		return octal(input)
	}
	if strings.Contains(button, "bksp") {
		return bksp(input)
	}
	return pressDigit(input, button)
}

func computeSequence(sequence []string) int {
	res := 0
	for _, button := range sequence {
		//fmt.Printf("button: %s\n", button)
		res = compute(res, button)
	}
	return res
}

func sequences(input []string, maxLen int) [][]string {
	var res [][]string
	prev := [][]string{{}}
	for k := 1; k <= maxLen; k++ {
		var next[][]string
		for _, p := range prev {
			for _, btn := range input {
				s := append(append([]string(nil), p...), btn)
				next = append(next, s)
			}
		}
		res = append(res, next...)
		prev = next
	}
	return res
}

func part1(input []string) int {
	seen := make(map[int]struct{})
	sum := 0
	for _, seq := range sequences(input, 3) {
		res := computeSequence(seq)
		if _, ok := seen[res]; !ok {
			seen[res] = struct{}{}
			sum += res
		}
	}
	return sum
}

func sumSeen(seen map[int]struct{}) int {
	sum := 0
	for k := range seen {
		sum += k
	}
	return sum
}

// Using BFS, inspired from https://www.reddit.com/r/adventofcode/s/tcRkMyEd7j
func part2(input[] string) int {
	current := map[int]struct{}{
		0: {},
	}
	seen := map[int]struct{}{
		0: {},
	}
	n := 0

	for len(current) > 0 {
		next := make(map[int]struct{})
		for el := range current {
			for _, btn := range input {
				res := compute(el, btn)
				if _, ok := seen[res]; res <= 9999 && !ok {
					seen[res] = struct{}{}
					next[res] = struct{}{}
				}
			}
		}
		current = next

		n += 1
		if n == 3 {
			fmt.Printf(" Part 1 answer: %v\n", sumSeen(seen))
		}
	}

	//return sum of seens
	return sumSeen(seen)
}

func main() {
	input := readInput("./inputs/day5.txt")
	fmt.Printf("Input: %s\n", input)

	fmt.Printf("Part 1:\n")
	p1 := part1(input)
	fmt.Printf(" Sum of reachable numbers with at most three buttons presses: %v\n\n", p1)

	fmt.Printf("Part 2:\n")
	p2 := part2(input)
	fmt.Printf(" Sum of reachable numbers with any buttons presses: %v\n\n", p2)
}
