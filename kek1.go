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

	c:=Chel{Age:19}
	ptr:=&c
	(ptr).Age=20
	fmt.Println(c.Age)
}
