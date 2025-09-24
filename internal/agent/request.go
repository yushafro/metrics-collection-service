package agent

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/yushafro/metrics-collection-service/internal/config/env"
	"github.com/yushafro/metrics-collection-service/internal/metric"
)

var (
	errUnknownMetricType = errors.New("internal/agent/request: unknown metric type")
	errRequest           = errors.New("internal/agent/request: bad request")
	errBodyClose         = errors.New("internal/agent/request: body close error")
)

func sendMetricsRequest(metrics *metric.MetricStats) error {
	baseURL := env.URL()
	baseURL, _ = url.JoinPath(baseURL, "update")

	mapMetrics := metric.MapMetrics(metrics)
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

		req, err := http.NewRequest(http.MethodPost, metricURL, nil)
		if err != nil {
			return errRequest
		}

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return errRequest
		}

		err = res.Body.Close()
		if err != nil {
			return errBodyClose
		}
	}

	return nil
}
