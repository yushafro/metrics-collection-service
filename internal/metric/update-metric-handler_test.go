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

func TestUpdateMetricHandler(t *testing.T) {
	t.Parallel()

	type request test.Request[any]
	type response test.Response[any]

	tests := []test.Test[request, response]{
		{
			Name: "valid metric request",
			Args: request{
				Method: http.MethodPost,
				Path:   "/update/counter/Alloc/57",
			},
			Want: response{
				StatusCode: http.StatusOK,
			},
		},
		{
			Name: "invalid metric type",
			Args: request{
				Method: http.MethodPost,
				Path:   "/update/cost/Alloc/57",
			},
			Want: response{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			Name: "invalid metric value",
			Args: request{
				Method: http.MethodPost,
				Path:   "/update/gauge/Alloc/dsf",
			},
			Want: response{
				StatusCode: http.StatusBadRequest,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			t.Parallel()

			ginRouter := gin.New()
			ginRouter.POST(metric.GetUpdateMetricPattern(), metric.UpdateMetricHandler)
			server := httptest.NewServer(ginRouter)
			defer server.Close()

			res := req.DevMode().Post(server.URL + test.Args.Path).Do()

			require.NoError(t, res.Err)
			require.Equal(t, test.Want.StatusCode, res.StatusCode)
		})
	}
}
