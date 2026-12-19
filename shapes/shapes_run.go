package shapes

import "fmt"

func RunShapes() {
	figures := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, figure := range figures {
		fmt.Printf("%T  area: %.2f  perimeter: %.2f\n",
			figure, figure.Area(), figure.Perimeter())
	}
}
