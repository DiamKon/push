package operations

import "fmt"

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

func ReverseRotate(stack []int, op string) []int {
	if len(stack) < 2 {
		return stack
	}
	last := stack[len(stack)-1]
	stack = append([]int{last}, stack[:len(stack)-1]...)
	if op != "" {
		fmt.Println(op)
	}
	return stack
}
