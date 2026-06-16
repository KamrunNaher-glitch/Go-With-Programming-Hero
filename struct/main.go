package main

import "fmt"

// type additionalInfo struct {
// 	phone int 
// 	address string
// }

// type user struct {
// 	name  string
// 	email string
// 	metaInfo  additionalInfo 
// }

type user struct {
	name string 
	age int 
	role string 
}

func main() {
	// john := user{name: "john", email: "john@email.com"}

	// john.email = "mizan@mail.com"

	// fmt.Println(john.email)

	// john := user{
	// 	name:  "john",
	// 	email: "john@mail.com",
	// 	metaInfo: additionalInfo{
	// 		phone:   017273434,
	// 		address: "165/1, Rampura",
	// 	},
	// }

	// fmt.Printf("%+v",john)

	newUser := func(name string,age int, role string) user {
		if age <= 0{
			age = 18
		}
		return user {
			name:name,
			age:age,
			role:role,
		}
	}
	jamal := newUser("jamal",-25,"student")
	fmt.Println(jamal)






}
