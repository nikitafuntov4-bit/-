test:
	go test ./... -cover

run:
	go run ./cmd/server

tidy:
	go mod tidy

build:
	docker build -t bookinghub:local .

up:
	docker compose up --build
