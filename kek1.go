package main

import (
	"fmt"
	"sort"
)

func main() {

	phones := map[string]int{
		"Daler": 998505789900,
		"Andrey":111111111,
		"Jakha":22222222,
	}

	var names []string

	for name:=range phones{
		names = append(names, name)
	}

	sort.Strings(names)
	for _,phone:=range names{
		fmt.Println(phone)
	}
}
