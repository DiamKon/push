package operations

import "fmt"

// Swap exchanges the first two elements.
// Η Swap ανταλλάσσει τα δύο πρώτα στοιχεία.
func Swap(stack []int, op string) {
	if len(stack) < 2 {
		return
	}
	stack[0], stack[1] = stack[1], stack[0]
	if op != "" {
		fmt.Println(op)
	}
}

// Push takes the first element from 'from' and puts it on 'to'.
// Η Push παίρνει το πρώτο στοιχείο από τη στοίβα 'from' και το βάζει στη 'to'.
func Push(from, to *[]int, op string) {
	if len(*from) == 0 {
		return
	}
	element := (*from)[0]
	*from = (*from)[1:]

	newTo := make([]int, len(*to)+1)
	newTo[0] = element
	copy(newTo[1:], *to)
	*to = newTo

	if op != "" {
		fmt.Println(op)
	}
}
