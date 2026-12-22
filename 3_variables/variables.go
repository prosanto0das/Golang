package main

import "fmt"

func main() {

	// if we dont initialize the variable, we have to specify the type explicitly
	var str string

	str = "Prosanto das sagor"

	fmt.Println(str)

	var s = "Hello, World!"
	// if we  initialize the variable, we don't have to specify the type explicitly
	// Go will infer it from the value

	var isActive = true

	fmt.Println(isActive)

	fmt.Println(s)

	// shorthand ------> we will use this when we are declaring and initializing the variable at the same time

	name := "John Doe"
	fmt.Println(name)

	// var price float64 = 99.99
	// var price = 99.99
	price := 99.99

	fmt.Println(price)
}
