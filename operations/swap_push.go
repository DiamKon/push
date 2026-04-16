package operations

import "fmt"

// Swap exchanges the first 2 elements at the top of the stack.
// Η Swap ανταλλάσσει τα πρώτα 2 στοιχεία στην κορυφή της στοίβας.
func Swap(stack []int, op string) {
	if len(stack) < 2 {
		return
	}
	// Direct swap in the underlying array.
	// Άμεση ανταλλαγή στον υποκείμενο πίνακα.
	stack[0], stack[1] = stack[1], stack[0]

	if op != "" {
		fmt.Println(op)
	}
}

// Push takes the first element from 'from' and puts it on top of 'to'.
// Η Push παίρνει το πρώτο στοιχείο από τη στοίβα 'from' και το βάζει στην κορυφή της 'to'.
func Push(from *[]int, to *[]int, op string) {
	if len(*from) == 0 {
		return
	}

	// Get the element to push.
	// Παίρνουμε το στοιχείο για μεταφορά.
	element := (*from)[0]

	// Remove from 'from' stack.
	// Αφαίρεση από τη στοίβα 'from'.
	*from = (*from)[1:]

	// Prepend to 'to' stack using make/copy for better performance.
	// Προσθήκη στην αρχή της στοίβας 'to' με χρήση make/copy για καλύτερη απόδοση.
	newTo := make([]int, len(*to)+1)
	newTo[0] = element
	copy(newTo[1:], *to)
	*to = newTo

	if op != "" {
		fmt.Println(op)
	}
}
