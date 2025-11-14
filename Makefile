.PHONY: migrate-up migrate-down migrate-create migrate-status db-reset build up down logs

# Docker команды
build:
	sudo docker compose build

up:
	sudo docker compose up -d

down:
	sudo docker compose down --volumes --remove-orphans

logs:
	sudo docker compose logs -f app

# Миграции
migrate-up:
	sudo docker compose run migrate

migrate-down:
	sudo docker compose run migrate -path=/migrations -database=postgres://user:password@postgres:5432/denet_task?sslmode=disable down 1

migrate-create:
	@read -p "Введите название миграции: " name; \
	sudo docker run --rm -v $(PWD)/db/migrations:/migrations migrate/migrate create -ext sql -dir /migrations $${name}

migrate-status:
	sudo docker compose run migrate -path=/migrations -database=postgres://user:password@postgres:5432/denet_task?sslmode=disable version

# Полная пересборка
db-reset:
	sudo docker compose down --volumes --remove-orphans
	sudo docker compose up -d

# Запуск в development режиме
dev:
	go run main.go