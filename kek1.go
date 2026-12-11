package main

import "fmt"


type Employee struct{
	Salary float64
}

func CalculateAverageSalary(employee []Employee)float64{
	var total float64
	if len(employee)==0{
		return 0
	}else{
		for _,empl:=range employee{
			total+=empl.Salary
		}
	}
	return total/float64(len(employee))
}

func main() {
	salary:=[]Employee{
		{Salary:1000},
		{Salary:2000},
		{Salary:3000},
	}

	fmt.Println(CalculateAverageSalary(salary))
	
}
