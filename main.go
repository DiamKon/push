package main

import (
	"os"
	"push-swap/operations"
	"push-swap/utils"
)

func main() {
	// 1. Parsing and Initial Validation.
	// 1. Parsing και Αρχικός Έλεγχος.
	if len(os.Args) < 2 {
		return
	}

	a, ok := utils.ParseArgs(os.Args[1:])
	if !ok {
		// Strictly print "Error" to Stderr as per subject.
		// Εκτύπωση "Error" αποκλειστικά στο Stderr σύμφωνα με το θέμα.
		os.Stderr.WriteString("Error\n")
		os.Exit(1)
	}

	// 2. Already Sorted or Empty Check.
	// 2. Έλεγχος αν είναι ήδη ταξινομημένη η στοίβα ή άδεια.
	if len(a) <= 1 || utils.IsSorted(a) {
		return
	}

	var b []int

	// 3. Strategy Selection (Optimization based on size).
	// 3. Επιλογή Στρατηγικής (Βελτιστοποίηση βάσει μεγέθους).
	size := len(a)
	if size == 2 {
		operations.Swap(a, "sa")
	} else if size == 3 {
		SortThree(&a)
	} else if size <= 5 {
		// Use specialized SortFive to stay under 12 instructions.
		// Χρήση της SortFive για να μείνουμε κάτω από τις 12 εντολές.
		SortFive(&a, &b)
	} else {
		// For large stacks, RadixSort ensures we stay under 700 moves for N=100.
		// Για μεγάλες στοίβες, ο RadixSort εγγυάται < 700 κινήσεις για N=100.
		RadixSort(&a, &b)
	}
}
