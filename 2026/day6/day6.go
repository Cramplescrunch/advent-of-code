package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"math"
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

func adjacencyMap(input []string) map[int][]int {
	res := make(map[int][]int)
	for _, line := range input {
		pointStr, connsStr, _ := strings.Cut(line, "-")
		point, _ := strconv.Atoi(pointStr)
		for s := range strings.SplitSeq(connsStr, ",") {
			v, _ := strconv.Atoi(s)
			res[point] = append(res[point], v)
			res[v] = append(res[v], point)
		}
	}
	return res
}

func middle(adj map[int][]int) int {
	dist := make(map[int]int)
	var queue []int
	for point, conns := range adj {
		if len(conns) < 4 {
			dist[point] = 0
			queue = append(queue, point)
		}
	}
	maxDistPoint := queue[0]
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if dist[curr] > dist[maxDistPoint] {
			maxDistPoint = curr
		}
		for _, next := range adj[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}
	return maxDistPoint
}

// Get Manhattan distances between corner and all points using BFS
func distancesFor(corner int, adj map[int][]int) map[int]int {
	dist := map[int]int{corner: 0}
	queue := []int{corner}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, next := range adj[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist

}

func mapOfCoordinates(adj map[int][]int) map[int][2]int {
	res := make(map[int][2]int)
	n := int(math.Sqrt(float64(len(adj))))

	// Compute corners A and B
	var corners []int
	for point, conns := range adj {
		if len(conns) == 2 {
			corners = append(corners, point)
		}
	}

	cornerA := corners[0]
	fmt.Printf("Corner A: %v\n", cornerA)

	distancesFromA := distancesFor(cornerA, adj)
	var cornerB int
	for _, c := range corners {
		if distancesFromA[c] == n - 1 {
			cornerB = c
			fmt.Printf("Corner B: %v\n", cornerB)
			break
		}
	}

	distancesFromB := distancesFor(cornerB, adj)

	// Compute each point's coordinates
	for point := range adj {
		dA := distancesFromA[point]
		dB := distancesFromB[point]
		x := (dA - dB + n - 1) / 2
		y := (dA + dB - n + 1) / 2
		res[point] = [2]int{x, y}
	}
	return res
}

func part1(input []string) int {
	m := adjacencyMap(input)
	return middle(m)
}

func orient(swap bool, sx, sy int, id int, coords map[int][2]int) [2]int {
	x, y := coords[id][0], coords[id][1]
	if swap {
		return [2]int{sy * y, sx * x}
	} else {
		return [2]int{sx * x, sy * y}
	}
}

func shift(target, oriented [2]int) [2]int {
	return [2]int{target[0] - oriented[0], target[1] - oriented[1]}
}

func add(a, b [2]int) [2]int {
	return [2]int{a[0] + b[0], a[1] + b[1]}
}

func part2(input[]string, target1, target2, target3 [2]int, targetId int) [2]int {
	m := adjacencyMap(input)
	coords := mapOfCoordinates(m)
	for _, swap := range []bool{false, true} {
		for sy := -1; sy <= 1; sy += 2 {
			for sx := -1; sx <= 1; sx += 2 {
				offset := shift(target1, orient(swap, sx, sy, 1, coords))
				ok2 := add(orient(swap, sx, sy, 2, coords), offset) == target2
				ok3 := add(orient(swap, sx, sy, 3, coords), offset) == target3
				if ok2 && ok3 {
					return add(orient(swap, sx, sy, targetId, coords), offset)
				}
			}
		}
	}
	panic("no orientation fits lights 1, 2 and 3")
}

func main() {
	input := readInput("./inputs/day6.txt")
	fmt.Printf("Part 1:\n")
	p1 := part1(input)
	fmt.Printf(" Light at the middle of the grid: %v\n", p1)

	fmt.Printf("Part 2:\n")
	//p2Test := part2(input, [2]int{11,20}, [2]int{10,22}, [2]int{12,20}, 7)
	p2 := part2(input, [2]int{47,30}, [2]int{29,59}, [2]int{56,35}, 2026)
	fmt.Printf(" Result: %v\n\n", p2)
}
