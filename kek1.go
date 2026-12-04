package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Employee struct {
	ID         string
	full_name  string
	occupation string
}

var p1 Employee
var employee []Employee

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	var choice int
	for choice != 3 {
		fmt.Println("Enter your choice:")
		scanner.Scan()
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Invalid choice")
			continue
		}

		choice = n

		switch choice {
		case 1:

			fmt.Println("Enter your full name:")
			scanner.Scan()
			p1.full_name = scanner.Text()

			fmt.Println("Enter your ID:")
			scanner.Scan()
			p1.ID = scanner.Text()

			fmt.Println("Enter your occupation:")
			scanner.Scan()
			p1.occupation = scanner.Text()

			employee = append(employee, p1)

		case 2:

			for i, employees := range employee {
				fmt.Println("Employee N_", i+1)
				fmt.Println("Name:", employees.full_name)
				fmt.Println("ID:", employees.ID)
				fmt.Println("Occupation:", employees.occupation)
			}

		case 3:
			fmt.Print("Bye")
			return

		default:
			fmt.Println("Invalid choice")
		}

	}
}
