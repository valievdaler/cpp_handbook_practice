package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name    string  `json:"name"`
	Age     int     `json:"age"`
	Address Address `json:"address"`
}
type Address struct {
	City    string `json:"city"`
	Country string `json:"country"`
}

func main() {
	user := User{
		Name: "Daler",
		Age:  19,
		Address: Address{
			City:    "Tashkent",
			Country: "Uzbekistan",
		},
	}

	data, err := json.Marshal(user)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))

}
