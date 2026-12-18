package main

import (
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func startMetricsServer() {
	promauto.NewCounterFunc(prometheus.CounterOpts{
		Name: "c1m_client_connected_total",
		Help: "Total TCP connections successfully established by the client",
	}, func() float64 { return float64(connections.Load()) })

	promauto.NewCounterFunc(prometheus.CounterOpts{
		Name: "c1m_client_failed_total",
		Help: "Total TCP connection attempts that failed",
	}, func() float64 { return float64(failed.Load()) })

	http.Handle("/metrics", promhttp.Handler())
	log.Println("Client metrics listening on 127.0.0.1:2113/metrics")
	log.Fatal(http.ListenAndServe("127.0.0.1:2113", nil))
}
