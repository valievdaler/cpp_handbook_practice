package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println(len("Hello"))                     // 5
	fmt.Println(len("Привет"))                    // 12
	fmt.Println(len("你好"))                        // 6
	fmt.Println(utf8.RuneCountInString("😊")) // 4
}
