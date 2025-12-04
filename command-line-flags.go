package main

import (
	"flag"
	"fmt"
)

func main() {
	wordPtr := flag.String("word", "foo", "a string")
	numbPtr := flag.Int("numb", 42, "an int")
	forkPtr := flag.Bool("fork", false, "a bool")

	var svar string
	flag.StringVar(&svar, "svar", "bar", "a string var")
	flag.Parse()

	pln := fmt.Println
	pln("word", *wordPtr)
	pln("numb", *numbPtr)
	pln("fork", *forkPtr)
	pln("svar", svar)
	pln("tail", flag.Args())
}
