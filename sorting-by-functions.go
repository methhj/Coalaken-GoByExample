package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	fruits := []string{"apple", "banana", "kiwi"}
	lenCmp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}
	slices.SortFunc(fruits, lenCmp)
	fmt.Println(fruits)

	type Person struct {
		name string
		age  int
	}
	people := []*Person{
		&Person{"JK", 22},
		&Person{"Mike", 32},
		&Person{"Jim", 21},
	}

	slices.SortFunc(people, func(a, b *Person) int {
		return cmp.Compare(a.age, b.age)
	})
	ages := []int{}
	for _, p := range people {
		ages = append(ages, p.age)
	}
	fmt.Println(ages)
}
