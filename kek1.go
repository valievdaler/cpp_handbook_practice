package main

import "fmt"

type Tree struct {
	value       int
	left, right *Tree
}

func add(t *Tree, value int) *Tree {
	if t == nil {
		t = new(Tree)
		t.left = nil
		t.right = nil
		t.value = value
		return t
	}

	if value < t.value {
		t.left = add(t.left, value)
	} else {
		t.right = add(t.right, value)
	}

	return t
}

func appendValue(result []int, t *Tree) []int {
	if t == nil {
		
		return result
	} else {
		result = appendValue(result, t.left)
		result = append(result, t.value)
		result = appendValue(result, t.right)
	}
	return result
}

func sort(values []int) {

	var root *Tree
	for _, v := range values {
		root = add(root, v)
	}

	appendValue(values[:0], root)

}

func main() {

	num := []int{6, 2, 3, 43, 4}
	sort(num)
	fmt.Print(num)

}
