package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ParseGraphFromFile parses the graph from a file.
func ParseGraphFromFile(filename string) (map[string][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	graph := make(map[string][]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ":")
		if len(parts) < 2 {
			continue
		}

		node := strings.TrimSpace(parts[0])
		neighbors := strings.Fields(parts[1])
		graph[node] = neighbors
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return graph, nil
}

func dfs1(u string, adj map[string][]string, vis map[string]bool, dp map[string]int) {
	if u == "out" {
		dp["out"] = 1
		return
	}

	for _, n := range adj[u] {
		if _, ok := vis[n]; !ok {
			vis[n] = true
			dfs1(n, adj, vis, dp)
		}
		dp[u] = dp[u] + dp[n]
	}
}

func getAns1(graph map[string][]string) int {
	vis := make(map[string]bool)
	dp := make(map[string]int)
	dfs1("you", graph, vis, dp)
	return dp["you"]
}

// Q1 - AOC 2025
func Q1() {
	graph, err := ParseGraphFromFile("input.txt")
	if err != nil {
		fmt.Println("Error parsing graph:", err)
		return
	}
	ans := getAns1(graph)
	fmt.Println("Q1: ", ans)
}

func check(path []string) bool {
	fg1 := false
	fg2 := false
	for _, n := range path {
		if n == "fft" {
			fg1 = true
		}
		if n == "dac" {
			fg2 = true
		}
	}

	if fg1 && fg2 {
		return true
	}
	return false
}

// State is a struct to represent the state of the DFS.
type State struct {
	Node   string
	HasFFT bool
	HasDAC bool
}

func dfs2(u string, adj map[string][]string, hasFFT bool, hasDAC bool, dp map[State]int) {
	if u == "fft" {
		hasFFT = true
	}
	if u == "dac" {
		hasDAC = true
	}

	if u == "out" {
		if hasFFT && hasDAC {
			dp[State{u, hasFFT, hasDAC}] = 1
			return
		}

		dp[State{u, hasFFT, hasDAC}] = 0
		return
	}

	state := State{u, hasFFT, hasDAC}
	if _, ok := dp[state]; ok {
		return
	}
	dp[state] = 0

	for _, n := range adj[u] {
		dfs2(n, adj, hasFFT, hasDAC, dp)
		nextFFT := hasFFT || (n == "fft")
		nextDAC := hasDAC || (n == "dac")
		dp[state] += dp[State{n, nextFFT, nextDAC}]
	}
}

func getAns2(graph map[string][]string) int {
	dp := make(map[State]int)
	dfs2("svr", graph, false, false, dp)
	return dp[State{"svr", false, false}]
}

// Q2 - AOC 2025
func Q2() {
	graph, err := ParseGraphFromFile("input.txt")
	if err != nil {
		fmt.Println("Error parsing graph:", err)
		return
	}
	ans := getAns2(graph)
	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()
	Q2()
}
