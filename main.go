package main

import (
	_ "errors"
	"fmt"
	_ "fmt"
	_ "math"
	_ "slices"
	_ "strconv"
)

type Book struct {
	ID int
	Title string
}


func (b *Book) setTitle(title string){
	b.Title = title
}
func change(x *int){
	*x = 100
}


func main() {
	var b Book = Book{ID: 1,Title: "Song Of Fire And Ice"}
	fmt.Println(b)
	(b).setTitle("Harry and Potter")
	fmt.Println(b)

}

