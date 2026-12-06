package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {

	var user []User

	data := []byte(`[
	{
	"name":"Daler",
	"age":19
	},

	{
	"name":"Shera",
	"age":19
	}
	
	
	
	]`)

	err := json.Unmarshal(data, &user)
	if err != nil {
		fmt.Print(err)
		return
	}
	fmt.Println(user[0].Name)
	fmt.Println(user[0].Age)
	fmt.Println(user[1].Name)
	fmt.Println(user[1].Age)
}
