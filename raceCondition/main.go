package main

import (
	"fmt"
	"sync"
)

var wg sync.WaitGroup
var counter int 

func main(){
	for range 1000{
		wg.Go(increment)
	}
	wg.Wait()
	fmt.Println("Counter Value is",counter)
}
func increment(){
	counter = counter +1
}