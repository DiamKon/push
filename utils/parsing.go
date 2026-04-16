package utils

import (
	"math"
	"strconv"
	"strings"
)

// ParseArgs converts input strings into a slice of integers.
// Η ParseArgs μετατρέπει τα ορίσματα εισόδου σε slice ακεραίων.
func ParseArgs(args []string) ([]int, bool) {
	var result []int
	check := make(map[int]bool)
	var allInput []string

	// Split every argument to handle mixed formats like "1 2" "3".
	// Διαχωρισμός κάθε ορίσματος για χειρισμό μορφών όπως "1 2" "3".
	for _, arg := range args {
		fields := strings.Fields(arg)
		allInput = append(allInput, fields...)
	}

	if len(allInput) == 0 {
		return nil, true
	}

	for _, s := range allInput {
		// strconv.Atoi will fail if there are dots or letters.
		// Η strconv.Atoi αποτυγχάνει αν υπάρχουν τελείες ή γράμματα.
		n, err := strconv.Atoi(s)
		if err != nil || n < math.MinInt32 || n > math.MaxInt32 {
			return nil, false
		}
		// Check for duplicates.
		// Έλεγχος για διπλότυπα.
		if check[n] {
			return nil, false
		}
		check[n] = true
		result = append(result, n)
	}
	return result, true
}

// IsSorted checks if the slice is already in ascending order.
// Η IsSorted ελέγχει αν το slice είναι ήδη σε αύξουσα σειρά.
func IsSorted(stack []int) bool {
	if len(stack) < 2 {
		return true
	}
	for i := 0; i < len(stack)-1; i++ {
		if stack[i] > stack[i+1] {
			return false
		}
	}
	return true
}
