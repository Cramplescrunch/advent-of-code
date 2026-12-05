package main

import (
	"os"
	"bufio"
	"fmt"
	"strings"
)

func readInput(filePath string) []string {
	readFile, e := os.Open(filePath)
	if e != nil {
		fmt.Println(e)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)

	var res []string

	for fileScanner.Scan() {
		if err := fileScanner.Err(); err != nil {
			fmt.Println(err)
		}
		if text := fileScanner.Text(); text != "" && text != "\n" {
			res = append(res, fileScanner.Text())
		}
	}

	readFile.Close()

	return res
}

func minInstructions(code string) int {
	//fmt.Printf("barcode: %s", code)
	// Testing each until
	for size := 1; size <= len(code); size++ {
		allSetsHaveUniqueLetter := true
		for offset := 0; offset < size; offset++ {
			set := make(map[rune]struct{})
			for i := offset; i < len(code); i += size {
				if c := rune(code[i]); c != '?' {
					set[rune(code[i])] = struct{}{}
				}
			}
			if len(set) > 1 {
				allSetsHaveUniqueLetter = false
			}
		}
		if allSetsHaveUniqueLetter {
			//fmt.Printf(" | min number of instructions: %v\n", size)
			return size
		}
	}
	return 0
}

func part1(input []string) int {
	sum := 0
	for _, barcode := range input {
		sum += minInstructions(barcode)
	}
	return sum
}

func main() {
	input := readInput("./inputs/day4.txt")
	fmt.Printf("Part 1:\n")
	p1 := part1(input)
	fmt.Printf(" Number of required instructions: %v\n\n", p1)

	fmt.Printf("Part 2:\n")
	p2 := minInstructions(strings.Join(input, ""))
	fmt.Printf(" Result: %v\n\n", p2)
}
