package main

import ("errors"; "fmt"; "slices"; _ "math"; _ "strconv";)

type Number interface {
	int | uint | float64 | float32
}
type String interface {
	string
}

type GenericSlice[T any] []T;



func add_a2ost[T Number | String](a T,b T) T {
	return a + b
}


func getValues[K comparable,V any](mp map[K]V) (values []V) {
	for _,v := range mp{
		values = append(values, v)
	}
	return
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
	str := add_a2ost("ball","ers")
	fmt.Println(str,"result")

	sli := (getValues(map[string]int{"a":5,"z":0}))
	slices.Sort(sli)
	fmt.Println(sli,"sli")
}

