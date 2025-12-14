package main

import (
	"bufio"
	"fmt"
	"os"
)

// ReadLines reads a file and returns the lines as a slice of strings.
func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	// Optional: Adjust the buffer size if you expect lines > 64KB
	// const maxCapacity = 1024 * 1024
	// buf := make([]byte, maxCapacity)
	// scanner.Buffer(buf, maxCapacity)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

var dx = []int{0, 0, 1, -1, 1, 1, -1, -1}
var dy = []int{-1, 1, 0, 0, 1, -1, 1, -1}

func isSafe(r, c, n, m int) bool {
	if r < 0 || r >= n || c < 0 || c >= m {
		return false
	}
	return true
}

// Q1 - 2025 AOC
func Q1() {
	lines, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	n := len(lines)
	m := len(lines[0])

	ans := 0
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if lines[i][j] == '.' {
				continue
			}

			cnt := 0
			for k := 0; k < 8; k++ {
				vx := i + dx[k]
				vy := j + dy[k]
				if isSafe(vx, vy, n, m) && lines[vx][vy] == '@' {
					cnt++
				}
			}
			if cnt < 4 {
				ans++
			}
		}
	}

	fmt.Println("Q1: ", ans)
}

// Q2 - 2025 AOC
func Q2() {
	vals, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}
	// convert vals to a 2D array of runes
	var lines [][]rune
	for _, line := range vals {
		lines = append(lines, []rune(line))
	}
	vals = nil

	n := len(lines)
	m := len(lines[0])

	ans := 0
	for {
		total := 0
		for i := 0; i < n; i++ {
			for j := 0; j < m; j++ {
				if lines[i][j] == '.' {
					continue
				}

				cnt := 0
				for k := 0; k < 8; k++ {
					vx := i + dx[k]
					vy := j + dy[k]
					if isSafe(vx, vy, n, m) && lines[vx][vy] == '@' {
						cnt++
					}
				}
				if cnt < 4 {
					lines[i][j] = '.'
					total++
				}
			}
		}

		ans += total
		if total == 0 {
			break
		}
	}

	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()
	Q2()
}
