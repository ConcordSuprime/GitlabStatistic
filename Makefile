# ------------------------------
# MIGRATIONS
# ------------------------------

# создать новую миграцию: make migrate-create name=create_users_table
migrate-create:
	@migrate create -ext sql -dir ./migrations -seq $(name)

# накатить все миграции
migrate-up:
	@go run ./cmd/migrate/main.go -action up

# откатить одну миграцию
migrate-down:
	@go run ./cmd/migrate/main.go -action down

# дропнуть все миграции (осторожно!)
migrate-drop:
	@go run ./cmd/migrate/main.go -action drop

# ------------------------------
# APP
# ------------------------------

# запустить приложение
run:
	@go run ./cmd/app/main.go

# очистка модулей
tidy:
	@go mod tidy
