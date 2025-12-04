package main

import "fmt"

func ping[E any](pings chan<- E, v E) {
	pings <- v
}

func pong[E any](pings <-chan E, pongs chan<- E) {
	msg := <-pings
	pongs <- msg
}

func main() {
	pings := make(chan string, 1)
	pongs := make(chan string, 1)

	ping(pings, "hello")
	pong(pings, pongs)

	fmt.Println(<-pongs)
}
