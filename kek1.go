package main

import (
	"encoding/json"
	"fmt"
)

type Json struct {
	Name string `json:"name"`
	Age  int    `json:"age,omitempty"`
}

func main() {
	user := Json{
		Name: "Daler",
	}

	data, err := json.Marshal(user)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))
}
