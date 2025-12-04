package main

import "fmt"

type Rect struct {
	width, height int
}

func (r *Rect) area() int {
	return r.height * r.width
}

func (r Rect) perim() int {
	return 2*r.height + 2*r.width
}

func main() {
	r := Rect{2, 3}
	fmt.Println("area:", r.area())
	fmt.Println("preim:", r.perim())

	rp := &r
	fmt.Println("area:", rp.area())
	fmt.Println("preim:", rp.perim())
}
