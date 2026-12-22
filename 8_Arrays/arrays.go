package main

import "fmt"

// Arrays in Go are fixed-size sequences of elements of the same type.

func main() {

	var nums [10]int // Declare an array of 10 integers

	fmt.Println(len(nums))

	nums[0] = 1 // Assign values to the array
	nums[1] = 2
	nums[2] = 3

	// fmt.Println(nums)

	// for i:=0; i<len(nums); i++ {
	// 	println(nums[i])
	// }

	var array [12]string // Declare an array of 12 strings
	fmt.Println(array)

	var array2 [3]int
	fmt.Println(array2)

	nums2 := [5]int{1, 2, 3, 4, 5} // Declare and initialize an array
	fmt.Println(nums2)

	// Declare and initialize an array with inferred length
	nums4 := [...]int{1, 2, 3, 4, 5}
	fmt.Println(nums4)
	fmt.Println(len(nums4))

	// Declare and initialize an array with specific indices
	nums5 := [5]int{0: 1, 2: 3, 4: 5}
	fmt.Println(nums5)

	// Declare and initialize a multi-dimensional array
	var multiArray [2][3]int
	multiArray[0][0] = 1
	multiArray[0][1] = 2
	multiArray[0][2] = 3
	multiArray[1][0] = 4
	multiArray[1][1] = 5
	multiArray[1][2] = 6

	fmt.Println(multiArray)

	nums6 := [2][3]int{{1, 2, 3}, {4, 5, 6}} // Declare and initialize a multi-dimensional array
	fmt.Println(nums6)
}
