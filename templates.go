package main

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

func main() {
	t1 := template.New("t1")
	t1, err := t1.Parse("Value is {{.}}\n")
	if err != nil {
		panic(err)
	}

	var Stdout = os.Stdout

	t1 = template.Must(t1.Parse("Value {{.}}\n"))
	t1.Execute(Stdout, "some text")
	t1.Execute(Stdout, 5)
	t1.Execute(Stdout, []string{
		"Go",
		"Rust",
		"C++",
		"C#",
	})

	Create := func(name, t string) *template.Template {
		return template.Must(template.New(name).Parse(t))
	}

	t2 := Create("t2", "Name: {{.Name}}\n")
	t2.Execute(Stdout, struct {
		Name string
	}{Name: "John"})

	t2.Execute(Stdout, map[string]string{
		"Name": "Mickey Mouse",
	})

	t3 := Create("t3", "{{if . -}} yes {{else -}} no {{end}}wow\n")
	t3.Execute(Stdout, "not empty")
	t3.Execute(Stdout, "")

	fmt.Println("Choose one ^-^ -->:")
	t4 := Create("t4", "{{range .}}->{{.}} {{end}}\n")
	t4.Execute(Stdout, []string{"Go", "Rust", "C++", "C#"})

	type Item struct {
		Index int
		Name  string
	}
	items := []Item{
		Item{1, "Go"},
		Item{2, "Rust"},
		Item{3, "C++"},
		Item{4, "C#"},
	}
	fmt.Println(strings.Repeat("\n", 5))
	t5 := template.Must(template.New("t5").Parse("Choose one <(^-0)>: {{range .}}\n{{.Index}}) {{.Name}}{{end}}\n"))
	t5.Execute(Stdout, items)

}
