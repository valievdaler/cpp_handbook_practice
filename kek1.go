package main

import (
	"fmt"
)

func sendMessage(name string, ch chan string) {
	ch <- name
}

func getMessage(ch chan string) {
	name := <-ch
	fmt.Println("Hello", name)
}

func main() {
	ch := make(chan string)
	name := "Daler"
	go sendMessage(name, ch)
	getMessage(ch)

	

}
