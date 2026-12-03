package main

import "fmt"

// fibonacci is a function that returns
// a function that returns an int.
func fibonacci() func() int {
	crnt, prev := 0, 1

	return func() int {
		ret := crnt
		crnt = ret + prev
		prev = ret
		return ret
	}
}

func main() {
	f := fibonacci()
	for i := 0; i < 12; i++ {
		fmt.Println(f())
	}
}
