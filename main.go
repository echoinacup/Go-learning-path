package main

import (
	"fmt"

	"github.com/echoinacup/go-learning-path/basics"
)

func main() {
	fmt.Print("Working fine")

	res, err := basics.DivideSimpleErrorHandling(6, 0)
	fmt.Println(res, err)
}
