package main

import (
	"GitlabStatistic/config"
	"GitlabStatistic/pkg/gitlab"
	"fmt"
	"github.com/k0kubun/pp"
	"log"
)

func main() {
	// Загружаем конфиг
	cfg := config.LoadConfig()

	// Создаем клиент GitLab с URL и токеном
	client := gitlab.NewGitLabClient(cfg.GitLab.URL, cfg.GitLab.Token)

	// Получаем всех пользователей
	users, err := client.GetUsers()
	if err != nil {
		log.Fatal(err)
	}

	// Выводим пользователей в консоль
	for _, user := range users {
		pp.Println(user)
	}

	fmt.Println("Users count:", len(users))
}
