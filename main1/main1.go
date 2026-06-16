package main

import "fmt"

func makeCoffee(kind string) string{
	coffee := fmt.Sprintf("%s Coffee!",kind)
	return coffee
}

func main(){
	myCoffee := makeCoffee("black")
	myCoffee2 := makeCoffee("cold")
	fmt.Println("I am having",myCoffee)
	fmt.Println("I am having",myCoffee2)
}