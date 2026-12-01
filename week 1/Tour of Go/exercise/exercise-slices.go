/*
Exercise: Slices
Implement Pic. It should return a slice of length dy, each element of which is a slice of dx 8-bit unsigned
integers. When you run the program, it will display your picture, interpreting the integers as grayscale
(well, bluescale) values.

The choice of image is up to you. Interesting functions include (x+y)/2, x*y, and x^y.

(You need to use a loop to allocate each []uint8 inside the [][]uint8.)

(Use uint8(intValue) to convert between types.)
*/

package main

import "fmt"

func Pic(dx, dy int) [][]uint8 {
	returnedSlice := make([][]uint8, dy)
	// [[],[],[],[]]
	for y, _ := range returnedSlice {
		returnedSlice[y] = make([]uint8, dx)
		for x, _ := range returnedSlice[y] {
			returnedSlice[y][x] = uint8((x + y) / 2)
		}
	}
	return returnedSlice
}

func main() {
	// pic.Show(Pic)
	fmt.Println("ok")
}
