package perimeter

import (
	"math"
	"testing"
)

// func TestPerimeter(t *testing.T) {

// 	rectangle := Rectangle{10.0, 10.0}
// 	// got := Perimeter(10.0, 10.0)
// 	got := Perimeter(rectangle)
// 	want := 40.0
// 	evaluate(t, got, want, 0.001)
// }

func TestArea(t *testing.T) {
	evaluate := func(t *testing.T, shape Shape, got, want float64, tolerance float64) {
		t.Helper()
		if math.Abs(got-want) >= tolerance {
			t.Errorf("%#v got: %g, want: %g", shape, got, want)
		}
	}
	areaTests := []struct {
		name      string
		shape     Shape
		hasArea   float64
		tolerance float64
	}{
		{name: "Rectangle1", shape: Rectangle{Width: 12, Height: 6}, hasArea: 72.0, tolerance: 1e-9},
		{name: "Circle1", shape: Circle{Radius: 10}, hasArea: 314.1592653589793, tolerance: 1e-9},
		{name: "Triangle1", shape: Triangle{Base: 12, Height: 6}, hasArea: 36.0, tolerance: 1e-9},
	}
	for _, tt := range areaTests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shape.Area()
			evaluate(t, tt.shape, got, tt.hasArea, tt.tolerance)
		})
		// if got != tt.want {
		// t.Errorf("got %g want %g", got, tt.want)
		// }
	}
}

// checkArea := func(tb testing.TB, shape Shape, want float64) {
// 	tb.Helper()
// 	got := shape.Area()
// 	evaluate(t, got, want, 0.01)
// }
// t.Run("rectangles", func(t *testing.T) {
// 	rectangle := Rectangle{12.0, 6.0}
// 	checkArea(t, rectangle, 72.0)
// })

// t.Run("circle", func(t *testing.T) {
// 	circle := Circle{4.0}
// 	checkArea(t, circle, 50.27)
// })
// }

// func evaluate(t *testing.T, got, want float64, tolerance float64) {
// 	if math.Abs(got-want) >= tolerance {
// 		t.Errorf("got %g want %g", got, want)
// 	}
// }
