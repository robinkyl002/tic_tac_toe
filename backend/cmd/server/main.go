package main

import "fmt"

func main() {
	fmt.Println("Hello world!")

	sum := add(5, 2)

	fmt.Printf("5 plus 2 is equal to %d", sum)
}

func add(a int, b int) int {
	return a + b
}
