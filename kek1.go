package main

import "fmt"

func Students(student map[string]int) (string, int) {
	Name := ""
	Score := 0

	for name, score := range student {
		if score > Score {
			Score = score
			Name = name
		}
	}
	return Name, Score
}

func main() {
	student := make(map[string]int)
	student["Daler"] = 22
	student["Doni"] = 33
	student["Jakha"] = 44

	fmt.Println(Students(student))

}
