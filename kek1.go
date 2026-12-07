package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type User struct {
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Position string `json:"position"`
}

func main() {

	var user User

	data := `{
	
	"name":"Daler",
	"age":19,
	"position":"Backend Developer",
	"gender":"male"
	}`

	reader := strings.NewReader(data)

	decoder := json.NewDecoder(reader)

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&user); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.Name,user.Age,user.Position)
}
