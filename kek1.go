package main

import (
	"encoding/json"
	"fmt"
)

type daler struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {

	p1 := daler{
		Name: "Daler",
		Age:  19,
	}

	data, err := json.Marshal(p1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))

	info := []byte(`{
	"name":"John",
	"age":25
	}`)
	err = json.Unmarshal(info, &p1)
	if err!=nil{
		fmt.Println(err)
		return
	}
	fmt.Println(p1.Name," ",p1.Age)
}
