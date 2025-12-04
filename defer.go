package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "defer.txt")
	f := createFile(path)
	defer closeFile(f)
	writeFile(f, "hello world")
	data := readFile(path)
	fmt.Println(data)
}

func createFile(p string) *os.File {
	fmt.Println("creating")
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	return f
}

func closeFile(f *os.File) {
	fmt.Println("closing")
	err := f.Close()

	if err != nil {
		panic(err)
	}
}

func writeFile(f *os.File, data string) {
	fmt.Println("writing")
	fmt.Fprintln(f, data)
}

func readFile(p string) string {
	fmt.Println("reading")
	data, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	return string(data)
}
