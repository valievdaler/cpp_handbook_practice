package main

import "fmt"

func minMax(a, b, c int) (int, int) {
	min := a
	max := a
	if min > b {
		min = b
	}
	if min > c {
		min = c
	}
	if b > max {
		max = b
	}
	if c > max {
		max = c
	}
	return min, max

}

func main() {
	fmt.Print(minMax(10, 40, 1))
}
