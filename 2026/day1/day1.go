package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func readInput(filePath string) []int {
	readFile, e := os.Open(filePath)
	if e != nil {
		fmt.Println(e)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)

	var res []int

	for fileScanner.Scan() {
		if err := fileScanner.Err(); err != nil {
			fmt.Println(err)
		}
		i, err := strconv.Atoi(fileScanner.Text())
		if err != nil {
			fmt.Println(err)
		}
		res = append(res, i)
	}

	readFile.Close()

	return res
}

func countFreqs(ids []int) map[int]int {
	freqs := make(map[int]int)
	// first count frequencies
	for _, v := range ids {
		freqs[v] += 1
	}
	return freqs
}

func part1(freqs map[int]int) int {
	// find the three highest freqs
	vals := make([]int, 0, len(freqs))
	for _, v := range freqs {
		vals = append(vals, v)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(vals)))

	res := make(map[int]struct{})
	for k, v := range freqs {
		if vals[0] == v || vals[1] == v || vals[2] == v {
			fmt.Printf(" Found most common: %v (count %v)\n", k, v)
			res[k] = struct{}{}
		}
	}

	mult := 1
	for k := range res {
		mult *= k
	}

	return mult
}

func part2(freqs map[int]int) int {
	// find the three lowest freqs
	vals := make([]int, 0, len(freqs))
	for _, v := range freqs {
		vals = append(vals, v)
	}
	sort.Ints(vals)

	res := make(map[int]struct{})
	for k, v := range freqs {
		if vals[0] == v || vals[1] == v || vals[2] == v {
			fmt.Printf(" Found least common: %v (count %v)\n", k, v)
			res[k] = struct{}{}
		}
	}

	mult := 1
	for k := range res {
		mult *= k
	}

	return mult
}


func main() {
	input := readInput("./inputs/day1.txt")
	freqs := countFreqs(input)
	fmt.Printf("Part 1:\n")
	p1 := part1(freqs)
	fmt.Printf(" Result: %v\n\n", p1)

	fmt.Printf("Part 2:\n")
	p2 := part2(freqs)
	fmt.Printf(" Result: %v\n\n", p2)
}
