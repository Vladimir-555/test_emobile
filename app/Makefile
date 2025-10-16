# Параметры
BINARY_NAME=server
DOCKER_IMAGE=emobile-app

# Сборка Go
build:
	go build -o $(BINARY_NAME) .

# Тесты
test:
	go test -v ./...

# Очистка
clean:
	rm -f $(BINARY_NAME)

# Docker-сборка и запуск
docker:
	docker-compose up --build

# Swagger (если используешь swaggo)
swagger:
	swag init -g main.go -o docs

# Проверка форматирования
fmt:
	go fmt ./...

# Проверка зависимостей
deps:
	go mod tidy

# Полная сборка
all: clean deps fmt build test
