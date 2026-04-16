package main

import (
	"bufio"
	"fmt"
	"os"
	"push-swap/operations"
	"push-swap/utils"
)

func main() {
	// 1. Parsing of arguments.
	// 1. Parsing των ορισμάτων.
	if len(os.Args) < 2 {
		return
	}

	a, ok := utils.ParseArgs(os.Args[1:])
	if !ok {
		os.Stderr.WriteString("Error\n")
		os.Exit(1)
	}

	var b []int
	scanner := bufio.NewScanner(os.Stdin)

	// 2. Reading instructions from stdin (e.g., from push-swap pipe).
	// 2. Διάβασμα εντολών από το standard input.
	for scanner.Scan() {
		word := scanner.Text()
		if word == "" {
			continue
		}

		// Execute without printing the command name (op = "").
		// Εκτέλεση χωρίς εκτύπωση του ονόματος της εντολής.
		switch word {
		case "sa":
			operations.Swap(a, "")
		case "sb":
			operations.Swap(b, "")
		case "ss":
			operations.Swap(a, "")
			operations.Swap(b, "")
		case "pa":
			operations.Push(&b, &a, "")
		case "pb":
			operations.Push(&a, &b, "")
		case "ra":
			a = operations.Rotate(a, "")
		case "rb":
			b = operations.Rotate(b, "")
		case "rr":
			a = operations.Rotate(a, "")
			b = operations.Rotate(b, "")
		case "rra":
			a = operations.ReverseRotate(a, "")
		case "rrb":
			b = operations.ReverseRotate(b, "")
		case "rrr":
			a = operations.ReverseRotate(a, "")
			b = operations.ReverseRotate(b, "")
		default:
			// Invalid instruction format.
			// Μη έγκυρη μορφή εντολής.
			os.Stderr.WriteString("Error\n")
			os.Exit(1)
		}
	}

	// 3. Final verification: A must be sorted AND B must be empty.
	// 3. Τελική επαλήθευση: η A πρέπει να είναι ταξινομημένη ΚΑΙ η B άδεια.
	if utils.IsSorted(a) && len(b) == 0 {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}
