package main

import "fmt"

func main() {
	original := []int{1, 2, 3, 4, 5}
	fmt.Printf("mem: %p, slice: %v", original, original)
	for i := range original {
		original[i] = i + 1
	}
	fmt.Printf("\nmem: %p, slice: %v", original, original)

	// you can change value in slice and still be in the same array
	// as long as it's within range of length and capacity
}
