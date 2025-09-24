package agent_test

import (
	"math/rand"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yushafro/metrics-collection-service/internal/agent"
	"github.com/yushafro/metrics-collection-service/internal/metric"
)

func TestInitClient(t *testing.T) {
	var rMem runtime.MemStats
	runtime.ReadMemStats(&rMem)
	m := metric.MapMetrics(&metric.MetricStats{
		PollCount:      1,
		RandomValue:    metric.Gauge(rand.Intn(100)),
		RuntimeMetrics: rMem,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)

		paths := strings.Split(r.URL.Path, "/")[1:]
		require.Len(t, paths, 4)
		require.Equal(t, "update", paths[0])

		require.True(t, metric.IsValidMetricType(paths[1]))

		_, ok := m[paths[2]]
		require.True(t, ok)

		_, err := strconv.ParseFloat(paths[3], 64)
		require.NoError(t, err)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	t.Setenv("URL", server.URL)

	agent.InitClient()
	time.Sleep(agent.ReportInterval)
}
