package main

import "fmt"

type Chel struct {
	Name string
	Age  int
	City string
}

type ChelList []Chel

func (c *Chel) change() {
	c.Age++
}

func main() {

	var c Chel
	c.Age = 19
	(&c).change()
	fmt.Println(c.Age)
}
