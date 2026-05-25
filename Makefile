.PHONY: test test-v build run docker-up docker-down lint clean

# запуск всех тестов
test:
	docker run --rm -v "$(PWD):/app" -w /app golang:1.25 sh -lc '/usr/local/go/bin/go test ./... -count=1'

# тесты с подробным выводом
test-v:
	docker run --rm -v "$(PWD):/app" -w /app golang:1.25 sh -lc '/usr/local/go/bin/go test ./... -v -count=1'

# тесты с покрытием
test-cover:
	docker run --rm -v "$(PWD):/app" -w /app golang:1.25 sh -lc '/usr/local/go/bin/go test ./... -coverprofile=coverage.out && /usr/local/go/bin/go tool cover -func=coverage.out'

# собрать бинарь
build:
	go build -o bin/quickslot ./cmd/app

build-notification:
	go build -o bin/notification-service ./cmd/notification

# запустить локально
run:
	go run ./cmd/app

run-notification:
	go run ./cmd/notification

# docker
docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

# линтер
lint:
	golangci-lint run ./...

# очистка
clean:
	rm -rf bin/ coverage.out
