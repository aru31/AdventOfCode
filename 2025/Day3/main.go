package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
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

// to check if temp is already less than ans, check by comparing character by character from left
func check(temp *string, ans *int64, n int) bool {
	if *ans == 0 {
		return true
	}

	ansString := strconv.FormatInt(*ans, 10)
	for i := 0; i < len(*temp); i++ {
		if (*temp)[i] > ansString[i] {
			return true
		}
		if (*temp)[i] < ansString[i] {
			return false
		}
	}
	return true
}

func dfs(start int, s *string, n int, visited []bool, temp *string, ans *int64) {
	if len(*temp) == n {
		val, _ := strconv.ParseInt(*temp, 10, 64)
		if val > *ans {
			*ans = val
		}
		return
	}

	if !check(temp, ans, n) {
		return
	}

	for i := start; i < len(*s); i++ {
		if visited[i] {
			continue
		}
		visited[i] = true
		*temp += string((*s)[i])
		dfs(i+1, s, n, visited, temp, ans)
		*temp = (*temp)[:len(*temp)-1]
		visited[i] = false
	}
}

func get(s string, n int) int64 {
	ans := int64(0)
	visited := make([]bool, len(s))
	for i := 0; i < len(s); i++ {
		visited[i] = false
	}

	temp := ""
	dfs(0, &s, n, visited, &temp, &ans)

	return ans
}

// Q1 - 2025 AOC
func Q1() {
	lines, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	numCPU := runtime.NumCPU()
	fmt.Printf("Total Logical CPUs available: %d\n", numCPU)
	prev := runtime.GOMAXPROCS(numCPU)
	fmt.Printf("GOMAXPROCS set to: %d (previously %d)\n", numCPU, prev)

	ans := int64(0)
	mu := sync.Mutex{}
	ch := make(chan struct{}, 32)
	var wg sync.WaitGroup
	wg.Add(len(lines))

	for _, line := range lines {
		ch <- struct{}{}
		go func(line string) {
			defer func() { <-ch }()
			defer wg.Done()
			mu.Lock()
			ans += get(line, 2)
			mu.Unlock()
		}(line)
	}
	wg.Wait()

	fmt.Println("Q1: ", ans)
}

// Q2 - 2025 AOC
func Q2() {
	lines, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	numCPU := runtime.NumCPU()
	fmt.Printf("Total Logical CPUs available: %d\n", numCPU)
	prev := runtime.GOMAXPROCS(numCPU)
	fmt.Printf("GOMAXPROCS set to: %d (previously %d)\n", numCPU, prev)

	ans := int64(0)
	mu := sync.Mutex{}
	ch := make(chan struct{}, 32)
	var wg sync.WaitGroup
	wg.Add(len(lines))

	for _, line := range lines {
		ch <- struct{}{}
		go func(line string) {
			defer func() { <-ch }()
			defer wg.Done()
			mu.Lock()
			ans += get(line, 12)
			mu.Unlock()
		}(line)
	}
	wg.Wait()

	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()

	Q2()
}
