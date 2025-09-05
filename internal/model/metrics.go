package model

const (
	Counter = "counter"
	Gauge   = "gauge"
)

func IsCorrectMetricType(tp string) bool {
	return tp == Counter || tp == Gauge
}

type Metric struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"hash,omitempty"`
}

type MemStorage struct {
	Metrics []Metric
}
