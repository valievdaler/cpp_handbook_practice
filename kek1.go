package main

import "fmt"

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func printArea(s Shape) {
	fmt.Println(s.Area())
}

func totalArea(shape []Shape) float64 {

	var result float64
	for _, area := range shape {
		result += area.Area()
	}

	return result
}

func checkShape(s Shape){
	circle,ok:=s.(Circle)
	if ok{
		fmt.Println(circle.Radius)
	}else{
		fmt.Println("Unknown Shape")
	}
}

func main() {
	r := Rectangle{Width: 5, Height: 10}
	c := Circle{Radius: 3}

	s := []Shape{r, c}
	fmt.Println(totalArea(s))

	checkShape(c)
	checkShape(r)

}
