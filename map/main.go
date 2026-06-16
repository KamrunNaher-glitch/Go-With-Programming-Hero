package main

import "fmt"

type user struct {
	name       string
	age        int
	isLoggedIn bool
}


func main() {
	// myMap := make(map[string]int)
	// myMap["user1Score"] =5
	// fmt.Println(myMap)
	// myMap := map[string]string {
	// 	"name": "Keya",
	// 	"success": "OK",
	// }
	// fmt.Println(myMap["name"])

	myMap := map[string]user{
		"data" : user {
			name: "keya",
			age: 25,
			isLoggedIn: false,
		},
	}
	fmt.Println(myMap)

}

// crating map (using  make and literal)
// accessing map values
// adding new key-value pair to map
// deleting key-value pair from map
// map of struct
// iterating over map