package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Point represents a 2D point.
type Point struct {
	X, Y int
}

type Edge struct {
	P1, P2 Point
}

func getLargestRectangle(points []Point) (Point, Point, int) {
	maxArea := 0
	var p1, p2 Point

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			width := int(math.Abs(float64(points[i].X-points[j].X)) + 1)
			height := int(math.Abs(float64(points[i].Y-points[j].Y)) + 1)
			area := width * height

			if area > maxArea {
				maxArea = area
				p1 = points[i]
				p2 = points[j]
			}
		}
	}
	return p1, p2, maxArea
}

func getLargestValidRectangle(points []Point) (Point, Point, int) {
	maxArea := 0
	var p1, p2 Point

	var edges []Edge
	n := len(points)
	for i := 0; i < n; i++ {
		edges = append(edges, Edge{P1: points[i], P2: points[(i+1)%n]})
	}

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			width := int(math.Abs(float64(points[i].X-points[j].X)) + 1)
			height := int(math.Abs(float64(points[i].Y-points[j].Y)) + 1)
			area := width * height

			if area > maxArea {
				if isValid(points[i], points[j], edges) {
					maxArea = area
					p1 = points[i]
					p2 = points[j]
				}
			}
		}
	}
	return p1, p2, maxArea
}

func isValid(p1, p2 Point, edges []Edge) bool {
	minX, maxX := min(p1.X, p2.X), max(p1.X, p2.X)
	minY, maxY := min(p1.Y, p2.Y), max(p1.Y, p2.Y)

	for _, e := range edges {
		if e.P1.X == e.P2.X {
			ex := e.P1.X
			eyMin, eyMax := min(e.P1.Y, e.P2.Y), max(e.P1.Y, e.P2.Y)

			if ex > minX && ex < maxX {
				if max(minY, eyMin) < min(maxY, eyMax) {
					return false
				}
			}
		} else {
			ey := e.P1.Y
			exMin, exMax := min(e.P1.X, e.P2.X), max(e.P1.X, e.P2.X)

			if ey > minY && ey < maxY {
				if max(minX, exMin) < min(maxX, exMax) {
					return false
				}
			}
		}
	}

	midX := float64(minX+maxX) / 2.0
	midY := float64(minY+maxY) / 2.0
	intersections := 0

	for _, e := range edges {
		if e.P1.X == e.P2.X {
			y1, y2 := float64(e.P1.Y), float64(e.P2.Y)
			if midY > math.Min(y1, y2) && midY < math.Max(y1, y2) {
				if float64(e.P1.X) > midX {
					intersections++
				}
			}
		}
	}

	return intersections%2 != 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func readPoints(filename string) ([]Point, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var points []Point
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			continue
		}

		x, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		y, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))

		if err1 == nil && err2 == nil {
			points = append(points, Point{X: x, Y: y})
		}
	}
	return points, scanner.Err()
}

// Q1 - 2025 AOC
func Q1() {
	points, err := readPoints("input.txt")
	if err != nil {
		panic(err)
	}
	_, _, area := getLargestRectangle(points)
	fmt.Printf("Q1: %d\n", area)
}

// Q2 - 2025 AOC
func Q2() {
	points, err := readPoints("input.txt")
	if err != nil {
		panic(err)
	}
	_, _, area := getLargestValidRectangle(points)
	fmt.Printf("Q2: %d\n", area)
}

func main() {
	Q1()
	Q2()
}
