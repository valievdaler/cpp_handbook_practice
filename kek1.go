package main

import (
	"html/template"
	"os"
)

type Template struct {
	Name string
	Age  int
}

func main() {
	data := []Template{
		{Name: "Daler", Age: 19},
		{Name: "Shera", Age: 19},
		{Name: "Doni ", Age: 18},
	}

	templ, err := template.New("page").Parse(
		`<h1>Hello Users!</h1>,

		<p>Names</p>,
		
		{{range .}},
			<p>{{.Name}}</p>,
			<p>{{.Age}}</p>
		{{end}}
		`,
	)

	if err != nil {
		panic(err)
	}

	err = templ.Execute(os.Stdout, data)
	if err != nil {
		panic(err)
	}
}
