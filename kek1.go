package main

import "fmt"

func equal(x, y map[string]int) bool {
	if len(x) != len(y) {
		return false
	}
	for k, xv := range x {
		if yv, ok := y[k]; !ok || yv != xv {
			return false
		}
	}
	return true
}
func main() {

	x := make(map[string]int)
	y := make(map[string]int)

	x["Daler"] = 20
	y["Jakha"] = 23

	fmt.Println(equal(x, y))

}
