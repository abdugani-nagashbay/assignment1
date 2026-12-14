package shapes

import (
	"math"
	"testing"
)

func TestShapes(t *testing.T) {
	cases := []struct {
		shape           Shape
		area, perimeter float64
	}{
		{Rectangle{3, 4}, 12, 14}, {Circle{1}, math.Pi, 2 * math.Pi}, {Square{2}, 4, 8}, {Triangle{3, 4, 5}, 6, 12},
		{Rectangle{}, 0, 0}, {Circle{}, 0, 0}, {Square{}, 0, 0}, {Triangle{1, 1, 2}, 0, 4},
	}
	for _, c := range cases {
		if math.Abs(c.shape.Area()-c.area) > 1e-9 || math.Abs(c.shape.Perimeter()-c.perimeter) > 1e-9 {
			t.Errorf("incorrect %T", c.shape)
		}
	}
}
