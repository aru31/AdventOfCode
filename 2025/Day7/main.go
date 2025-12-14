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

func dfs(lines [][]rune, ux, uy, n, m int, vis [][]bool, ans *int) {
	if lines[ux][uy] == '.' {
		if isSafe(ux+1, uy, n, m) && !vis[ux+1][uy] {
			vis[ux+1][uy] = true
			dfs(lines, ux+1, uy, n, m, vis, ans)
		}
	} else if lines[ux][uy] == '^' {
		*ans = *ans + 1
		if isSafe(ux+1, uy-1, n, m) && !vis[ux+1][uy-1] {
			vis[ux+1][uy-1] = true
			dfs(lines, ux+1, uy-1, n, m, vis, ans)
		}
		if isSafe(ux+1, uy+1, n, m) && !vis[ux+1][uy+1] {
			vis[ux+1][uy+1] = true
			dfs(lines, ux+1, uy+1, n, m, vis, ans)
		}
	}
}

func getAns(lines [][]rune, n, m int) int {
	ans := 0
	startx := 0
	starty := 0
	fg := false
	vis := make([][]bool, n)
	for i := 0; i < n; i++ {
		vis[i] = make([]bool, m)
		for j := 0; j < m; j++ {
			vis[i][j] = false
		}
	}

	for i := 0; i < n; i++ {
		if fg {
			break
		}
		for j := 0; j < m; j++ {
			if lines[i][j] == 'S' {
				startx = i
				starty = j
				vis[i][j] = true
				fg = true
				break
			}
		}
	}

	// we can check for startx + 1, but probably no need
	dfs(lines, startx+1, starty, n, m, vis, &ans)
	return ans
}

// Q1 - 2025 AOC
func Q1() {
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

	ans := getAns(lines, n, m)
	fmt.Println("Q1: ", ans)
}

func getAns2(lines [][]rune, n, m int) int64 {
	startx := 0
	fg := false
	dp := make([][]int64, n)
	for i := 0; i < n; i++ {
		dp[i] = make([]int64, m)
		for j := 0; j < m; j++ {
			dp[i][j] = 0
		}
	}

	for i := 0; i < n; i++ {
		if fg {
			break
		}
		for j := 0; j < m; j++ {
			if lines[i][j] == 'S' {
				startx = i
				dp[i][j] = 1
				fg = true
				break
			}
		}
	}

	for i := startx + 1; i < n; i++ {
		for j := 0; j < m; j++ {
			if lines[i][j] == '.' {
				dp[i][j] += dp[i-1][j]
			}

			if lines[i][j] == '^' {
				if isSafe(i, j-1, n, m) {
					dp[i][j-1] += dp[i-1][j]
				}
				if isSafe(i, j+1, n, m) {
					dp[i][j+1] += dp[i-1][j]
				}
			}
		}
	}

	ans := int64(0)
	for i := 0; i < m; i++ {
		ans += dp[n-1][i]
	}

	return ans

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

	ans := getAns2(lines, n, m)
	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()
	Q2()
}
