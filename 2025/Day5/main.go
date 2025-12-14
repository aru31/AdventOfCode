package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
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

// Range represents a numeric range with a start and end value
type Range struct {
	Start int64
	End   int64
}

// ParseRangeString takes a string of comma-separated ranges
func ParseRangeString(input string) ([]Range, error) {
	var ranges []Range
	parts := strings.Split(input, "\n")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		bounds := strings.Split(part, "-")
		if len(bounds) != 2 {
			return nil, fmt.Errorf("invalid format for range segment: %s", part)
		}

		start, err := strconv.ParseInt(bounds[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid start number in segment %s: %v", part, err)
		}
		end, err := strconv.ParseInt(bounds[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid end number in segment %s: %v", part, err)
		}

		ranges = append(ranges, Range{Start: start, End: end})
	}

	return ranges, nil
}

// Q1 - 2025 AOC
func Q1() {
	fileName := "range.txt"
	content, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", fileName, err)
		return
	}
	inputData := strings.TrimSpace(string(content))
	parsedRanges, err := ParseRangeString(inputData)
	if err != nil {
		fmt.Printf("Error parsing string: %v\n", err)
		return
	}

	lines, err := ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	var nums []int64
	for _, line := range lines {
		num, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			panic(err)
		}
		nums = append(nums, num)
	}

	ans := 0
	for _, num := range nums {
		for _, r := range parsedRanges {
			if num >= r.Start && num <= r.End {
				ans++
				break
			}
		}
	}
	fmt.Println("Q1: ", ans)
}

// Q2 - 2025 AOC
func Q2() {
	fileName := "range.txt"
	content, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", fileName, err)
		return
	}
	inputData := strings.TrimSpace(string(content))
	parsedRanges, err := ParseRangeString(inputData)
	if err != nil {
		fmt.Printf("Error parsing string: %v\n", err)
		return
	}

	sort.Slice(parsedRanges, func(i, j int) bool {
		return parsedRanges[i].Start < parsedRanges[j].Start
	})

	overlappingRanges := make([]Range, 0)
	arr := parsedRanges[0].Start
	dep := parsedRanges[0].End
	for i := 1; i < len(parsedRanges); i++ {
		if parsedRanges[i].Start > dep {
			overlappingRanges = append(overlappingRanges, Range{Start: arr, End: dep})
			arr = parsedRanges[i].Start
		}
		if dep < parsedRanges[i].End {
			dep = parsedRanges[i].End
		}
	}
	overlappingRanges = append(overlappingRanges, Range{Start: arr, End: dep})

	ans := int64(0)
	for _, r := range overlappingRanges {
		ans += int64(r.End - r.Start + 1)
	}

	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()
	Q2()
}
