package main

import (
	"encoding/json"
	"fmt"
)

type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type Employee struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Product struct {
	Name1 string `json:"name1"`
	Price int    `json:"price"`
}

func main() {
	var msg Message
	data := []byte(`{
"type":"employee",
"data":{
"name":"Daler",
"age":19

}
	}`)
	info := []byte(`{
"type":"product",
"data":{
"name1":"MacBook",
"price":1900

}
	}`)

	messages := [][]byte{data, info}
	for _, item := range messages {
		err := json.Unmarshal(item, &msg)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(msg.Type)
		fmt.Println(string(msg.Data))

		switch msg.Type {
		case "employee":
			var employee Employee

			err := json.Unmarshal(msg.Data, &employee)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(employee.Name, employee.Age)
		case "product":
			var product Product

			err := json.Unmarshal(msg.Data, &product)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(product.Name1, product.Price)
		}

	}

}
