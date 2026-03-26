package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"service-status-api/internal/models"
)

func TestHealthHandler(t *testing.T) {
	// Build request and recorder.
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()

	// Run handler.
	HealthHandler(responseRecorder, request)

	// Check status code.
	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, responseRecorder.Code)
	}

	// Decode response body.
	var healthResponse models.HealthResponse
	decodeError := json.NewDecoder(responseRecorder.Body).Decode(&healthResponse)
	if decodeError != nil {
		t.Fatalf("failed to decode response body: %v", decodeError)
	}

	// Check response body.
	if healthResponse.Status != "ok" {
		t.Fatalf("expected status ok, got %s", healthResponse.Status)
	}
}

func TestHealthHandlerMethodNotAllowed(t *testing.T) {
	// Build request and recorder.
	request := httptest.NewRequest(http.MethodPost, "/health", nil)
	responseRecorder := httptest.NewRecorder()

	// Run handler.
	HealthHandler(responseRecorder, request)

	// Check status code.
	if responseRecorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status code %d, got %d", http.StatusMethodNotAllowed, responseRecorder.Code)
	}

	// Decode response body.
	var errorResponse models.ErrorResponse
	decodeError := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse)
	if decodeError != nil {
		t.Fatalf("failed to decode response body: %v", decodeError)
	}

	// Check response body.
	if errorResponse.Error != "method not allowed" {
		t.Fatalf("expected error message %q, got %q", "method not allowed", errorResponse.Error)
	}
}