package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	messages := make(chan string)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(time.Second)

		messages <- "ping"
		fmt.Println("go send ping")
		pong := <-messages
		fmt.Println("go got", pong)
	}()
	ping := <-messages
	fmt.Println("got", ping)
	messages <- "pong"
	fmt.Println("send pong")
	wg.Wait()
}
