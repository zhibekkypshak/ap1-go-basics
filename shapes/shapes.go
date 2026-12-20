package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * math.Pow(c.Radius, 2)
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return s.Side * 4
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	s := (t.SideA + t.SideB + t.SideC) / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}
func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

type Hexagon struct {
	Side float64
}

func (h Hexagon) Area() float64 {
	return 3 * math.Sqrt(3) / 2 * h.Side * h.Side
}

func (h Hexagon) Perimeter() float64 {
	return 6 * h.Side
}

func RunDemo() {
	list := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
		Hexagon{Side: 2},
	}

	for _, s := range list {
		fmt.Printf("%T area: %.2f perimeter: %.2f\n", s, s.Area(), s.Perimeter())
	}
}
