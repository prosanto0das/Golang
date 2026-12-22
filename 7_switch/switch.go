package main

import (
	"fmt"
	"time"
)

func main() {

	// simple switch statement ---> one case will be executed
	// var x int = 1

	// switch x {
	// case 1:
	// 	fmt.Println("x is 1")
	// case 2:
	// 	fmt.Println("x is 2")
	// default:
	// 	fmt.Println("x is neither 1 nor 2")
	// }

	// switch statement with multiple cases ---> one case will be executed
	var x int = 2

	switch x {
	case 1, 3, 5:
		fmt.Println("x is odd")
	case 2, 4, 6:
		fmt.Println("x is even")
	default:
		fmt.Println("x is neither odd nor even")
	}

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday.")
	}

	// type switch statement ---> one case will be executed

	whoAmI := func(i interface{}) {
		switch v := i.(type) {
		case int:
			fmt.Printf("I'm an int and my value is %d\n", v)
		case string:
			fmt.Printf("I'm a string and my value is %s\n", v)
		default:
			fmt.Printf("I don't know what I am!\n")
		}
	}

	whoAmI(42)
	whoAmI("hello")
	whoAmI(3.14)
}
