package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name     string  `json:"name"`
	Age      int     `json:"age"`
	Nickname *string `json:"nickname"`
}

func main() {

	nickname := "Relad"
	user := User{
		Name:     "Daler",
		Age:      19,
		Nickname: &nickname,
	}

	data := []byte(`{

		"name":"Alex",
		"Age":19,
		"nickname":null


	}`)
	err := json.Unmarshal(data, &user)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.Name)
	fmt.Println(user.Age)
	fmt.Println(user.Nickname)

}
