package metric_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/imroc/req/v3"
	"github.com/stretchr/testify/require"
	"github.com/yushafro/metrics-collection-service/internal/metric"
	"github.com/yushafro/metrics-collection-service/pkg/test"
)

func TestGetMetricHandler(t *testing.T) {
	t.Parallel()

	type request test.Request[string]
	type response test.Response[string]

	tests := []test.Test[request, response]{
		{
			Name: "existing metric",
			Args: request{
				Path: "/value/counter/Ito",
				Body: "/update/counter/Ito/500",
			},
			Want: response{
				StatusCode: http.StatusOK,
				Response:   "500.00",
			},
		},
		{
			Name: "not existing metric",
			Args: request{
				Path: "/value/counter/no",
				Body: "/update/counter/Ito/500",
			},
			Want: response{
				StatusCode: http.StatusNotFound,
			},
		},
		{
			Name: "invalid metric type",
			Args: request{
				Path: "/value/cou/Ito",
				Body: "/update/counter/Ito/500",
			},
			Want: response{
				StatusCode: http.StatusBadRequest,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			t.Parallel()

			router := gin.New()
			router.GET(metric.GetGetMetricPattern(), metric.GetMetricHandler)
			router.POST(metric.GetUpdateMetricPattern(), metric.UpdateMetricHandler)
			server := httptest.NewServer(router)
			defer server.Close()

			client := req.C().DevMode()

			res := client.Post(server.URL + test.Args.Body).Do()
			require.NoError(t, res.Err)

			res = client.Get(server.URL + test.Args.Path).Do()
			require.NoError(t, res.Err)

			require.Equal(t, test.Want.StatusCode, res.StatusCode)
			require.Equal(t, test.Want.Response, res.String())
		})
	}
}
