package main

import "fmt"

func (Str) Alo(name string, age int, position string) {
	fmt.Println("Name:\t", name, "\nAge:\t", age, "\nPosition:\t", position)
}

type Str struct {
	Name string
}

func main() {

	var user Str

	user.Alo("Daler", 19, "Backend Developer")

}
