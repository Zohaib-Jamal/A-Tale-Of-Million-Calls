package main

import (
	"flag"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

var conns []net.Conn
var mu sync.Mutex
var connections atomic.Int64
var failed atomic.Int64

func main() {
	target := flag.Int("n", 1, "Number of connections to open")

	flag.Parse()

	var wg sync.WaitGroup

	start := time.Now()

	dialers := createDialerPool(20)

	go startMetricsServer()

	for i := 0; i < *target; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			dialer := &dialers[i%len(dialers)]
			conn, err := dialer.Dial("tcp", "127.0.0.1:8080")
			if err != nil {
				log.Println("ERROR: ", err)
				failed.Add(1)
				return
			}
			connections.Add(1)

			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}()
	}

	wg.Wait()
	log.Println("Total successful connections opened: ", connections.Load())
	log.Println("Total failed connections opened: ", failed.Load())
	log.Println("Total time taken: ", time.Since(start))

	select {}
}
