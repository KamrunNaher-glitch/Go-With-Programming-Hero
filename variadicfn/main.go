package main

import "fmt"

func sumTwo(a, b int) int {
	return a + b
}

func main() {
	sum := sumTwo(5, 10)
	fmt.Println(sum)
}