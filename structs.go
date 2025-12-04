package main

import "fmt"

type Person struct {
	name string
	age  int
}

func newPerson(name string) *Person {
	p := Person{name: name}
	p.age = 42
	return &p
}

func main() {
	fmt.Println(Person{"bob", 20})
	fmt.Println(Person{name: "Alice", age: 20})
	fmt.Println(Person{name: "Mike"})
	fmt.Println(&Person{"Goko", 22})
	fmt.Print(newPerson("Tyson"))

	s := Person{"sean", 99}
	fmt.Println(s.name)

	sp := &s
	fmt.Println(sp.age)

	dog := struct {
		name   string
		isGood bool
	}{
		"Rex",
		true,
	}
	fmt.Println(dog)
}
