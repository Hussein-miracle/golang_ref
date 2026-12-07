package main

import (
	"fmt"
	"errors"
	// - "math"
	// _ "strconv"
)

func add_a2ost[T int | float64 | string](a T,b T) T {
	return a + b
}


func deferred_func(){
	fmt.Println("deferred func executed")
	r := recover()
	if r == nil {
		fmt.Println("No error")
	}else {
		fmt.Println(r)
	}
}

func divide(a int,b int) (int,error) {
	if b == 0{
		return b,errors.New("Division by zero error")
	}

	return  a / b , nil
}


func main() {
	r,e := divide(1,0)
	fmt.Println(r,e)
	defer deferred_func()
	panic("Damn! here is an error")
	fmt.Println("Success!")

}

