package main

import (
	"encoding/json"
	"fmt"
)


func main() {

	user :=make(map[string]int)

	user["Daler"] = 1234
	user["Jakha"] = 4321

	data, err := json.Marshal(user)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))
}
