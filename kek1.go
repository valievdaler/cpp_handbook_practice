package main


import "fmt"



var m=make(map[string]int)


func k(list []string) string {
	return fmt.Sprintf("%q",list)
}

func Add(list []string){
	m[k(list)]++
}

func Count(list []string) int{
	return m[k(list)]
}

func main() {


	Add([]string{"Go","Java"})
	Add([]string{"C++"})

	fmt.Println(Count([]string{"Go"}))
	fmt.Println(Count([]string{"Go","Java"}))
	fmt.Println(Count([]string{"C++"}))

}	
