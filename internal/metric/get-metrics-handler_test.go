package metric_test

// import (
// 	"net/http"
// 	"net/http/httptest"
// 	"testing"

// 	"github.com/gin-gonic/gin"
// 	"github.com/imroc/req/v3"
// 	"github.com/stretchr/testify/require"
// 	"github.com/yushafro/metrics-collection-service/internal/metric"
// 	"github.com/yushafro/metrics-collection-service/pkg/test"
// )

// func TestGetMetricsHandler(t *testing.T) {
// 	t.Parallel()

// 	type request test.Request[string]
// 	type response test.Response[string]

// 	tests := []test.Test[request, response]{
// 		{
// 			Name: "existing metrics",
// 			Args: request{
// 				Body: "/update/counter/ago/150",
// 			},
// 			Want: response{
// 				StatusCode: http.StatusOK,
// 			},
// 		},
// 		{
// 			Name: "not found",
// 			Want: response{
// 				StatusCode: http.StatusNotFound,
// 			},
// 		},
// 	}

// 	for _, test := range tests {
// 		t.Run(test.Name, func(t *testing.T) {
// 			t.Parallel()

// 			router := gin.New()
// 			router.GET(metric.GetMetricsHandlerPattern, metric.GetMetricsHandler)
// 			router.POST(metric.GetUpdateMetricPattern(), metric.UpdateMetricHandler)
// 			server := httptest.NewServer(router)
// 			defer server.Close()

// 			client := req.C().DevMode()

// 			res := client.Post(server.URL + test.Args.Body).Do()
// 			require.NoError(t, res.Err)

// 			res = client.Get(server.URL).Do()
// 			require.NoError(t, res.Err)
// 			require.Equal(t, test.Want.Response, res.StatusCode)

// 			t.Log(res.String())
// 		})
// 	}
// }
