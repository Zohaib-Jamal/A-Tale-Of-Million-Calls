package main

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
)

var connections atomic.Int64

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	log.Println("TCP SERVER LISTENING ON PORT 8080!!!")

	for {
		conn, err := listener.Accept()

		if err != nil {
			log.Println("ERROR: ", err)
			continue
		}

		connections.Add(1)

		log.Printf("Connection opened: %d, Address: %s", connections.Load(), conn.RemoteAddr())

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		connections.Add(-1)
		fmt.Println("Connection Closed. Active: ", connections.Load())
	}()

	buffer := make([]byte, 1)

	for {
		_, err := conn.Read(buffer)

		if err != nil {
			return
		}
	}
}
