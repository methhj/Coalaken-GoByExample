package main

import (
	"bytes"
	"fmt"
	"regexp"
)

var pln = fmt.Println

func main() {
	match, _ := regexp.MatchString("p([a-z]+)ch", "peach")
	pln(match)

	r, _ := regexp.Compile("p([a-z]+)ch")
	pln(r.MatchString("peach"))
	pln(r.MatchString("peach punch"))
	pln("idx:", r.FindStringIndex("peach punch"))
	pln(r.FindStringSubmatch("peach punch"))
	pln(r.FindStringSubmatchIndex("peach punch"))
	pln(r.FindAllString("peach punch pinch", -1)) // -1 находит все совпадения в строке, 1 - одно, 2 - два и тд
	pln(r.FindAllString("peach punch pinch", 2))
	pln("ALL:", r.FindAllStringSubmatchIndex("peach punch pinch", -1))

	r = regexp.MustCompile("p([a-z]+)ch")
	pln("regexp:", r)

	pln(r.ReplaceAllString("a peach", "<fruit>"))

	in := []byte("a peach")
	out := r.ReplaceAllFunc(in, bytes.ToUpper)
	pln(string(out))
}
