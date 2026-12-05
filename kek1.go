package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Daler struct {
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Position string `json:"position"`
}

func main() {
	user := Daler{
		Name:     "Daler",
		Age:      19,
		Position: "Backend Develepor",
	}

	encoder := json.NewEncoder(os.Stdout)

	err := encoder.Encode(user)
	if err != nil {
		fmt.Println(err)
		return
	}

	data := []byte(`{
	"name": "Alex",
    "age": 25,
    "position": "Go Developer"
	}`)

	reader:=strings.NewReader(string(data))
	decoder:=json.NewDecoder(reader)
	var p2 Daler
	if err=decoder.Decode(&p2); err!=nil{
		fmt.Println(err)
		return
	}
	fmt.Println(p2.Age,p2.Name,p2.Position)

	
}
