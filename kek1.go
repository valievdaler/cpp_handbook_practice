package main

import (
	"fmt"
	"sync"
)

func producer(ch chan<- int, start, end int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := start; i <= end; i++ {
		ch <- i
	}
}

func main() {
	ch := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)

	go producer(ch, 1, 5, &wg)
	go producer(ch, 6, 10, &wg)

	go func() {
		wg.Wait()
		close(ch)

	}()

	for value := range ch {
		fmt.Println(value)
	}

}
