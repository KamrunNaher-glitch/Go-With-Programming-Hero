package main

import (
	"fmt"
	"sync"
	"time"
)
var wg sync.WaitGroup

func main() {
	var start = time.Now()
	go uploadFile()
	go saveToDB()
	go sendEmail()

	time.Sleep(3 * time.Second)

	fmt.Println("all task completed")
	fmt.Println("time taken",time.Since(start))
}

func uploadFile(){
	fmt.Println("upload File....")
	time.Sleep(3 * time.Second)
	fmt.Println("File Upload done")
}

func saveToDB() {
	
	fmt.Println("saving to db...")
	time.Sleep(1 * time.Second)
	fmt.Println("saved to db!")

}
func sendEmail() {
	// defer wg.Done()
	fmt.Println("sending email...")
	time.Sleep(2 * time.Second)
	fmt.Println("email sent!")

	
}