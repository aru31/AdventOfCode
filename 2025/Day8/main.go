package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Point represents a 3D point with an ID.
type Point struct {
	ID int
	X  float64
	Y  float64
	Z  float64
}

// PointPair represents a pair of points and the distance between them.
// This is used to sort the points by distance.
type PointPair struct {
	P1       *Point
	P2       *Point
	Distance float64
}

// Global object to store points as requested
var gPoints []Point

func parseFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	currentID := 1

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		record := strings.Split(line, ",")
		if len(record) == 3 {
			x, _ := strconv.ParseFloat(record[0], 64)
			y, _ := strconv.ParseFloat(record[1], 64)
			z, _ := strconv.ParseFloat(record[2], 64)

			gPoints = append(gPoints, Point{
				ID: currentID,
				X:  x,
				Y:  y,
				Z:  z,
			})
			currentID++
		}
	}
	return nil
}

func getEuclideanDistance(p1, p2 Point) float64 {
	return math.Sqrt(math.Pow(p2.X-p1.X, 2) +
		math.Pow(p2.Y-p1.Y, 2) +
		math.Pow(p2.Z-p1.Z, 2))
}

func computeAndSortPairs() []PointPair {
	var pairs []PointPair
	count := len(gPoints)

	// Generate all unique pairs
	for i := 0; i < count; i++ {
		for j := i + 1; j < count; j++ {
			dist := getEuclideanDistance(gPoints[i], gPoints[j])
			pairs = append(pairs, PointPair{
				P1:       &gPoints[i],
				P2:       &gPoints[j],
				Distance: dist,
			})
		}
	}

	// Sort by distance (increasing)
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Distance < pairs[j].Distance
	})

	return pairs
}

func find(p1 *Point, parent map[*Point]*Point) *Point {
	if parent[p1] == p1 {
		return p1
	}
	parent[p1] = find(parent[p1], parent)
	return parent[p1]
}

func union1(p1, p2 *Point, parent map[*Point]*Point, sz map[*Point]int) {
	if p1 != p2 {
		if sz[p1] > sz[p2] {
			parent[p2] = p1
			sz[p1] += sz[p2]
		} else {
			parent[p1] = p2
			sz[p2] += sz[p1]
		}
	}
}

func getAns1(pairs []PointPair, limit int) int {
	if len(pairs) <= limit {
		limit = len(pairs)
	}

	Parent := make(map[*Point]*Point)
	sz := make(map[*Point]int)
	for i := 0; i < len(pairs); i++ {
		Parent[pairs[i].P1] = pairs[i].P1
		Parent[pairs[i].P2] = pairs[i].P2
		sz[pairs[i].P1] = 1
		sz[pairs[i].P2] = 1
	}

	lim := 0
	for i := 0; i < len(pairs); i++ {
		if lim == limit {
			break
		}
		p1 := find(pairs[i].P1, Parent)
		p2 := find(pairs[i].P2, Parent)
		if p1 != p2 {
			union1(p1, p2, Parent, sz)
		}
		lim++
	}

	m1Ans := make(map[*Point]int)
	for _, p := range Parent {
		m1Ans[find(p, Parent)]++
	}

	// sort map by key in descending order
	var keys []*Point
	for k := range m1Ans {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return m1Ans[keys[i]] > m1Ans[keys[j]]
	})

	ans := 1
	// multiple values of first 3 keys
	ans *= m1Ans[keys[0]]
	ans *= m1Ans[keys[1]]
	ans *= m1Ans[keys[2]]

	return ans
}

// Q1 - 2025 AOC
func Q1() {
	err := parseFile("input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	if len(gPoints) == 0 {
		fmt.Println("No points found.")
		return
	}
	sortedPairs := computeAndSortPairs()

	ans := getAns1(sortedPairs, 1000)
	fmt.Println("Q1: ", ans)
}

func union2(p1, p2 *Point, parent map[*Point]*Point, sz map[*Point]int, totPoints int) {
	if p1 != p2 {
		if sz[p1] > sz[p2] {
			parent[p2] = p1
			sz[p1] += sz[p2]
		} else {
			parent[p1] = p2
			sz[p2] += sz[p1]
		}
	}
}

func getAns2(pairs []PointPair, totPoints int) float64 {
	Parent := make(map[*Point]*Point)
	sz := make(map[*Point]int)
	for i := 0; i < len(pairs); i++ {
		Parent[pairs[i].P1] = pairs[i].P1
		Parent[pairs[i].P2] = pairs[i].P2
		sz[pairs[i].P1] = 1
		sz[pairs[i].P2] = 1
	}

	ans := float64(0)
	for i := 0; i < len(pairs); i++ {
		p1 := find(pairs[i].P1, Parent)
		p2 := find(pairs[i].P2, Parent)
		if p1 != p2 {
			union2(p1, p2, Parent, sz, totPoints)
			if sz[p1] == totPoints {
				ans = pairs[i].P1.X * pairs[i].P2.X
				return ans
			}
			if sz[p2] == totPoints {
				ans = pairs[i].P1.X * pairs[i].P2.X
				return ans
			}
		}
	}
	return ans
}

// Q2 - 2025 AOC
func Q2() {
	err := parseFile("input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	if len(gPoints) == 0 {
		fmt.Println("No points found.")
		return
	}
	sortedPairs := computeAndSortPairs()
	ans := getAns2(sortedPairs, len(gPoints))
	fmt.Printf("Q2: %.0f\n", ans)
}

func main() {
	gPoints = nil
	Q1()

	gPoints = nil
	Q2()
}
