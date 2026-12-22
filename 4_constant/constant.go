package main

import "fmt"



const pi = 3.14
var school = "ABC School"

// amount := 100  // we cant initialize a variable with := outside a function, it will give an error

func main() {


	const name = "John Doe"

	fmt.Println(name)


	const age = 30
	fmt.Println(age)


	fmt.Println(pi)
	fmt.Println(school)



	// constant grouping

	const( 
		port = 8080
		host = "localhost"	
	)


	fmt.Println(port)
	fmt.Println(host)




}
