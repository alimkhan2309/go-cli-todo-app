package main

import (
	"fmt"
)

type Vertex struct {
	X, Y float64
}

func (v *Vertex) Double() {
	v.X += v.X
	v.Y += v.Y
}

func main() {
	v := &Vertex{1, 2}
	v.Double()
	fmt.Printf("%T", v)
}
