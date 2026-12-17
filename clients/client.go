package main

import (
	"flag"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	target := flag.Int("n", 1, "Number of connections to open")

	flag.Parse()

	var connections atomic.Int64
	var failed atomic.Int64

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < *target; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			conn, err := net.DialTimeout("tcp", "localhost:8080", 5*time.Second)
			if err != nil {
				log.Println("ERROR: ", err)
				failed.Add(1)
				return
			}
			connections.Add(1)
			_ = conn
		}()
	}

	wg.Wait()
	log.Println("Total successful connections opened: ", connections.Load())
	log.Println("Total failed connections opened: ", failed.Load())
	log.Println("Total time taken: ", time.Since(start))

	select {}
}
