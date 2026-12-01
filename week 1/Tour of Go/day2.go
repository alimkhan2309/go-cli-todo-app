package main

import "fmt"

var globalInt int = 100
var globalStr string = "Hello"

var a [10]int
var s []int = a[0:3]

var ip *int = &globalInt
var ap *[10]int = &a

func main() {
	fmt.Println(s)
}
