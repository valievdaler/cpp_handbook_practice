package main

import "fmt"

type Str struct {
	Name     string
	Age      int
	Position string
}

func (empl Str) EmployeePrint() {
	fmt.Println(empl.Name,empl.Age,empl.Position)

	

}

func main() {

	employees := []Str{
		{Name: "Daler", Age: 19, Position: "Backender"},
		{Name: "Doni", Age: 19, Position: "Dodik"},
	}

	for _, employee := range employees {
		employee.EmployeePrint()
	}

}
