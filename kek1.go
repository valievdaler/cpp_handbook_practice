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

	var user User
	data := []byte(`{

	"name":"Daler",
	"age":19,
	"address": {
		"city":"Tashkent",
		"country":"Uzbekistan"
	}
	
	}`)

	err := json.Unmarshal(data,&user)

	if err!=nil{
		fmt.Println(err)
		return
	}
	fmt.Println(user.Name,user.Age,user.Address.City,user.Address.Country)

	user=User{
		Name:"Alex",
		Age:25,
		Address:Address{
			City:"London",
			Country: "UK",
		},
	}

	info,err1:=json.Marshal(user)
	if err1!=nil{
		fmt.Println(err1)
		return
	}
	fmt.Println(string(info))
}
