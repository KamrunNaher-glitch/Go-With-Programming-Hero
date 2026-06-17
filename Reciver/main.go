package main

import "fmt"

type user struct {
	name       string
	age        int
	isLoggedIn bool
}

func main() {
	user1 := user{
		name:       "keya",
		age:        40,
		isLoggedIn: false,
	}
	user1.greet()
	// pointerUser1 := &user1
	user1.login()
	fmt.Printf("%v",user1)
}

func (u *user) login(){
	(u).isLoggedIn = true
}

func (u user) greet() {
	fmt.Println("Hello",u.name)
}