package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"service-status-api/internal/clients"
	"service-status-api/internal/models"
)

type GitHubUserReader interface {
	GetUser(requestContext context.Context, userName string) (models.GitHubUserResponse, error)
}

type GitHubHandler struct {
	GitHubClient GitHubUserReader
}

func (gitHubHandler GitHubHandler) GetUser(responseWriter http.ResponseWriter, request *http.Request) {
	// Reject unexpected methods.
	if request.Method != http.MethodGet {
		errorResponse := models.ErrorResponse{
			Error: "method not allowed",
		}
		writeJSON(responseWriter, http.StatusMethodNotAllowed, errorResponse)
		return
	}

	// Read user name from route.
	userName := strings.TrimPrefix(request.URL.Path, "/api/v1/github/")
	if userName == "" {
		errorResponse := models.ErrorResponse{
			Error: "user name is required",
		}
		writeJSON(responseWriter, http.StatusBadRequest, errorResponse)
		return
	}

	// Read user data from GitHub.
	gitHubUserResponse, gitHubUserError := gitHubHandler.GitHubClient.GetUser(request.Context(), userName)
	if gitHubUserError != nil {
		if errors.Is(gitHubUserError, clients.ErrGitHubUserNotFound) {
			errorResponse := models.ErrorResponse{
				Error: "github user not found",
			}
			writeJSON(responseWriter, http.StatusNotFound, errorResponse)
			return
		}

		errorResponse := models.ErrorResponse{
			Error: "failed to call external API",
		}
		writeJSON(responseWriter, http.StatusBadGateway, errorResponse)
		return
	}

	// Send success response.
	writeJSON(responseWriter, http.StatusOK, gitHubUserResponse)
}