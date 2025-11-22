.PHONY: build up logs clean docker-build docker-up run-publisher run-edge run-webhook run-dashboard

build:
	go build -o bin/publisher ./cmd/publisher
	go build -o bin/edge ./cmd/edge
	go build -o bin/webhook-server ./cmd/webhook-server
	go build -o bin/dashboard ./cmd/dashboard

docker-build:
	docker-compose build

up:
	docker-compose up -d

docker-up:
	docker-compose up -d --build

logs:
	docker-compose logs -f

clean:
	docker-compose down --volumes --remove-orphans
	rm -rf bin

run-publisher:
	go run ./cmd/publisher

run-edge:
	go run ./cmd/edge

run-webhook:
	go run ./cmd/webhook-server

run-dashboard:
	go run ./cmd/dashboard
