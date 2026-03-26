package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"service-status-api/internal/models"
)

func writeJSON(responseWriter http.ResponseWriter, statusCode int, responseBody any) {
	// Set JSON response type.
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)

	// Encode response body.
	encoderError := json.NewEncoder(responseWriter).Encode(responseBody)
	if encoderError != nil {
		log.Printf("failed to encode JSON response: %v", encoderError)
	}
}

func HealthHandler(responseWriter http.ResponseWriter, request *http.Request) {
	// Reject unexpected methods.
	if request.Method != http.MethodGet {
		errorResponse := models.ErrorResponse{
			Error: "method not allowed",
		}
		writeJSON(responseWriter, http.StatusMethodNotAllowed, errorResponse)
		return
	}

	// Build health response.
	healthResponse := models.HealthResponse{
		Status: "ok",
	}

	// Send success response.
	writeJSON(responseWriter, http.StatusOK, healthResponse)
}