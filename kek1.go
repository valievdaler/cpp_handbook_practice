package main

import (
	"encoding/json"
	"fmt"
)

func main() {

	data := []byte(`{
	
	"name": "Daler",
    "age": 19,
    "is_student": true
	
	}`)

	var result any

	err := json.Unmarshal(data, &result)
	if err != nil {
		fmt.Println(err)
		return
	}
	user := result.(map[string]any)
	name := user["name"].(string)
	age := user["age"].(float64)
	is_student := user["is_student"].(bool)

	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(is_student)

}
