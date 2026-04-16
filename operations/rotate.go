package operations

import "fmt"

// Rotate shifts all elements up by one. The first becomes last.
// Η Rotate μετακινεί τα στοιχεία πάνω κατά ένα. Το πρώτο γίνεται τελευταίο.
func Rotate(stack []int, op string) []int {
	if len(stack) < 2 {
		return stack
	}
	first := stack[0]
	stack = append(stack[1:], first)
	if op != "" {
		fmt.Println(op)
	}
	return stack
}

// ReverseRotate shifts all elements down by one. The last becomes first.
// Η ReverseRotate μετακινεί τα στοιχεία κάτω κατά ένα. Το τελευταίο γίνεται πρώτο.
func ReverseRotate(stack []int) []int {
	if len(stack) < 2 {
		return stack
	}
	last := stack[len(stack)-1]
	newStack := make([]int, len(stack))
	newStack[0] = last
	copy(newStack[1:], stack[:len(stack)-1])
	return newStack
}

// RRA executes ReverseRotate and prints the operation name.
// Η RRA εκτελεί την ReverseRotate και τυπώνει το όνομα της εντολής.
func RRA(stack []int, op string) []int {
	res := ReverseRotate(stack)
	if op != "" {
		fmt.Println(op)
	}
	return res
}
