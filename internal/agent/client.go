package agent

import (
	"log/slog"
	"math/rand"
	"runtime"
	"time"

	"github.com/yushafro/metrics-collection-service/internal/metric"
)

const (
	PollInterval        = 2 * time.Second
	ReportInterval      = 10 * time.Second
	randomValueInterval = 100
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
			RandomValue:    metric.Gauge(rand.Intn(randomValueInterval)), //nolint:gosec
			RuntimeMetrics: rMem,
		}
	}
}

func sendMetrics(metrics <-chan metric.MetricStats) {
	for m := range metrics {
		err := sendMetricsRequest(&m)
		if err != nil {
			slog.Error(err.Error())
		}
	}
}
