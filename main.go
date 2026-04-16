package main

import (
	"os"
	"push-swap/operations"
	"push-swap/utils"
)

func main() {
	// 1. Silent exit if no arguments provided.
	// 1. Σιωπηλή έξοδος αν δεν δοθούν ορίσματα.
	if len(os.Args) < 2 {
		return
	}

	// 2. Parse and catch errors immediately (letters, duplicates, int32 limits).
	// 2. Ανάλυση και άμεση ανίχνευση σφαλμάτων (γράμματα, διπλότυπα, όρια int32).
	a, ok := utils.ParseArgs(os.Args[1:])
	if !ok {
		os.Stderr.WriteString("Error\n")
		os.Exit(1)
	}

	// 3. IF ALREADY SORTED, DO NOTHING (Crucial for Audit).
	// 3. ΑΝ ΕΙΝΑΙ ΗΔΗ ΤΑΞΙΝΟΜΗΜΕΝΟ, ΜΗΝ ΚΑΝΕΙΣ ΤΙΠΟΤΑ (Κρίσιμο για το Audit).
	if utils.IsSorted(a) {
		return
	}

	var b []int
	size := len(a)

	// 4. Algorithm Selection Strategy.
	// 4. Στρατηγική Επιλογής Αλγορίθμου.
	if size == 2 {
		operations.Swap(a, "sa")
	} else if size == 3 {
		SortThree(&a)
	} else if size <= 6 {
		// SortSmall covers 4, 5, and 6 elements under the move limits.
		// Η SortSmall καλύπτει 4, 5 και 6 στοιχεία εντός των ορίων κινήσεων.
		SortSmall(&a, &b)
	} else {
		// RadixSort for large sets (100+).
		// RadixSort για μεγάλα σύνολα (100+).
		RadixSort(&a, &b)
	}
}
