package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Range represents a numeric range with a start and end value
type Range struct {
	Start int64
	End   int64
}

// ParseRangeString takes a string of comma-separated ranges.
func ParseRangeString(input string) ([]Range, error) {
	var ranges []Range
	parts := strings.Split(input, ",")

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
	fileName := "input.txt"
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

	ans := int64(0)
	for _, r := range parsedRanges {
		for i := r.Start; i <= r.End; i++ {
			s := strconv.FormatInt(i, 10)
			if len(s)%2 == 0 {
				mid := len(s) / 2
				left := s[:mid]
				right := s[mid:]
				if left == right {
					ans += i
				}
			}
		}
	}
	fmt.Println("Q1: ", ans)
}

func check(s string) bool {
	for l := 1; l < len(s); l++ {
		if len(s)%l != 0 {
			continue
		}

		fg := true
		for i := 0; i < l; i++ {
			m1 := make(map[rune]bool)
			for j := i; j < len(s); j += l {
				m1[rune(s[j])] = true
			}

			if len(m1) != 1 {
				fg = false
				break
			}
		}

		if fg {
			return true
		}
	}

	return false
}

// Q2 - 2025 AOC
func Q2() {
	fileName := "input.txt"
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

	ans := int64(0)
	for _, r := range parsedRanges {
		for i := r.Start; i <= r.End; i++ {
			s := strconv.FormatInt(i, 10)
			if check(s) {
				ans += i
			}
		}
	}
	fmt.Println("Q2: ", ans)
}

func main() {
	Q1()
	Q2()
}
