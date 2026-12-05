package main

import (
	"fmt"
	"os"
	"strings"
)

var waypoints = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func readInputDay2(filePath string) string {
	readFile, e := os.ReadFile(filePath)
	if e != nil {
		fmt.Println(e)
	}
	return strings.Trim(string(readFile), "\n")
}

func distance(current rune, next rune) int {
	dist := waypoints[current] - waypoints[next]
	res := 0
	if dist == 0 {
		res = 6
	} else if dist < 0 {
		res = -dist
	} else {
		res = 6 - dist
	}
	return res
}

func day2Part1(input string) int {
	sum := 0
	currentChar := 'r'
	for _, char := range input {

		sum += distance(currentChar, char)
		//fmt.Printf("Char: %c, Distance: %v, Sum: %v\n", char, distance(currentChar, char), sum)
		currentChar = char
	}
	return sum
}

func day2Part2(input string) int {
	// First count occurences of letters into a map
	freqs := make(map[rune]int)
	for _, v := range input {
		freqs[v] += 1
	}
	// Then count distance in order : for Rs, Vs, Bs, Gs, Ys, Os
	// Note: this works for inputs that have all letters, but the formula needs to be adapted for inputs with missing letters such as the examples
	return (6 * freqs['r']) +
		5 + 6*(freqs['v']-1) +
		5 + 6*(freqs['b']-1) +
		5 + 6*(freqs['g']-1) +
		5 + 6*(freqs['y']-1) +
		5 + 6*(freqs['o']-1)

}

func main() {
	input := readInputDay2("./inputs/day2.txt")
	fmt.Printf("Part 1:\n")
	p1 := day2Part1(input)
	fmt.Printf(" Total distance: %v\n\n", p1)
	fmt.Printf("Part 2:\n")
	p2 := day2Part2(input)
	fmt.Printf(" Total max distance: %v\n\n", p2)
}
