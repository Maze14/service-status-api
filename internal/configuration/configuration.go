package configuration

import (
	"os"
	"strconv"
)

type ApplicationConfiguration struct {
	ServerPort            string
	RequestTimeoutSeconds int
	GitHubAPIBaseURL      string
}

func LoadApplicationConfiguration() ApplicationConfiguration {
	// Read server port.
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	// Read request timeout.
	requestTimeoutSeconds := 5
	requestTimeoutValue := os.Getenv("REQUEST_TIMEOUT_SECONDS")
	if requestTimeoutValue != "" {
		parsedTimeoutValue, parsedTimeoutError := strconv.Atoi(requestTimeoutValue)
		if parsedTimeoutError == nil {
			requestTimeoutSeconds = parsedTimeoutValue
		}
	}

	// Read GitHub API base URL.
	gitHubAPIBaseURL := os.Getenv("GITHUB_API_BASE_URL")
	if gitHubAPIBaseURL == "" {
		gitHubAPIBaseURL = "https://api.github.com"
	}

	return ApplicationConfiguration{
		ServerPort:            serverPort,
		RequestTimeoutSeconds: requestTimeoutSeconds,
		GitHubAPIBaseURL:      gitHubAPIBaseURL,
	}
}