package main

import "fmt"

func main() {

	x := 10
	if x > 5 {
		fmt.Println("x is greater than 5")
	} else {
		fmt.Println("x is not greater than 5")
	}

	amount := 50
	if amount > 50 {
		fmt.Println("Amount is greater than 50")
	} else if amount == 50 {
		fmt.Println("Amount is equal to 50")
	} else {
		fmt.Println("Amount is less than 50")
	}

	var role = "admin"
	var hasAccess = false

	if role == "admin" && hasAccess {
		fmt.Println("Access granted")
	} else {
		fmt.Println("Access denied")
	}

	// declaring a variable in the if statement

	if age := 20; age >= 18 {
		fmt.Println("You are an adult")
	} else if age >= 13 {
		fmt.Println("You are a teenager")
	} else {
		fmt.Println("You are a child")
	}


	// go does not have a ternary operator, but you can achieve similar functionality using if-else statements

}
