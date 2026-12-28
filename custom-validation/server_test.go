package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBookable(t *testing.T) {
	router := setupRouter()
	day := func(offset int) string {
		return time.Now().AddDate(0, 0, offset).Format(time.DateOnly)
	}

	tests := []struct {
		name   string
		query  string
		status int
		body   string
	}{
		{
			"valid", "check_in=" + day(2) + "&check_out=" + day(3),
			http.StatusOK, `{"message":"Booking dates are valid!"}`,
		},
		{
			"missing check_out", "check_in=" + day(2),
			http.StatusBadRequest, `{"errors":{"check_out":"this field is required"}}`,
		},
		{
			"check_in in the past", "check_in=" + day(-2) + "&check_out=" + day(3),
			http.StatusBadRequest, `{"errors":{"check_in":"must be a future date"}}`,
		},
		{
			"check_out before check_in",
			"check_in=" + day(3) + "&check_out=" + day(2),
			http.StatusBadRequest,
			`{"errors":{"check_out":"must be later than the check-in date"}}`,
		},
		{
			"malformed date", "check_in=tomorrow&check_out=" + day(3),
			http.StatusBadRequest, `{"error":"invalid request parameters"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodGet,
				"/bookable?"+tt.query,
				nil,
			)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			require.Equal(t, tt.status, resp.Code)
			require.JSONEq(t, tt.body, resp.Body.String())
		})
	}
}
