package main

import (
	"fmt"
	"time"
)

func count() {
	for i := 0; i <= 10; i++ {
		fmt.Println(i)
	}
}

func letters(){
	for i:='A';i<='J';i++{
		fmt.Printf("%c\n",i)
	}
}

func main() {
	go letters()
	go count()
	time.Sleep(time.Second)
}
