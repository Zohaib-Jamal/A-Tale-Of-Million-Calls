// server/metrics.go
package main

import (
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func startMetricsServer() {
	promauto.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "c1m_server_active_connections",
		Help: "Current number of active TCP connections",
	}, func() float64 { return float64(connections.Load()) })

	promauto.NewCounterFunc(prometheus.CounterOpts{
		Name: "c1m_server_accepted_total",
		Help: "Total TCP connections accepted",
	}, func() float64 { return float64(accepted.Load()) })

	promauto.NewCounterFunc(prometheus.CounterOpts{
		Name: "c1m_server_closed_total",
		Help: "Total TCP connections closed cleanly (EOF)",
	}, func() float64 { return float64(closed_connections.Load()) })

	promauto.NewCounterFunc(prometheus.CounterOpts{
		Name: "c1m_server_failed_total",
		Help: "Total TCP connections terminated with a read error",
	}, func() float64 { return float64(failed_connections.Load()) })

	http.Handle("/metrics", promhttp.Handler())
	log.Println("Metrics server listening on 127.0.0.1:2112/metrics")
	log.Fatal(http.ListenAndServe("127.0.0.1:2112", nil))
}
