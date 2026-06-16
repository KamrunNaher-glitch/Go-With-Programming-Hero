package main

import "fmt"

func makeCoffee(kind string ,isSugar bool){
	fmt.Printf("Making %s Coffee ....\n",kind)
	fmt.Println("Sugar Added:", isSugar)
}


func main () {
	// fmt.Println("hello keya")
	// var name string 
	// name = "Amayra"
	// fmt.Println(name)

	// var x,y  string = "keya", "jui"
	// fmt.Println(x,y)

	// var name string = "next level "
	// fmt.Printf("My course name is %s",name)

	makeCoffee("black",true)
	makeCoffee("cold",false)




}