package metric

type (
	Counter int64
	Gauge   float64
)

const (
	CounterRequest = "counter"
	GaugeRequest   = "gauge"
)

func IsValidMetricType(metric string) bool {
	switch metric {
	case CounterRequest, GaugeRequest:
		return true
	default:
		return false
	}
}
