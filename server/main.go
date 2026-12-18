package main

import (
	"errors"
	"io"
	"log"
	"net"
	"sync/atomic"
	"time"
)

var connections atomic.Int64
var failed_connections atomic.Int64
var accepted atomic.Int64
var closed_connections atomic.Int64

func main() {

	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	go startMetricsServer()

	log.Println("TCP SERVER LISTENING ON PORT 8080!!!")

	go func() {
		for range time.Tick(time.Second) {
			log.Printf("accepted=%d active=%d", accepted.Load(), connections.Load())
		}
	}()

	for {
		conn, err := listener.Accept()

		if err != nil {
			log.Println("ERROR: ", err)
			continue
		}

		accepted.Add(1)
		connections.Add(1)

		//log.Printf("Connection opened: %d, Address: %s, Any Failed: %d", connections.Load(), conn.RemoteAddr(), failed_connections.Load())

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer func() {
		//log.Printf("Handler Exiting: %s", conn.RemoteAddr())
		conn.Close()
		connections.Add(-1)
		//fmt.Println("Connection Closed. Active: ", connections.Load())
	}()

	buffer := make([]byte, 1)

	for {
		_, err := conn.Read(buffer)

		if err != nil {
			if errors.Is(err, io.EOF) {
				closed_connections.Add(1)
			} else {
				failed_connections.Add(1)
			}

			return
		}
	}
}
