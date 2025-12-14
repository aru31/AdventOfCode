package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ParsedData struct {
	Pattern string
	Groups  [][]int
	Values  []int
}

func parseLine(line string) ParsedData {
	var result ParsedData
	startBracket := strings.Index(line, "[")
	endBracket := strings.Index(line, "]")
	if startBracket != -1 && endBracket != -1 {
		result.Pattern = line[startBracket+1 : endBracket]
	}

	startBrace := strings.LastIndex(line, "{")
	endBrace := strings.LastIndex(line, "}")
	if startBrace != -1 && endBrace != -1 {
		content := line[startBrace+1 : endBrace]
		result.Values = parseCommaSeparatedInts(content)
	}
	if endBracket != -1 && startBrace != -1 && startBrace > endBracket {
		middlePart := line[endBracket+1 : startBrace]
		result.Groups = parseGroups(middlePart)
	}

	return result
}

func parseGroups(s string) [][]int {
	var groups [][]int
	cursor := 0
	for {
		openIdx := strings.Index(s[cursor:], "(")
		if openIdx == -1 {
			break
		}
		openIdx += cursor

		closeIdx := strings.Index(s[openIdx:], ")")
		if closeIdx == -1 {
			break
		}
		closeIdx += openIdx

		content := s[openIdx+1 : closeIdx]
		groups = append(groups, parseCommaSeparatedInts(content))
		cursor = closeIdx + 1
	}
	return groups
}

func parseCommaSeparatedInts(s string) []int {
	var nums []int
	parts := strings.Split(s, ",")
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		if val, err := strconv.Atoi(trimmed); err == nil {
			nums = append(nums, val)
		}
	}
	return nums
}

func dfs1(start int, temp string, d ParsedData, vis []bool, tot int, ans *int) {
	if d.Pattern == temp {
		if tot < *ans {
			*ans = tot
		}
		return
	}

	for i := start; i < len(d.Groups); i++ {
		if vis[i] {
			continue
		}
		vis[i] = true
		prev := temp

		tempBytes := []byte(temp)
		for j := 0; j < len(d.Groups[i]); j++ {
			ind := d.Groups[i][j]
			if tempBytes[ind] == '.' {
				tempBytes[ind] = '#'
			} else if tempBytes[ind] == '#' {
				tempBytes[ind] = '.'
			} else {
				continue
			}
		}

		temp = string(tempBytes)
		dfs1(i, temp, d, vis, tot+1, ans)
		temp = prev
		vis[i] = false
	}
}

func getAns1(d ParsedData) int {
	temp := ""
	for i := 0; i < len(d.Pattern); i++ {
		temp += "."
	}

	vis := make([]bool, len(d.Groups))
	ans := 10000000
	dfs1(0, temp, d, vis, 0, &ans)

	return ans
}

// Q1 - AOC 2025
func Q1() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	ans := 0
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		data := parseLine(line)
		ans += getAns1(data)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
	fmt.Println("Q1: ", ans)
}

func main() {
	Q1()
}
