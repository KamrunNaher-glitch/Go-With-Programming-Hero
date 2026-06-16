package main

import "fmt"

type Animal interface {
	speak()
}

type Dog struct{}
type Cat struct{}
type Human struct {
	name string
}

func (c Cat) speak() {
	fmt.Println("Meawooo")
}

func (h Human) speak(){
	fmt.Println("My Name is",h.name)
}
func makeSound (a Animal){
	a.speak()
}
func main() {
	
	Billi :=Cat{}

	makeSound(Billi)
	
}