package main

import "fmt"


type Employee struct{
	Name string
}
func SearchEmployee(employee []Employee,name string)(Employee,bool){
	for _,employees:=range employee{
		if name==employees.Name{
			return employees,true
		}
		
	}
	return Employee{},false
}

func main() {
list:=[]Employee{
	{Name:"Daler"},
	{Name:"Doni"},
}
fmt.Println(SearchEmployee(list,"Doni"))
	
}
