.PHONY: build run test swagger docker-up docker-down

build:
		go build -o bin/server ./cmd/server

run: build
		./bin/server

test:
		go test ./... -v
	
swagger:
		swag init -g cmd/server/main.go -o docs

docker-up:
		docker-compose up --build -d

docker-down:
		docker-compose down

docker-logs:
		docker-compose logs -f app

db-init:
		docker-compose exec app ./scripts/init-database.sh

clean:
		docker-compose down -v
		rm -f bin/server

.PHONY: help
help:
		@echo "Avaliable commands:"
		@echo "  make build -Buld the app"
		@echo "  make run - Run the app"
		@echo "  make test - Run tests"
		@echo "  make swagger - Generate Swagger docs"
		@echo "  make docker-up - Start Docker containers"
		@echo "  make docker-down - Stop Docker containers"
		@echo "  make db-init - Init database"
