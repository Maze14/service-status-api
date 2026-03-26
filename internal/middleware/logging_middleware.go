package middleware

import (
	"log"
	"net/http"
	"time"
)

type LoggingResponseWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (loggingResponseWriter *LoggingResponseWriter) WriteHeader(statusCode int) {
	// Save status code for logs.
	loggingResponseWriter.StatusCode = statusCode

	// Write real status code.
	loggingResponseWriter.ResponseWriter.WriteHeader(statusCode)
}

func NewLoggingMiddleware(nextHandler http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		// Save request start time.
		startTime := time.Now()

		// Wrap response writer.
		loggingResponseWriter := &LoggingResponseWriter{
			ResponseWriter: responseWriter,
			StatusCode:     http.StatusOK,
		}

		// Run next handler.
		nextHandler.ServeHTTP(loggingResponseWriter, request)

		// Measure request duration.
		requestDuration := time.Since(startTime)

		// Write request log.
		log.Printf(
			"method=%s path=%s status=%d duration=%s",
			request.Method,
			request.URL.Path,
			loggingResponseWriter.StatusCode,
			requestDuration,
		)
	})
}