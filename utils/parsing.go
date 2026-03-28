package utils

import (
	"strconv"
	"strings"
)

func ParseArgs(args []string) ([]int, bool) {
	var result []int
	check := make(map[int]bool)

	// Χειρισμός αν έρθουν όλα σε ένα string "1 2 3"
	var finalArgs []string
	if len(args) == 1 {
		finalArgs = strings.Fields(args[0])
	} else {
		finalArgs = args
	}

	for _, s := range finalArgs {
		n, err := strconv.Atoi(s)
		if err != nil || check[n] {
			return nil, false
		}
		check[n] = true
		result = append(result, n)
	}
	return result, true
}

func IsSorted(stack []int) bool {
	for i := 0; i < len(stack)-1; i++ {
		if stack[i] > stack[i+1] {
			return false
		}
	}
	return true
}
