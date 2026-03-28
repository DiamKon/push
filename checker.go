package main

import (
	"atm-system/operations"
	"atm-system/utils"
	"bufio"
	"fmt"
	"os"
)

func main() {
	// 1. Parsing των ορισμάτων
	a, ok := utils.ParseArgs(os.Args[1:])
	if !ok {
		os.Stderr.WriteString("Error\n")
		os.Exit(1)
	}
	if len(a) == 0 {
		return
	}

	var b []int
	scanner := bufio.NewScanner(os.Stdin)

	// 2. Διάβασμα εντολών (π.χ. από το pipe του push-swap)
	for scanner.Scan() {
		word := scanner.Text()
		if word == "" {
			continue
		}

		// Εκτέλεση χωρίς να τυπώνουμε την εντολή (op = "")
		switch word {
		case "sa":  operations.Swap(a, "")
		case "sb":  operations.Swap(b, "")
		case "ss":  operations.Swap(a, ""); operations.Swap(b, "")
		case "pa":  operations.Push(&b, &a, "")
		case "pb":  operations.Push(&a, &b, "")
		case "ra":  a = operations.Rotate(a, "")
		case "rb":  b = operations.Rotate(b, "")
		case "rr":  a = operations.Rotate(a, ""); b = operations.Rotate(b, "")
		case "rra": a = operations.ReverseRotate(a, "")
		case "rrb": b = operations.ReverseRotate(b, "")
		case "rrr": a = operations.ReverseRotate(a, ""); b = operations.ReverseRotate(b, "")
		default:
			os.Stderr.WriteString("Error\n")
			os.Exit(1)
		}
	}

	// 3. Τελική επαλήθευση
	if utils.IsSorted(a) && len(b) == 0 {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}
