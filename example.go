package main

import "fmt"

// len, cap, *ptr->firstEl

func main() {

	original := []int{10, 20, 30, 40, 50}

	s1 := original[1:3]
	s2 := original[2:5]
	fmt.Println(s1) // {20, 30}
	fmt.Println(s2) // {30, 40, 50}

	s1[1] = 99
	fmt.Println(original) // {10, 20, 99, 40, 50}
	fmt.Println(s1)       // {20, 99}
	fmt.Println(s2)       // {99, 40, 50}

	//  it happens because you are not creating new slices, thus new underlying array is not created
	//	s1 itself refers to original(*[]array, len, cap)
	//	you change the the s[1] element and it affect all your slices created under that original array structure
}
