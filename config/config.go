package config

import "github.com/joho/godotenv"

type AppConfig struct {
	DB     *DatabaseConfig
	GitLab *GitLabConfig
}

func LoadConfig() *AppConfig {
	_ = godotenv.Load() // загружаем .env

	return &AppConfig{
		DB:     LoadDatabaseConfig(),
		GitLab: LoadGitLabConfig(),
	}
}
