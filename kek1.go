package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var user map[string]int

	data := []byte(`{
	
	"Daler":1234,
	"Doni":4321
	
	}`)

	err := json.Unmarshal(data, &user)

	if err != nil {
		fmt.Println(err)
		return
	}
	for name,phone:= range user{
		fmt.Println(name,phone)
	}
}
