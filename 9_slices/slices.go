package main

import (
	"fmt"
	"slices"
)

// slice means dynamic array ---> vector
// when it resize it double the current capacity

func main() {

	// uninitialized slice is nil(null)
	// var nums []int
	// fmt.Println(nums)
	// fmt.Println(nums == nil)
	// fmt.Println(len(nums))

	// if we want to start with a initial size

	// var nums2 = make([]int, 5)
	//fmt.Println(nums2)
	// nums2 = append(nums2, 1)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 2)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 3)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 4)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 5)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 6)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 7)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 8)
	//fmt.Println(cap(nums2))

	// nums2 = append(nums2, 9)

	//fmt.Println(nums2)
	//fmt.Println(cap(nums2))

	// nums2[0] = -1
	// nums2[1] = -2
	// nums2[2] = -3
	// nums2[3] = -4

	// fmt.Println(nums2)
	// fmt.Println(cap(nums2))

	// capacity ---> max number of elements it can fit

	// nums3 := []int{}
	// fmt.Println(nums3)
	// fmt.Println(cap(nums3))
	// fmt.Println(len(nums3))

	var nums = make([]int, 5)
	nums = append(nums, 10)
	fmt.Println(nums)
	var nums2 = make([]int, 13)
	copy(nums2, nums)
	fmt.Println(nums2)

	// slice method
	var nums4 = []int{1, 2, 3, 4, 5}
	fmt.Println(nums4[2:3])

	// slice package

	var vec1 = []int{1, 2, 3, 4, 5}
	var vec2 = []int{1, 2, 3, 4, 5, 6}
	fmt.Println(slices.Equal(vec1, vec2))

	// 2d slices

	var vec = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(vec)
}
