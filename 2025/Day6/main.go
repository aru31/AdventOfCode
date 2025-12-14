package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// Column represents a column in the table.
type Column struct {
	Values   []int64
	Values2  [][]int64
	Operator string
}

// Q1 - 2025 AOC
func Q1() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("Could not open file:", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text != "" {
			lines = append(lines, text)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if len(lines) == 0 {
		log.Fatal("File is empty")
	}

	firstRowFields := strings.Fields(lines[0])
	numCols := len(firstRowFields)
	cols := make([]Column, numCols)

	for lineIdx, line := range lines {
		fields := strings.Fields(line)

		for colIdx, field := range fields {
			if colIdx >= numCols {
				continue
			}

			if lineIdx == len(lines)-1 {
				cols[colIdx].Operator = field
			} else {
				val, err := strconv.Atoi(field)
				if err != nil {
					log.Printf("Skipping invalid number '%s' at line %d", field, lineIdx+1)
					continue
				}
				cols[colIdx].Values = append(cols[colIdx].Values, int64(val))
			}
		}
	}

	ans := int64(0)
	for _, col := range cols {
		if col.Operator == "+" {
			tot := int64(0)
			for _, val := range col.Values {
				if col.Operator == "+" {
					tot += int64(val)
				} else if col.Operator == "*" {
					tot *= int64(val)
				}

			}
			ans += tot
		} else if col.Operator == "*" {
			tot := int64(1)
			for _, val := range col.Values {
				if col.Operator == "+" {
					tot += int64(val)
				} else if col.Operator == "*" {
					tot *= int64(val)
				}
			}
			ans += tot
		}
	}
	fmt.Println("Q1: ", ans)
}

// Q2 - 2025 AOC
func Q2() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var grid [][]rune
	maxWidth := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := []rune(scanner.Text())
		if len(line) > maxWidth {
			maxWidth = len(line)
		}
		grid = append(grid, line)
	}

	if len(grid) < 2 {
		fmt.Println("File too short")
		return
	}

	operatorMap := make(map[int]rune)
	lastRowIdx := len(grid) - 1
	lastRow := grid[lastRowIdx]

	for x, char := range lastRow {
		if char != ' ' {
			operatorMap[x] = char
		}
	}

	ans := int64(0)
	tot := int64(0)
	currOp := ""
	for x := 0; x < maxWidth; x++ {
		op, hasOp := operatorMap[x]
		if hasOp {
			currOp = string(op)
			if currOp == "+" {
				tot = 0
			} else if currOp == "*" {
				tot = 1
			} else {
				tot = 0
			}
		}

		temp := ""
		for y := 0; y < lastRowIdx; y++ {
			if x < len(grid[y]) {
				if grid[y][x] != ' ' {
					temp += string(grid[y][x])
				}
			}
		}

		if temp != "" {
			val, err := strconv.Atoi(temp)
			if err != nil {
				fmt.Printf("Error converting '%s' to int: %v\n", temp, err)
			}
			if currOp == "+" {
				tot += int64(val)
			} else if currOp == "*" {
				tot *= int64(val)
			}
		} else {
			currOp = ""
			ans += int64(tot)
		}
	}
	ans += int64(tot)

	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()
	Q2()
}
