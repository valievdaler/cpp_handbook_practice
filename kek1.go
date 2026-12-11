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
	data := Template{
		Name: "Daler",
		Age:  9,
	}

	templ, err := template.New("page").Parse(
		`<h1>Hello,{{.Name}}!<h1>

		<p>Your age:{{.Age}}.<p>
		{{if ge .Age 18}}
		<p>Adult user<p>
		{{else}}
		<p>Young<p1>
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
