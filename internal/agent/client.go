package agent

import (
	"math/rand"
	"runtime"
	"time"

	"github.com/yushafro/metrics-collection-service/internal/metric"
)

const (
	PollInterval   = 2 * time.Second
	ReportInterval = 10 * time.Second
)

func InitClient() {
	metrics := make(chan metric.MetricStats)

	go updateMetrics(metrics)
	go sendMetrics(metrics)
}

func updateMetrics(metrics chan<- metric.MetricStats) {
	ticker := time.NewTicker(ReportInterval)
	defer ticker.Stop()
	defer close(metrics)

	var pollCount metric.Counter = 0
	var rMem runtime.MemStats

	for range ticker.C {
		pollCount++
		runtime.ReadMemStats(&rMem)

		metrics <- metric.MetricStats{
			PollCount:      pollCount,
			RandomValue:    metric.Gauge(rand.Intn(100)),
			RuntimeMetrics: rMem,
		}
	}
}

func sendMetrics(metrics <-chan metric.MetricStats) {
	for m := range metrics {
		sendMetricsRequest(&m)
	}
}
