package database

import (
	"GitlabStatistic/config"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	// подключаем пакет конфигурации
)

var DB *gorm.DB

func Connect() {
	cfg := config.LoadConfig() // читаем конфиг из .env
	dsn := cfg.DB.DSN()        // формируем DSN

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к базе:", err)
	}

	DB = db
}
