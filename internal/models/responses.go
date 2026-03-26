package models

type HealthResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type GitHubUserAPIResponse struct {
	Login              string `json:"login"`
	Name               string `json:"name"`
	PublicRepositories int    `json:"public_repos"`
	Followers          int    `json:"followers"`
	Following          int    `json:"following"`
	ProfileURL         string `json:"html_url"`
}

type GitHubUserResponse struct {
	UserName              string `json:"user_name"`
	DisplayName           string `json:"display_name"`
	PublicRepositoryCount int    `json:"public_repository_count"`
	FollowerCount         int    `json:"follower_count"`
	FollowingCount        int    `json:"following_count"`
	ProfileURL            string `json:"profile_url"`
}