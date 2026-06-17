package main

import "fmt"

type user struct {
	name       string
	age        int
	isLoggedIn bool
	greet      func()
}

func main() {
	user1 := user{
		name:       "keya",
		age:        40,
		isLoggedIn: false,
	}
	
	user1.greet =func() {
		fmt.Println	("Hello",user1.name)
		}
	
		user1.greet()

}
