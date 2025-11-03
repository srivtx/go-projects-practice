package main

import (
	"fmt"
)

func worker(done chan bool) {
	fmt.Println("working")
	done <- true
}

func main2() {
	done := make(chan bool)
	go worker(done)
	result := <-done
	fmt.Println("recieved :", result)
}
