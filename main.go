package main

import (
	_ "errors"
	"fmt";
	_ "time";
	_ "math"
	_ "slices"
	_ "strconv"
)


func add(x int,y int,channel chan int) {
	s := x + y
	fmt.Println(s)
	channel <- s
}


func main() {
	channel := make(chan int)
	go add(5,6,channel)
	go add(15,6,channel)
	go add(5,10,channel)
	go add(1,13,channel)
	x := <- channel
	x = <- channel
	x = <- channel
	x = <- channel
	fmt.Println("Success")
	fmt.Println(x)
}

