package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0

	var mut sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			mut.Lock()
			defer mut.Unlock()
			
			counter += 1000
			
		}()

	}

	wg.Wait()
	fmt.Println(counter)
}
