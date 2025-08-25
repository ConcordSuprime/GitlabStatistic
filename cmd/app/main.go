package main

import (
	"GitlabStatistic/internals/models"
	"GitlabStatistic/pkg/database"
	"fmt"
)

func main() {
	database.Connect()
	// Накатываем миграции
	user := models.User{Name: "Alice", Email: "alic22e@example.com"}
	result := database.DB.Create(&user)
	if result.Error != nil {
		panic(result.Error)
	}

	fmt.Println("Пользователь создан с ID:", user.ID)
}
