package main

import "fmt"

func main() {
	bigArray :=[5]int {10,20,30,40,50}

	modifyWithoutPointer(bigArray)
	fmt.Println("After With Pointer",bigArray)

	modifyWithPointer(&bigArray)
	fmt.Println("After With Pointer:",bigArray)
}

func modifyWithoutPointer(arr [5]int){
	arr[0] = 999
	fmt.Println("Inside Without Pointer:", arr)
}

func modifyWithPointer(arr *[5]int){
	arr[0] = 777
	fmt.Println("Inside with pointer:" ,*arr)
}