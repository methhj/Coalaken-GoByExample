package main

import "fmt"

type Base struct {
	num int
}

func (b Base) describe() string {
	fmt.Printf("base with num=%v", b.num)
	return fmt.Sprintf("base with num=%v", b.num)
}

type Container struct {
	Base
	str string
}

func main() {
	co := Container{
		Base: Base{
			11,
		},
		str: "some string",
	}
	fmt.Printf("co={num: %v, str: %v}", co.num, co.str)
	fmt.Printf("also num:", co.Base.num)

	fmt.Println("describe:", co.describe())

	type Describer interface {
		describe() string
	}

	var d Describer = co
	fmt.Println("describer:", d.describe())
}
