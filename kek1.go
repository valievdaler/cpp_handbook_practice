package main

import "fmt"

type Chel struct {
	Name string
	Age  int
	City string
}

type ChelList []Chel 

func (c ChelList) display() {
	for _, name := range c {
		fmt.Println(name)
	}
}

func main() {
	c := ChelList{
		{Name: "Daler", Age: 19, City: "Tashkent"},
		{Name: "Doni", Age: 19, City: "Samarkand"},
	}

	c.display()

}
