package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Position string `json:"position"`
}

func main() {

	var user []User

	data := []byte(`[
	{
	"name":"Daler",
	"age":19,
	"position":"Backend Developer"
	},

	{
	"name":"Shera",
	"age":19,
	"position":"Frontend Develepor"
	}
	
	
	
	]`)



	err := json.Unmarshal(data, &user)
	if err != nil {
		fmt.Print(err)
		return
	}
	for _,u:=range user{
		fmt.Println("Name:",u.Name,"\tAge:",u.Age,"\tPosition:",u.Position,"\n")
	}

	user1:=User{
		Name:"Daler",
		Age:19,
		Position:"Go Developer",
	}

	user=append(user, user1)

	info,err1:=json.Marshal(user)
	if err1!=nil{
		fmt.Println(err)
		return
	}
	fmt.Println(string(info))
}
