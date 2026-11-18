package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdaptersEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/adapters", nil)
	response := httptest.NewRecorder()
	(&Server{}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, response.Body.String())
	}
}

func TestPingRejectsInvalidIP(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/ping", strings.NewReader(`{"ip":"127.0.0.1;id"}`))
	request.Header.Set("content-type", "application/json")
	response := httptest.NewRecorder()
	(&Server{}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"success":false`) {
		t.Fatalf("unexpected response %d: %s", response.Code, response.Body.String())
	}
}

func TestPingOnceRejectsInvalidIP(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/ping-once", strings.NewReader(`{"ip":"127.0.0.1;id"}`))
	response := httptest.NewRecorder()
	(&Server{}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"success":false`) {
		t.Fatalf("unexpected response %d: %s", response.Code, response.Body.String())
	}
}

func TestPingStreamRejectsInvalidIP(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/ping-stream?ip=127.0.0.1%3Bid", nil)
	response := httptest.NewRecorder()
	(&Server{}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unexpected response %d: %s", response.Code, response.Body.String())
	}
}
