package main

import "fmt"

// len, cap, *ptr->firstEl

func main() {

	original := []int{10, 20, 30, 40, 50} // original(*[]FirstArray, len 5, capacity 5)
	a := original[:2]                     // a(*[]FirstArray, len 2, capacity 5); {10, 20}

	a = append(a, 10) //{10, 20, 10}
	a[0] = 99         //{99, 20, 10}

	a = append(a, 100) //{99, 20, 10, 100}
	a = append(a, 100) //{99, 20, 10, 100, 100}
	a = append(a, 100) //{99, 20, 10, 100, 100, 100} // *[]SecondArray
	a[2] = 99          //{99, 20, 99, 100, 100, 100}

	fmt.Printf("mem:%p, slice:%v", original, original) //{99, 20, 10, 100, 100}
	fmt.Printf("\nmem:%p, slice:%v", a, a)             //{99, 20, 99, 100, 100, 100}

	//slice original >>> this happens because append works with initial array *[]FirstArray
	//slice a >>> 2nd element changed to 99 because capacity was over initial 5
	// and new Underlying Array was created when last a = append(a, 100) happened
}
