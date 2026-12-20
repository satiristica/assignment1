package shapes

import (
	"math"
)

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	halfPerimeter := t.Perimeter() / 2
	return math.Sqrt(halfPerimeter * (halfPerimeter - t.SideA) * (halfPerimeter - t.SideB) * (halfPerimeter - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}
