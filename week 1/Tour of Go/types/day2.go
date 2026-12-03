package main

import "fmt"

var globalInt int = 100
var globalStr string = "Hello"

type Vertex struct {
	X int
	Y int
}

var v Vertex = Vertex{1, 2}

var a [10]int
var s []int = a[0:3]

var ip *int = &globalInt
var ap *[10]int = &a

var arrayLiteral1 = [3]int{1, 2, 3}

func main() {
	v.X = 2
	// fmt.Println(v)
	// fmt.Println(arrayLiteral1)

	// Array Literal
	arrayLiteral := [3]bool{true, true, false}
	sliceLiteral := []bool{true, true, false}
	sliceLiteral[0] = false

	for i := 0; i < len(arrayLiteral); i++ {
		// for loop
	}
	// for arrayLiteral[0] {
	// while loop
	// }

	structLit := []struct {
		i int
		b bool
	}{
		{1, true},
		{2, false},
	}
	fmt.Println(structLit)
}
