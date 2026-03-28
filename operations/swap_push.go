package operations

import "fmt"

// Swap ανταλλάσσει τα 2 πρώτα στοιχεία
func Swap(stack []int, op string) {
	if len(stack) < 2 {
		return
	}
	stack[0], stack[1] = stack[1], stack[0]
	if op != "" {
		fmt.Println(op)
	}
}

// Push μεταφέρει το πρώτο στοιχείο από τη μία στοίβα στην άλλη
func Push(from, to *[]int, op string) {
	if len(*from) == 0 {
		return
	}
	element := (*from)[0]
	*from = (*from)[1:]
	*to = append([]int{element}, *to...)
	if op != "" {
		fmt.Println(op)
	}
}
