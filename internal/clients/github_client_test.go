package clients

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"service-status-api/internal/models"
)

func TestGitHubClientGetUser(t *testing.T) {
	testCases := []struct {
		Name                    string
		ResponseStatusCode      int
		ResponseBody            string
		ExpectedResponse        models.GitHubUserResponse
		ExpectedError           error
		ExpectedErrorMessage    string
	}{
		{
			Name:               "returns mapped user for valid response",
			ResponseStatusCode: http.StatusOK,
			ResponseBody: `{
				"login": "octocat",
				"name": "The Octocat",
				"public_repos": 8,
				"followers": 100,
				"following": 5,
				"html_url": "https://github.com/octocat"
			}`,
			ExpectedResponse: models.GitHubUserResponse{
				UserName:              "octocat",
				DisplayName:           "The Octocat",
				PublicRepositoryCount: 8,
				FollowerCount:         100,
				FollowingCount:        5,
				ProfileURL:            "https://github.com/octocat",
			},
		},
		{
			Name:               "falls back to login when name is empty",
			ResponseStatusCode: http.StatusOK,
			ResponseBody: `{
				"login": "user1",
				"name": "",
				"public_repos": 1,
				"followers": 5,
				"following": 0,
				"html_url": "https://github.com/user1"
			}`,
			ExpectedResponse: models.GitHubUserResponse{
				UserName:              "user1",
				DisplayName:           "user1",
				PublicRepositoryCount: 1,
				FollowerCount:         5,
				FollowingCount:        0,
				ProfileURL:            "https://github.com/user1",
			},
		},
		{
			Name:               "returns not found error for 404 response",
			ResponseStatusCode: http.StatusNotFound,
			ResponseBody:       `{"message":"Not Found"}`,
			ExpectedError:      ErrGitHubUserNotFound,
		},
		{
			Name:                 "returns error for unexpected status",
			ResponseStatusCode:   http.StatusInternalServerError,
			ResponseBody:         `{"message":"Internal Server Error"}`,
			ExpectedErrorMessage: "external API returned an unexpected status",
		},
		{
			Name:                 "returns error for invalid json",
			ResponseStatusCode:   http.StatusOK,
			ResponseBody:         `{"login":`,
			ExpectedErrorMessage: "unexpected EOF",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			// Create fake upstream server.
			testServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
				// Return fake response body.
				responseWriter.Header().Set("Content-Type", "application/json")
				responseWriter.WriteHeader(testCase.ResponseStatusCode)
				_, writeError := responseWriter.Write([]byte(testCase.ResponseBody))
				if writeError != nil {
					t.Fatalf("failed to write fake response body: %v", writeError)
				}
			}))
			defer testServer.Close()

			// Create client under test.
			gitHubClient := GitHubClient{
				HTTPClient:       testServer.Client(),
				GitHubAPIBaseURL: testServer.URL,
			}

			// Call client method.
			actualResponse, actualError := gitHubClient.GetUser(context.Background(), "octocat")

			// Check expected error.
			if testCase.ExpectedError != nil {
				if !errors.Is(actualError, testCase.ExpectedError) {
					t.Fatalf("expected error %v, got %v", testCase.ExpectedError, actualError)
				}
				return
			}

			// Check expected error message.
			if testCase.ExpectedErrorMessage != "" {
				if actualError == nil {
					t.Fatalf("expected error message %q, got nil", testCase.ExpectedErrorMessage)
				}

				if actualError.Error() != testCase.ExpectedErrorMessage {
					t.Fatalf("expected error message %q, got %q", testCase.ExpectedErrorMessage, actualError.Error())
				}
				return
			}

			// Check unexpected error.
			if actualError != nil {
				t.Fatalf("expected nil error, got %v", actualError)
			}

			// Check response fields.
			if actualResponse.UserName != testCase.ExpectedResponse.UserName {
				t.Fatalf("expected user name %q, got %q", testCase.ExpectedResponse.UserName, actualResponse.UserName)
			}

			if actualResponse.DisplayName != testCase.ExpectedResponse.DisplayName {
				t.Fatalf("expected display name %q, got %q", testCase.ExpectedResponse.DisplayName, actualResponse.DisplayName)
			}

			if actualResponse.PublicRepositoryCount != testCase.ExpectedResponse.PublicRepositoryCount {
				t.Fatalf(
					"expected public repository count %d, got %d",
					testCase.ExpectedResponse.PublicRepositoryCount,
					actualResponse.PublicRepositoryCount,
				)
			}

			if actualResponse.FollowerCount != testCase.ExpectedResponse.FollowerCount {
				t.Fatalf("expected follower count %d, got %d", testCase.ExpectedResponse.FollowerCount, actualResponse.FollowerCount)
			}

			if actualResponse.FollowingCount != testCase.ExpectedResponse.FollowingCount {
				t.Fatalf("expected following count %d, got %d", testCase.ExpectedResponse.FollowingCount, actualResponse.FollowingCount)
			}

			if actualResponse.ProfileURL != testCase.ExpectedResponse.ProfileURL {
				t.Fatalf("expected profile URL %q, got %q", testCase.ExpectedResponse.ProfileURL, actualResponse.ProfileURL)
			}
		})
	}
}