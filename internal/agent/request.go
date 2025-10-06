package agent

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/imroc/req/v3"
	"github.com/yushafro/metrics-collection-service/internal/env"
	"github.com/yushafro/metrics-collection-service/internal/metric"
)

var (
	errUnknownMetricType = errors.New("internal/agent/request: unknown metric type")
	errRequest           = errors.New("internal/agent/request: bad request")
)

func sendMetricsRequest(metrics *metric.MetricStats) error {
	baseURL := env.URL()
	baseURL, _ = url.JoinPath(baseURL, "update")

	mapMetrics := metric.MapRuntimeMetrics(metrics)
	for name, value := range mapMetrics {
		var metricURL string

		switch v := value.(type) {
		case metric.Counter:
			metricURL, _ = url.JoinPath(baseURL, metric.CounterRequest, name, fmt.Sprint(v))
		case metric.Gauge:
			metricURL, _ = url.JoinPath(baseURL, metric.GaugeRequest, name, fmt.Sprint(v))
		default:
			return errUnknownMetricType
		}

		_, err := req.Post(metricURL)
		if err != nil {
			return errRequest
		}
	}

	return nil
}
