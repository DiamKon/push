package main

import (
	"push-swap/operations"
	"sort"
)

// SortThree sorts a stack of 3 elements with max 2-3 moves.
// Η SortThree ταξινομεί 3 στοιχεία με το πολύ 2-3 κινήσεις.
func SortThree(a *[]int) {
	if len(*a) < 2 {
		return
	}
	if len(*a) == 2 {
		if (*a)[0] > (*a)[1] {
			operations.Swap(*a, "sa")
		}
		return
	}

	f, s, t := (*a)[0], (*a)[1], (*a)[2]

	if f > s && s < t && f < t {
		operations.Swap(*a, "sa")
	} else if f > s && s > t {
		operations.Swap(*a, "sa")
		*a = operations.ReverseRotate(*a, "rra")
	} else if f > s && s < t && f > t {
		*a = operations.Rotate(*a, "ra")
	} else if f < s && s > t && f < t {
		operations.Swap(*a, "sa")
		*a = operations.Rotate(*a, "ra")
	} else if f < s && s > t && f > t {
		*a = operations.ReverseRotate(*a, "rra")
	}
}

// SortFive handles 5 elements specifically to stay under the 12-instruction limit.
// Η SortFive διαχειρίζεται 5 στοιχεία για να μείνει κάτω από το όριο των 12 εντολών.
func SortFive(a, b *[]int) {
	for len(*a) > 3 {
		// Find the minimum and push it to stack B.
		// Βρίσκουμε το ελάχιστο και το στέλνουμε στη στοίβα B.
		minIdx := 0
		for i, v := range *a {
			if v < (*a)[minIdx] {
				minIdx = i
			}
		}
		// Optimize rotation to bring min to top.
		// Βελτιστοποίηση περιστροφής για φέρουμε το min στην κορυφή.
		for minIdx != 0 {
			if minIdx <= len(*a)/2 {
				*a = operations.Rotate(*a, "ra")
			} else {
				*a = operations.ReverseRotate(*a, "rra")
			}
			minIdx = 0 // Update: after rotate, we just need to check where it moved
			for i, v := range *a {
				if v < (*a)[0] { // simpler: just re-find min index or break when (*a)[0] is min
					_ = i
				}
			}
			// Simplified re-check
			foundMin := true
			for _, v := range *a {
				if v < (*a)[0] { foundMin = false; break }
			}
			if foundMin { break }
		}
		operations.Push(a, b, "pb")
	}
	SortThree(a)
	for len(*b) > 0 {
		operations.Push(b, a, "pa")
	}
}

// RadixSort uses the rank of numbers to sort efficiently using binary bits.
// Η RadixSort χρησιμοποιεί το rank των αριθμών για ταξινόμηση μέσω bits.
func RadixSort(a, b *[]int) {
	size := len(*a)
	sorted := make([]int, size)
	copy(sorted, *a)
	sort.Ints(sorted)

	rankMap := make(map[int]int)
	for i, v := range sorted {
		rankMap[v] = i
	}

	maxBits := 0
	for ((size - 1) >> maxBits) != 0 {
		maxBits++
	}

	for i := 0; i < maxBits; i++ {
		for j := 0; j < size; j++ {
			if (rankMap[(*a)[0]]>>i)&1 == 1 {
				*a = operations.Rotate(*a, "ra")
			} else {
				operations.Push(a, b, "pb")
			}
		}
		for len(*b) > 0 {
			operations.Push(b, a, "pa")
		}
	}
}
