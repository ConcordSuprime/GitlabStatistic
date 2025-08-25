package main

import (
	"GitlabStatistic/config"
	"flag"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"log"
	"os"
	"os/exec"
)

const migrationsDir = "migrations"

var dbURL string

func main() {
	cfg := config.LoadConfig()
	dbURL = cfg.DB.DSN()

	action := flag.String("action", "up", "Действие: up | down | drop | create")
	name := flag.String("name", "", "Имя новой миграции (только для create)")
	steps := flag.Int("steps", 1, "Количество шагов для отката (только для down)")
	flag.Parse()

	switch *action {
	case "up":
		runUp()
	case "down":
		runDown(*steps)
	case "drop":
		runDrop()
	case "create":
		runCreate(*name)
	default:
		log.Fatal("Неизвестное действие")
	}
}

func runUp() {
	m, err := migrate.New("file://"+migrationsDir, dbURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}
	log.Println("✅ Миграции накатаны")
}

func runDown(steps int) {
	m, err := migrate.New("file://"+migrationsDir, dbURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := m.Steps(-steps); err != nil {
		log.Fatal(err)
	}
	log.Printf("⬅️ Откатано %d миграций\n", steps)
}

func runDrop() {
	m, err := migrate.New("file://"+migrationsDir, dbURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := m.Drop(); err != nil {
		log.Fatal(err)
	}
	log.Println("💥 Все миграции удалены")
}

func runCreate(name string) {
	if name == "" {
		log.Fatal("Укажите имя миграции через -name")
	}

	cmd := exec.Command("migrate", "create", "-ext", "sql", "-dir", migrationsDir, "-seq", name)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("📦 Создана новая миграция:", name)
}
