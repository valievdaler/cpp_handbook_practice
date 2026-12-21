package main

import "fmt"

func check(c int) {
	result:=1
	for c!=1{
		result*=c
		c--
		
		
	}
	fmt.Println(result)
}

func main() {

	check(5);
}
