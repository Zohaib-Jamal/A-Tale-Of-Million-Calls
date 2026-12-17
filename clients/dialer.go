package main

import (
	"fmt"
	"net"
	"time"
)

func createDialerPool(count int) []net.Dialer {

	pool := make([]net.Dialer, count)

	for i := 0; i < count; i++ {

		ip := net.ParseIP(fmt.Sprintf("127.0.0.%d", i+1))

		pool[i] = net.Dialer{
			LocalAddr: &net.TCPAddr{
				IP: ip,
			},
			Timeout:   60 * time.Second,
			KeepAlive: 60 * time.Second,
		}
	}

	return pool

}
