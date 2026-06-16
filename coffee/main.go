// package main
// import "fmt"
// func main() {
// 	sugar := 2

// 	makeCoffee := func() {
// 		coffee := "Cappuccino"
// 		sugar := 3 // modify
// 		fmt.Printf("Making %s with %d spoon of sugar \n", coffee, sugar)
// 		fmt.Println("Value of inner sugar", sugar)

// 	}

// 	makeCoffee()

// 	fmt.Println("Value of outer sugar", sugar)
// }

package main

import "fmt"

func makeCoffee(kind string)(coffee string,price int){
	price = 25
	coffee = fmt.Sprintf("%s coffee!",kind)
	return
}
func main(){
	myCoffee,myBill := makeCoffee("black")
	myCoffee2 , myBill2 := makeCoffee("Gold")

	fmt.Printf("I am having a %d$ %s \n",myBill,myCoffee)
	fmt.Printf("I am having a %d$ %s \n",myBill2,myCoffee2)
}