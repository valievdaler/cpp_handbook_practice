package main

import "fmt"

func send(ch chan<- int,num int) {
	for i := 0; i < num; i++ {
		ch <- i
	}
}
func receive(ch <-chan int) {
	for i := 0; i < 5; i++ {
		result := <-ch
		fmt.Print(result)
	}

}

func main() {
	ch := make(chan int)
	num:=5
	go send(ch,num)
	receive(ch)
}
