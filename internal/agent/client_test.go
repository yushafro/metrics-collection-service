package agent_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yushafro/metrics-collection-service/internal/agent"
	"github.com/yushafro/metrics-collection-service/internal/metric"
)

func TestInitClient(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)

		paths := strings.Split(r.URL.Path, "/")[1:]
		assert.Len(t, paths, 4)
		assert.Equal(t, "update", paths[0])

		assert.True(t, metric.IsValidMetricType(paths[1]))

		_, err := strconv.ParseFloat(paths[3], 64)
		assert.NoError(t, err)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	t.Setenv("URL", server.URL)

	agent.InitClient()
	time.Sleep(agent.ReportInterval)
}
