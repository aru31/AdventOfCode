package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadLines reads a file and returns it as a string.
func ReadLines(path string) (string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(file), nil
}

// Q1 - 2025 AOC
func Q1() {
	fileContent, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(fileContent, "\n\n")
	regionLine := lines[len(lines)-1]

	sizes := make(map[int]int)
	for i := 0; i < len(lines)-1; i++ {
		valS := strings.Split(lines[i], "\n")
		valID, _ := strconv.Atoi(strings.Split(valS[0], ":")[0])

		total := 0
		for _, val := range valS[1:] {
			for j := 0; j < len(val); j++ {
				if val[j] == '#' {
					total++
				}
			}
		}
		sizes[valID] = total
	}

	regionLines := strings.Split(regionLine, "\n")
	ans := 0
	for _, regionLine := range regionLines {
		rL := strings.Split(regionLine, ": ")
		dims := strings.Split(rL[0], "x")
		dim1, _ := strconv.Atoi(dims[0])
		dim2, _ := strconv.Atoi(dims[1])

		regionSize := dim1 * dim2
		totSize := 0
		gifts := strings.Split(rL[1], " ")
		for i, gift := range gifts {
			totGifts, _ := strconv.Atoi(gift)
			totSize += totGifts * sizes[i]
		}

		if float64(totSize)*1.2 < float64(regionSize) {
			ans++
		}
	}

	fmt.Println("Q1: ", ans)
}

func main() {
	Q1()
}
