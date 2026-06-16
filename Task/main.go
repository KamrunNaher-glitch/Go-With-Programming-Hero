package main

import (
	"fmt"
	
)

func main() {
	displayMenu := func() {
		fmt.Println("Welcome to grade Calculator")
		fmt.Println("1) calculateGrade")
		fmt.Println("2) Check pass/fail status")
		fmt.Println("3) Exit the Program")
		fmt.Print("Choose an Option:")
	}
	var choice int 
	var score int 
	running :=true 
	for running {
		displayMenu()
		fmt.Scan(&choice)

	switch choice {
	case 1: 
	fmt.Print("Enter a Score (0-100):")
	fmt.Scan(&score)
	 result := calculateGrade(score)
	 if result == "Invalid score"{
		fmt.Println("Choose A Valid Number from 0-100")
	 }
	 fmt.Println("You Got",result )

	case 2 :
		fmt.Println("Check pass fail")
	case 3 :
		fmt.Println("exiting program")
		running = false 	
	default:
	}
}
}

func calculateGrade(score int) string {
	if score >= 90 && score <= 100 {
		return "A"
	} else if score >= 80 && score <= 89 {
		return "B"
	} else if score >= 70 && score <= 79 {
		return "C"
	} else if score >= 60 && score <= 69 {
		return "D"
	} else if score >= 0 && score < 60 {
		return "F"
	} else {
		return "Invalid score"
	}
}

func checkPassFail(score int) string {
	switch {
	case score >= 60 && score <= 100:
		return "Pass"
	case score >= 0 && score < 60:
		return "Fail"
	default:
		return "Invalid score"
	}
}