package main

import (
	"fmt"
	"math"
)

type Geometry interface {
	area() float64
	perim() float64
}

type Rect struct {
	height, width float64
}

type Circle struct {
	radius float64
}

func (r *Rect) area() float64 {
	return r.width * r.height
}

func (r *Rect) perim() float64 {
	return 2*r.width + 2*r.height
}

func (c Circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c Circle) perim() float64 {
	return 2 * math.Pi * c.radius
}

func measure(g Geometry) {
	fmt.Println(g)
	fmt.Println(g.area())
	fmt.Println(g.perim())
}

func detectCircle(g Geometry) {
	if c, ok := g.(*Circle); ok {
		fmt.Println("Its circle with radius", c.radius)
	}
}

func main() {
	r := Rect{4, 5}
	c := Circle{8}

	measure(&r)
	measure(c)

	detectCircle(&r)
	detectCircle(c)

}
