package config

type GitLabConfig struct {
	URL   string
	Token string
}

func LoadGitLabConfig() *GitLabConfig {
	return &GitLabConfig{
		URL:   getEnv("GITLAB_URL", "https://gitlab.com/api/v4"),
		Token: getEnv("GITLAB_TOKEN", ""),
	}
}
