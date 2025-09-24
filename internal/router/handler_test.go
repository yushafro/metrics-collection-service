package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yushafro/metrics-collection-service/internal/router"
	"github.com/yushafro/metrics-collection-service/pkg/httputils"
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

			mux := http.NewServeMux()
			mux.HandleFunc(router.GetMetricPattern(), router.UpdateMetricHandler)
			server := httptest.NewServer(mux)
			defer server.Close()

			res, err := http.DefaultClient.Post(server.URL+test.Args.Path, httputils.PlainText, nil)

			require.NoError(t, err)

			require.Equal(t, test.Want.StatusCode, res.StatusCode)

			err = res.Body.Close()
			require.NoError(t, err)
		})
	}
}
