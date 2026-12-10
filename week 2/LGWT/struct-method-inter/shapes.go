package perimeter

import "math"

// ======================================== INTERFACE
type Shape interface {
	Area() float64
}

// ======================================== STRUCT
type Rectangle struct {
	Width  float64
	Height float64
}
type Circle struct {
	Radius float64 // "width"
}
type Triangle struct {
	Base   float64
	Height float64
}

// ======================================== IMPLEMENTATION

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (c Circle) Area() float64 {
	return math.Pi * (c.Radius * c.Radius)
}
func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

// ======================================================================= //

func Perimeter(rect Rectangle) float64 {
	return 2 * (rect.Width + rect.Height)
}
