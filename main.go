package main

import (
	"fmt"
	"math"
	_ "strconv"
)

// import "net"

type Person struct {
	name string
	age uint
	f func() Person
}


type Shape interface {
	getPerimeter() uint
	getArea() uint
}

func (t Triangle) getPerimeter() uint{
	return  t.a + t.b + t.c
}

func (tri Triangle) getArea() uint{
	s := tri.getPerimeter()
	area := s * (s-tri.a) * (s-tri.b) * (s-tri.c)
	a := math.Sqrt(float64(area))
	return  uint(a)
}
type Triangle struct {
	a uint
	b uint
	c uint
}

func sum(nums ...int) (x int) {

	for _,v := range nums {
		x += v
	}

	return x
}


func main() {
	var s Shape = Triangle{1,2,3}
	fmt.Println(s)
	fmt.Println(s.getPerimeter())
	fmt.Println(s.getArea())



}

func test(arr [2][2]int) [2][2]int {
	fmt.Printf("%T \n",arr)
	arr[1] = [2]int {900,100}
	return arr
}
