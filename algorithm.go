package main

import (
	"push-swap/operations"
	"sort"
)

// SortThree handles 3 elements with maximum efficiency (max 2-3 moves).
// Η SortThree διαχειρίζεται 3 στοιχεία με μέγιστη αποδοτικότητα (max 2-3 κινήσεις).
func SortThree(a *[]int) {
	if len(*a) < 2 { return }
	if len(*a) == 2 {
		if (*a)[0] > (*a)[1] { operations.Swap(*a, "sa") }
		return
	}
	f, s, t := (*a)[0], (*a)[1], (*a)[2]
	if f > s && s < t && f < t { operations.Swap(*a, "sa")
	} else if f > s && s > t { operations.Swap(*a, "sa"); *a = operations.RRA(*a, "rra")
	} else if f > s && s < t && f > t { *a = operations.Rotate(*a, "ra")
	} else if f < s && s > t && f < t { operations.Swap(*a, "sa"); *a = operations.Rotate(*a, "ra")
	} else if f < s && s > t && f > t { *a = operations.RRA(*a, "rra") }
}

// SortSmall handles 4 to 6 elements by pushing the smallest to B.
// Η SortSmall διαχειρίζεται 4 έως 6 στοιχεία σπρώχνοντας το μικρότερο στη Β.
func SortSmall(a, b *[]int) {
	for len(*a) > 3 {
		// Find the index of the minimum element.
		// Εύρεση του δείκτη του μικρότερου στοιχείου.
		minIdx := 0
		for i := 1; i < len(*a); i++ {
			if (*a)[i] < (*a)[minIdx] {
				minIdx = i
			}
		}

		// Optimization: Bring min to top using the shortest path (ra vs rra).
		// Βελτιστοποίηση: Μεταφορά του min στην κορυφή μέσω της συντομότερης διαδρομής.
		mid := len(*a) / 2
		if minIdx <= mid {
			for i := 0; i < minIdx; i++ {
				*a = operations.Rotate(*a, "ra")
			}
		} else {
			for i := 0; i < len(*a)-minIdx; i++ {
				*a = operations.RRA(*a, "rra")
			}
		}
		operations.Push(a, b, "pb")
	}
	SortThree(a)
	// Push everything back to A.
	// Επαναφορά όλων των στοιχείων στην Α.
	for len(*b) > 0 {
		operations.Push(b, a, "pa")
	}
}

// RadixSort handles 100+ elements using bitwise ranking.
// Ο RadixSort διαχειρίζεται 100+ στοιχεία χρησιμοποιώντας bitwise ranking.
func RadixSort(a, b *[]int) {
	size := len(*a)
	sorted := make([]int, size)
	copy(sorted, *a)
	sort.Ints(sorted)
	rank := make(map[int]int)
	for i, v := range sorted { rank[v] = i }

	maxBits := 0
	for ((size - 1) >> maxBits) != 0 { maxBits++ }

	for i := 0; i < maxBits; i++ {
		for j := 0; j < size; j++ {
			if (rank[(*a)[0]] >> i) & 1 == 1 {
				*a = operations.Rotate(*a, "ra")
			} else {
				operations.Push(a, b, "pb")
			}
		}
		for len(*b) > 0 { operations.Push(b, a, "pa") }
	}
}
