package main

import (
	"fmt"
	"time"
)

func worker(done chan bool) {
	fmt.Print("working...")
	time.Sleep(time.Second)
	fmt.Print("done")
	done <- true
}

func main() {
	doneChan := make(chan bool)
	go worker(doneChan)

	<-doneChan
	fmt.Println("All done")
}
