package metric_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yushafro/metrics-collection-service/internal/metric"
	"github.com/yushafro/metrics-collection-service/pkg/test"
)

func TestIsValidMetricType(t *testing.T) {
	t.Parallel()

	tests := []test.Test[string, bool]{
		{
			Name: "valid metric type",
			Args: "counter",
			Want: true,
		},
		{
			Name: "invalid metric type",
			Args: "cost",
			Want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()
			got := metric.IsValidMetricType(tt.Args)

			require.Equal(t, tt.Want, got)
		})
	}
}
