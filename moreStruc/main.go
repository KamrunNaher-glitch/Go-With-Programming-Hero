package main

import "fmt"

func main() {
	myMap := map[string]string{
		"Name":    "Keya",
		"Success": "ok",
	}
	for key, value := range myMap {
		fmt.Println(key,value)
	}
}

