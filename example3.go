package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4}
	b := a[:2]         // { 1 , 2 }
	c := append(b, 10) // {1, 2, 10}

	c[0] = 100 // {100, 2, 10}

	fmt.Println("a:", a) // {100, 2, 10, 4}
	fmt.Println("b:", b) // { 100, 2 }
	fmt.Println("c:", c) // {100, 2, 10}
}
