package main

import "fmt"

// func sumTwo(a, b int) int {
// 	return a + b
// }

func add(numbers...int) int {
	total := 0
	for _, number := range numbers {
		total = total+ number
	}
	return total 
}
func greet(prefix string,mps ...string){
for _, mp := range mps {
		fmt.Println(prefix, mp)
	}
}

func main() {
	sum :=add(5, 10,20,85)
	fmt.Println(sum)
	mps := []string{"Jamal", "Kamal", "Khairul", "Milon", "Hero Alam"}
	greet("Welcome", mps...) 
}