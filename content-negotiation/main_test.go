package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContentNegotiation(t *testing.T) {
	router := setupRouter()

	tests := []struct {
		name        string
		path        string
		accept      string
		status      int
		contentType string
	}{
		{
			"custom type",
			"/users/2",
			"application/problem+json, application/json",
			http.StatusNotFound,
			mimeProblemJSON,
		},
		{"error as JSON", "/users/2", "application/json", http.StatusNotFound, "application/json"},
		{"error without Accept", "/users/2", "", http.StatusNotFound, mimeProblemJSON},
		{"unsupported error type", "/users/2", "image/png", http.StatusNotAcceptable, ""},
		{
			"built-in JSON",
			"/users/1",
			"application/json",
			http.StatusOK,
			"application/json; charset=utf-8",
		},
		{
			"built-in YAML",
			"/users/1",
			"application/x-yaml",
			http.StatusOK,
			"application/yaml; charset=utf-8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			if tt.accept != "" {
				req.Header.Set("Accept", tt.accept)
			}
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			require.Equal(t, tt.status, resp.Code)
			require.Equal(t, tt.contentType, resp.Header().Get("Content-Type"))
			if tt.status == http.StatusNotFound {
				require.JSONEq(t,
					`{"title":"Not Found","status":404,"detail":"user 2 does not exist"}`,
					resp.Body.String())
			}
		})
	}
}
