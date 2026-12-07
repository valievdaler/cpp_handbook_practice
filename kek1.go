package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name string `json:"name"`
	Num  int    `json:"num"`
}

func main() {
	

	user:= make(map[string]User)

	user["user-1"]=User{
		Name:"Daler",
		Num:1234,
	}

	user["user-2"]=User{
		Name:"Doni",
		Num:4321,
	}

	data,err:=json.Marshal(user)
	if err!=nil{
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))
}
