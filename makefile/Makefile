.PHONY: run build migrate migrate-down docker-up docker-down

run:
	go run main.go

build:
	go build -o plant-care-backend main.go

migrate:
	go run migrate/migrate.go

migrate-down:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/plant_care_db?sslmode=disable" down 1

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

test:
	go test ./...