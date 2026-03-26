package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"service-status-api/internal/clients"
	"service-status-api/internal/configuration"
	"service-status-api/internal/handlers"
	"service-status-api/internal/middleware"
	"syscall"
	"time"
)

func main() {
	// Load configuration values.
	applicationConfiguration := configuration.LoadApplicationConfiguration()

	// Build request timeout.
	requestTimeoutDuration := time.Duration(applicationConfiguration.RequestTimeoutSeconds) * time.Second

	// Create external API client.
	externalAPIClient := &http.Client{
		Timeout: requestTimeoutDuration,
	}

	// Create GitHub client.
	gitHubClient := clients.GitHubClient{
		HTTPClient:       externalAPIClient,
		GitHubAPIBaseURL: applicationConfiguration.GitHubAPIBaseURL,
	}

	// Create GitHub handler.
	gitHubHandler := handlers.GitHubHandler{
		GitHubClient: gitHubClient,
	}

	// Create request router.
	requestRouter := http.NewServeMux()

	// Register routes.
	requestRouter.HandleFunc("/health", handlers.HealthHandler)
	requestRouter.HandleFunc("/api/v1/github/", gitHubHandler.GetUser)

	// Wrap router with logging middleware.
	loggedRouter := middleware.NewLoggingMiddleware(requestRouter)

	// Build server address.
	serverAddress := ":" + applicationConfiguration.ServerPort

	// Build HTTP server.
	httpServer := &http.Server{
		Addr:              serverAddress,
		Handler:           loggedRouter,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Start server in background.
	go func() {
		log.Printf("server started on %s", serverAddress)

		serverError := httpServer.ListenAndServe()
		if serverError != nil && serverError != http.ErrServerClosed {
			log.Fatal(serverError)
		}
	}()

	// Listen for stop signals.
	stopSignalChannel := make(chan os.Signal, 1)
	signal.Notify(stopSignalChannel, os.Interrupt, syscall.SIGTERM)

	// Wait for a stop signal.
	receivedSignal := <-stopSignalChannel
	log.Printf("received signal: %s", receivedSignal.String())

	// Create shutdown timeout.
	shutdownContext, shutdownCancelFunction := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancelFunction()

	// Stop the server cleanly.
	shutdownError := httpServer.Shutdown(shutdownContext)
	if shutdownError != nil {
		log.Fatal(shutdownError)
	}

	log.Println("server stopped")
}