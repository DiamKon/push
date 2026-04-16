package operations

import "fmt"

// Rotate shifts up all elements of the stack by 1.
// Η Rotate μετακινεί όλα τα στοιχεία της στοίβας προς τα πάνω κατά 1 θέση.
func Rotate(stack []int, op string) []int {
	if len(stack) < 2 {
		return stack
	}
	// Move the first element to the end.
	// Μεταφορά του πρώτου στοιχείου στο τέλος.
	first := stack[0]
	stack = append(stack[1:], first)

	// Only print if an operation name is provided.
	// Εκτύπωση μόνο αν παρέχεται όνομα εντολής.
	if op != "" {
		fmt.Println(op)
	}
	return stack
}

// ReverseRotate shifts down all elements of the stack by 1.
// Η ReverseRotate μετακινεί όλα τα στοιχεία της στοίβας προς τα κάτω κατά 1 θέση.
func ReverseRotate(stack []int, op string) []int {
	if len(stack) < 2 {
		return stack
	}
	// Move the last element to the front.
	// Μεταφορά του τελευταίου στοιχείου στην αρχή.
	last := stack[len(stack)-1]
	newStack := make([]int, len(stack))
	newStack[0] = last
	copy(newStack[1:], stack[:len(stack)-1])

	if op != "" {
		fmt.Println(op)
	}
	return newStack
}
