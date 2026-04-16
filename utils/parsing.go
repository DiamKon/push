package utils

import (
	"math"
	"strconv"
	"strings"
)

// ParseArgs converts string arguments to a slice of integers.
// Η ParseArgs μετατρέπει τα ορίσματα σε slice ακεραίων.
func ParseArgs(args []string) ([]int, bool) {
	var result []int
	check := make(map[int]bool)

	// Combine all arguments to handle mixed cases like: ./push-swap "1 2" 3 "4 5"
	// Συνδυασμός όλων των ορισμάτων για περιπτώσεις όπως: ./push-swap "1 2" 3 "4 5"
	var allInput []string
	for _, arg := range args {
		allInput = append(allInput, strings.Fields(arg)...)
	}

	if len(allInput) == 0 {
		return nil, true
	}

	for _, s := range allInput {
		// Atoi returns error if it's not a number or exceeds int limits.
		// Η Atoi επιστρέφει σφάλμα αν δεν είναι αριθμός ή υπερβαίνει τα όρια.
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, false
		}

		// Extra check for integer overflow (Standard for 32-bit/64-bit safety).
		// Επιπλέον έλεγχος για υπερχείλιση ακεραίου.
		if n < math.MinInt32 || n > math.MaxInt32 {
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

// IsSorted checks if the stack is already in ascending order.
// Η IsSorted ελέγχει αν η στοίβα είναι ήδη ταξινομημένη.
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
