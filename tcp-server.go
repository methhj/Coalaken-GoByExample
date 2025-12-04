package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":8999")
	if err != nil {
		log.Fatalf("Error listening: %v", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v\n", err)
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Error reading: %v\n", err)
	}
	response := fmt.Sprintf("ACK: %v\n", strings.ToUpper(strings.TrimSpace(message)))
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Printf("Server write error: %v\n", err)
	}
}
