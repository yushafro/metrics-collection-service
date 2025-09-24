package agent

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/yushafro/metrics-collection-service/internal/config/env"
	"github.com/yushafro/metrics-collection-service/internal/metric"
	"github.com/yushafro/metrics-collection-service/pkg/httputils"
)

func sendMetricsRequest(metrics *metric.MetricStats) error {
	baseURL := env.URL()
	baseURL, _ = url.JoinPath(baseURL, "update")

	m := metric.MapMetrics(metrics)
	for m, value := range m {
		metricURL := ""

		switch v := value.(type) {
		case metric.Counter:
			metricURL, _ = url.JoinPath(baseURL, metric.CounterRequest, m, fmt.Sprint(v))
		case metric.Gauge:
			metricURL, _ = url.JoinPath(baseURL, metric.GaugeRequest, m, fmt.Sprint(v))
		default:
			slog.Error("agent_request: unknown metric type")
		}

		http.Post(metricURL, httputils.PlainText, nil)
	}

	return nil
}
