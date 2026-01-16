package main

import (
	"fmt"
	"slices"
)

func main() {
	//Slices is dynamic array

	var nums []int
	fmt.Println(nums)

	//In Go, make() is a built-in function used to initialize and 
	// allocate memory for certain reference types so they are ready to use.
	var slice = make([]int , 3)
	slice = append(slice, 1)
	slice = append(slice, 2)
	fmt.Println(slice)

	//output :- [0 0 0 1 2]
	/*
		make([]int, 3) means:
		“Create a slice already containing 3 elements.”
		It means “create 3 elements, all initialized”.
		Those elements are real values, not placeholders.

		Correct way
		slice := make([]int, 0, 3)
		...
		output :- [1 2]
	*/

	//we can use index to access the sliec items
	fmt.Println(slice[0])

	//this is also we can initalize
	nums2 := []int{}
	fmt.Println(nums2)

	//slice operator-":"
	var nums3 =[]int{1,2,3}
	fmt.Println(nums3[0:1])

	//slices package has builtin funtion like Equal , etc
	var nums4 = []int{1,2,3}
	var nums5 = []int{1,2,3}
	fmt.Println(slices.Equal(nums4 , nums5))

}