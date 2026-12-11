package main

import "fmt"

func isAdult(age int) bool {
	return age >=18

}

func main() {

	fmt.Println(isAdult(15))
	fmt.Println(isAdult(19))
	fmt.Println(isAdult(25))
}
