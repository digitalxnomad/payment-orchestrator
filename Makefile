.PHONY: help run build test clean docker-build docker-run

help:
	@echo "Payment Orchestrator - Available commands:"
	@echo "  make run          - Run the application"
	@echo "  make build        - Build the binary"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run with Docker Compose"

run:
	go run main.go

build:
	go build -o payment-orchestrator .

test:
	go test ./... -v

clean:
	rm -f payment-orchestrator
	rm -f payment_orchestrator.db

docker-build:
	docker build -t payment-orchestrator:latest .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down
