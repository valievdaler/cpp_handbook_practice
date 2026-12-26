package main

import "fmt"

func producer(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
	}
}

func main() {

	ch := make(chan int, 5)

	go producer(ch)
	var result int
	for i := 1; i <= cap(ch); i++ {
		result=<-ch
		fmt.Println(result)
	}

}
