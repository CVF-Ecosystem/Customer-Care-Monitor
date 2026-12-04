package api_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
)

func TestR162DemoResetCORS(t *testing.T) {
	router := api.SetupRouter(&config.Config{Env: "test", RateLimitPerIP: 1000})
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/tenants/synthetic/demo/reset", nil)
	request.Header.Set("Origin", "https://demo.example.invalid")
	request.Header.Set("Access-Control-Request-Method", http.MethodDelete)
	request.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type, If-Match")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != request.Header.Get("Origin") {
		t.Fatal("demo DELETE preflight rejected the allowed origin")
	}
	headers := strings.Split(strings.ToLower(response.Header().Get("Access-Control-Allow-Headers")), ",")
	for i, header := range headers {
		headers[i] = strings.TrimSpace(header)
	}
	for _, header := range []string{"authorization", "content-type", "if-match"} {
		if !slices.Contains(headers, header) {
			t.Errorf("missing CORS request header %s", header)
		}
	}
	if !strings.Contains(response.Header().Get("Access-Control-Allow-Methods"), "DELETE") {
		t.Error("demo reset preflight does not allow DELETE")
	}
}
