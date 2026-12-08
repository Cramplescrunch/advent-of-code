package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func readInput(filePath string) (string, int, int) {
	readFile, e := os.Open(filePath)
	if e != nil {
		fmt.Println(e)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)

	var seed string
	var start, length int

	seedRe := regexp.MustCompile(`^Seed: (\w+)$`)
	startRe := regexp.MustCompile(`^Password start: (\d+)$`)
	lengthRe := regexp.MustCompile(`^Password length: (\d+)$`)

	for fileScanner.Scan() {
		if err := fileScanner.Err(); err != nil {
			fmt.Println(err)
		}
		line := strings.TrimSpace(fileScanner.Text())
		if line == "" {
			continue
		}
		if m := seedRe.FindStringSubmatch(line); m != nil {
			seed = m[1]
		} else if m := startRe.FindStringSubmatch(line); m != nil {
			start, _ = strconv.Atoi(m[1])
		} else  if m := lengthRe.FindStringSubmatch(line); m != nil {
			length, _ = strconv.Atoi(m[1])
		}
	}

	readFile.Close()

	return seed, start, length
}

func reverse(s string) string {
	rs := []rune(s)
	for i, j := 0, len(rs) - 1; i < j; i, j = i+1, j-1 {
		rs[i], rs[j] = rs[j], rs[i]
	}
	return string(rs)
}

func extend(input string, step int) string {
	start := step - 1
	end := start + step
	substr := input[start:end]
	return input + reverse(substr)
}

func part1(seed string, start, length int) string {
	input := seed
	for step := 1; len(input) < start + length; step++ {
		input = extend(input, step)
	}
	start = start - 1
	end := start + length
	return input[start:end]
}

func part2() string {
	// Initial thoughts:
	// Can't build string in memory because it's too big

	// From: https://www.reddit.com/r/adventofcode/s/nyQpskSvGZ
	//  It takes n steps to get to a string of length n * (n + 1) / 2 + len(seed), so to determine the characters in our password we need to identify the number of steps it took to get there, and work backwards to where those characters came from.
	//  And: https://www.reddit.com/r/adventofcode/s/KkNCpx667r
	//  Gotta figure out how triangular numbers work and come back to this one
	return ""
}

func main() {
	seed, start, length := readInput("./inputs/test.txt")
	fmt.Printf("Seed: %v, Start: %v, Length: %v\n", seed, start, length)
	fmt.Printf("Part 1:\n")
	p1 := part1(seed, start, length)
	fmt.Printf(" Password: %v\n", p1)

	fmt.Printf("Part 2:\n")
	p2 := part2()
	fmt.Printf(" Result: %v\n\n", p2)
}
