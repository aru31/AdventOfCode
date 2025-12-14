package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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

// Q1 - 2025 AOC
func Q1() {
	lines, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	ans := 50
	cnt := 0
	for _, line := range lines {
		if ans == 0 {
			cnt++
		}

		dir := line[0]
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		nVal := val
		if dir == 'L' {
			nVal = (((ans - val) % 100) + 100) % 100
		} else {
			nVal = (((ans + val) % 100) + 100) % 100
		}

		ans = nVal
	}
	fmt.Println("Q1: ", cnt)
}

// Q2 - 2025 AOC
func Q2() {
	lines, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	ans := 50
	cnt := 0
	for _, line := range lines {
		dir := line[0]
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		q := val / 100
		r := val % 100
		cnt += q
		if dir == 'L' {
			if (r > 0) && (ans != 0) && (ans-r) <= 0 {
				cnt++
			}
			ans = (((ans - r) % 100) + 100) % 100
		} else {
			if (r > 0) && (ans != 0) && (ans+r >= 100) {
				cnt++
			}
			ans = (((ans + r) % 100) + 100) % 100
		}
	}

	fmt.Println("Q2: ", cnt)
}

func main() {
	Q1()
	Q2()
}
