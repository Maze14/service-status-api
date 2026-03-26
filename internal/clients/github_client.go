package clients

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"service-status-api/internal/models"
)

var ErrGitHubUserNotFound = errors.New("github user not found")

type GitHubClient struct {
	HTTPClient     *http.Client
	GitHubAPIBaseURL string
}

func (gitHubClient GitHubClient) GetUser(
	requestContext context.Context,
	userName string,
) (models.GitHubUserResponse, error) {
	// Build external request URL.
	externalRequestURL := gitHubClient.GitHubAPIBaseURL + "/users/" + userName

	// Create external request.
	externalRequest, externalRequestError := http.NewRequestWithContext(
		requestContext,
		http.MethodGet,
		externalRequestURL,
		nil,
	)
	if externalRequestError != nil {
		return models.GitHubUserResponse{}, externalRequestError
	}

	// Set request headers.
	externalRequest.Header.Set("Accept", "application/json")
	externalRequest.Header.Set("User-Agent", "service-status-api")

	// Send external request.
	externalResponse, externalResponseError := gitHubClient.HTTPClient.Do(externalRequest)
	if externalResponseError != nil {
		return models.GitHubUserResponse{}, externalResponseError
	}
	defer externalResponse.Body.Close()

	// Handle missing users.
	if externalResponse.StatusCode == http.StatusNotFound {
		return models.GitHubUserResponse{}, ErrGitHubUserNotFound
	}

	// Handle unexpected external errors.
	if externalResponse.StatusCode != http.StatusOK {
		return models.GitHubUserResponse{}, errors.New("external API returned an unexpected status")
	}

	// Decode external response body.
	var gitHubUserAPIResponse models.GitHubUserAPIResponse
	decoderError := json.NewDecoder(externalResponse.Body).Decode(&gitHubUserAPIResponse)
	if decoderError != nil {
		return models.GitHubUserResponse{}, decoderError
	}

	// Use login when name is missing.
	displayName := gitHubUserAPIResponse.Name
	if displayName == "" {
		displayName = gitHubUserAPIResponse.Login
	}

	// Build internal response body.
	gitHubUserResponse := models.GitHubUserResponse{
		UserName:              gitHubUserAPIResponse.Login,
		DisplayName:           displayName,
		PublicRepositoryCount: gitHubUserAPIResponse.PublicRepositories,
		FollowerCount:         gitHubUserAPIResponse.Followers,
		FollowingCount:        gitHubUserAPIResponse.Following,
		ProfileURL:            gitHubUserAPIResponse.ProfileURL,
	}

	return gitHubUserResponse, nil
}