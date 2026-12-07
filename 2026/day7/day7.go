package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"log"
	"strconv"
)

type equation struct {
	coefficients map[string]float64
	constants [2]float64
}

func readInput(filePath string) (map[string][]string, map[string][2]int) {
	readFile, e := os.Open(filePath)
	if e != nil {
		fmt.Println(e)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)

	ops :=  make(map[string][]string)
	coords := make(map[string][2]int)

	atRe := regexp.MustCompile(`(\w*) is at (\d+),(\d+)`)
	betweenRe := regexp.MustCompile(`(\w*) is between (\w*) and (\w*)`)
	fromRe := regexp.MustCompile(`(\w*) is ([+-]\w*),([+-]\w*) from (\w*)`)

	for fileScanner.Scan() {
		if err := fileScanner.Err(); err != nil {
			fmt.Println(err)
		}
		if text := fileScanner.Text(); text != "" && text != "\n" {
			if strings.Contains(text, "at") {
				m := atRe.FindStringSubmatch(text)
				if m == nil {
					log.Fatalf("Invalid input: %s", text)
				}
				ops[m[1]] = []string{"at", m[2], m[3]}
				x, _ := strconv.Atoi(m[2])
                                y, _ := strconv.Atoi(m[3])
				coords[m[1]] = [2]int{x, y}
			} else if strings.Contains(text, "between") {
				m := betweenRe.FindStringSubmatch(text)
				if m == nil {
					log.Fatalf("Invalid input: %s", text)
				}
				ops[m[1]] = []string{"between", m[2], m[3]}
			} else if strings.Contains(text, "from") {
				m := fromRe.FindStringSubmatch(text)
				if m == nil {
					log.Fatalf("Invalid input: %s", text)
				}
				ops[m[1]] = []string{"from", m[2], m[3], m[4]}
			} else {
				log.Fatalf("Input line doesn't contain at, between or from: %s", text)
			}
		}
	}

	readFile.Close()

	return ops, coords
}

// AI-generated (Claude): parser for part 2.
// Turns every input line into one equation, keeping repeated names.
func parseEquations(input string) ([]equation, error) {
	atRe := regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	betweenRe := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
	fromRe := regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)

	// The regexps only let digits through, so the conversion errors are ignored.
	pair := func(x, y string) [2]float64 {
		a, _ := strconv.ParseFloat(x, 64)
		b, _ := strconv.ParseFloat(y, 64)
		return [2]float64{a, b}
	}

	var equations []equation
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		coefficients := map[string]float64{}
		var constants [2]float64
		if m := atRe.FindStringSubmatch(line); m != nil {
			// N = (x, y)
			coefficients[m[1]] = 1
			constants = pair(m[2], m[3])
		} else if m := betweenRe.FindStringSubmatch(line); m != nil {
			// 2N - A - B = 0
			coefficients[m[1]] += 2
			coefficients[m[2]] -= 1
			coefficients[m[3]] -= 1
		} else if m := fromRe.FindStringSubmatch(line); m != nil {
			// N - R = (dx, dy)
			coefficients[m[1]] += 1
			coefficients[m[4]] -= 1
			constants = pair(m[2], m[3])
		} else {
			return nil, fmt.Errorf("invalid input line: %q", line)
		}
		equations = append(equations, equation{coefficients: coefficients, constants: constants})
	}
	return equations, nil
}

func eliminate(target, source equation, variable string) equation {
	if _, ok := source.coefficients[variable]; !ok {
		panic("source must contain variable")
	}
	k := target.coefficients[variable] / source.coefficients[variable]

	res := maps.Clone(target.coefficients)
	for name, c := range source.coefficients {
		res[name] = res[name] - k * c
		if math.Abs(res[name]) < 1e-9 {
			delete(res, name)
		}
	}

	var constants [2]float64
	for axis := range 2 {
		constants[axis] = target.constants[axis] - k * source.constants[axis]
	}

	return equation{coefficients: res, constants: constants}
}

// AI-generated (Claude): Gauss-Jordan loop for part 2.
// Returns a reduced copy of the system. An equation left with a single
// variable v gives v = constants / coefficients[v].
func gaussJordan(equations []equation) []equation {
	reduced := slices.Clone(equations)
	for i := range reduced {
		// Pivot on the largest coefficient to limit rounding errors,
		// breaking ties by name so that every run does the same thing.
		pivot, largest := "", 0.0
		for name, c := range reduced[i].coefficients {
			size := math.Abs(c)
			if size > largest || (size == largest && name < pivot) {
				pivot, largest = name, size
			}
		}
		if pivot == "" {
			continue // no variables left
		}
		for j := range reduced {
			if _, found := reduced[j].coefficients[pivot]; found && j != i {
				reduced[j] = eliminate(reduced[j], reduced[i], pivot)
			}
		}
	}
	return reduced
}

// AI-generated (Claude): reads a variable's value from a reduced system.
func valueOf(name string, reduced []equation) ([2]int, bool) {
	for _, e := range reduced {
		if c, found := e.coefficients[name]; found && len(e.coefficients) == 1 {
			x := int(math.Round(e.constants[0] / c))
			y := int(math.Round(e.constants[1] / c))
			return [2]int{x, y}, true
		}
	}
	return [2]int{}, false
}

func coordinates(key string,ops map[string][]string, coords map[string][2]int) [2]int {
	if v, ok := coords[key]; ok {
		return v
	}
	op, ok := ops[key]
	if !ok {
		fmt.Printf("No operation registered for %s\n", key)
		return [2]int{}
	}
	fn := op[0]
	var x, y int
	switch fn {
	case "between":
		a := coordinates(op[1], ops, coords)
		b := coordinates(op[2], ops, coords)
		x, y = (a[0] + b[0]) / 2, (a[1] + b[1]) / 2
	case "from":
		ref := coordinates(op[3], ops, coords)
		dx, _ := strconv.Atoi(op[1])
		dy, _ := strconv.Atoi(op[2])
		x, y = ref[0] + dx, ref[1] + dy
	}
	coords[key] = [2]int{x, y}
	return coords[key]
}

func main() {
	ops, coords := readInput("./inputs/day7.txt")
	fmt.Printf("ops: %v\ncoords: %v\n", ops, coords)

	fmt.Printf("Part 1:\n")
	p1 := coordinates("SHOVEL", ops, coords)
	fmt.Printf(" Shovel is at: %v\n", p1)

	fmt.Printf("Part 2:\n")
	// AI-generated (Claude): part 2.
	data, err := os.ReadFile("./inputs/day7.txt")
	if err != nil {
		log.Fatal(err)
	}
	equations, err := parseEquations(string(data))
	if err != nil {
		log.Fatal(err)
	}
	p2, ok := valueOf("X", gaussJordan(equations))
	if !ok {
		log.Fatal("X is not determined by the instructions")
	}
	fmt.Printf(" Giant X is at: %v\n", p2)
}
