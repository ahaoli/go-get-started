package main

import "fmt"

var globalVar = 10

func main() {
	a := 1
	fmt.Println(a)

	var b = 2
	fmt.Println(b)

	var c int
	c = 3
	fmt.Println(c)

	fmt.Println("Hello, World!")
}
