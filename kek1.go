package main

import "fmt"

func Get(value any) {
	switch v := value.(type) {
	case int:
		fmt.Println("This is an integer", v)
	case float64:
		fmt.Println("This is a float64", v)
	case string:
		fmt.Println("this is a string", v)
	case bool:
		fmt.Println("this is bool",v)
	case []int:
		fmt.Println("this is a slice of integers", v)
		for _, values := range v {
			fmt.Println(values)
		}

	default:
		fmt.Println("Unknown", v)
	}
}

func main() {
	Get(1)
	Get(1.1)
	Get("Daler")
	Get(false)
	Get([]int{1,2,3,4})
}
