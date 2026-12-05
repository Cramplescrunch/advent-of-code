package main

import (
	"bufio"
	"fmt"
	"os"
)

func readInputDay3(filePath string) [][]rune {
	readFile, e := os.Open(filePath)
	if e != nil {
		fmt.Println(e)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)

	var res [][]rune

	for fileScanner.Scan() {
		if err := fileScanner.Err(); err != nil {
			fmt.Println(err)
		}
		res = append(res, []rune(fileScanner.Text()))
	}
	readFile.Close()

	return res
}

func countSquaresForTree(input [][]rune, i int, j int) int {
	// min de la distance entre i et la fin de la ligne et j et la fin de la col
	limit := min(len(input[0])-i, len(input)-j)
	squares := 0
	for x := i + 1; x < i+limit; x++ {
		if input[j][x] == '#' {
			dist := x - i
			if input[j+dist][i] == '#' &&
				input[j+dist][x] == '#' {
				squares += 1
			}
		}
	}
	return squares
}

func countRotatedSquaresForTree(input [][]rune, i int, j int) int {
	// min de la distance entre i et la fin de la ligne et j et la fin de la col
	length := len(input)
	squares := 0
	for x := i + 1; x < length; x++ {
		for y := j; y < length; y++ {
			if input[y][x] == '#' {
				dx, dy := x - i, y - j
				lowerLeftX, lowerLeftY, lowerRightX, lowerRightY := i-dy, j + dx, x-dy, y+dx
				if lowerLeftX >= 0 && lowerLeftY < length &&
					lowerRightX >= 0 && lowerRightY < length &&
					input[y][x] == '#' &&
					input[lowerLeftY][lowerLeftX] == '#' &&
					input[lowerRightY][lowerRightX] == '#' {
					squares += 1
				}
			}

		}
	}
	return squares
}

func day3(input [][]rune, countingFn func([][]rune, int, int) int) int {
	squares := 0
	for j, row := range input {
		for i, pos := range row {
			if pos == '#' {
				squares += countingFn(input, i, j)
			}
		}
	}
	return squares
}

func main() {
	input := readInputDay3("./inputs/day3.txt")
	fmt.Printf("Height: %v, Length: %v\n", len(input), len(input[0]))
	fmt.Printf("Part 1:\n")
	p1 := day3(input, countSquaresForTree)
	fmt.Printf(" Number of squares: %v\n\n", p1)
	fmt.Printf("Part 2:\n")
	p2 := day3(input, countRotatedSquaresForTree)
	fmt.Printf(" Number of rotated squares: %v\n\n", p2)
}
