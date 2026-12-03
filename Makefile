.PHONY: dev worker test cover lint build clean starter

dev: ## Server in develop environment
	temporal server start-dev  --ui-port 8080 --db-filename phama.db

worker: ## Run a worker
	go run ./cmd/worker

test: ## Test with race detector
	go test -race ./...

starter: ## Run starter
	go run ./cmd/starter

cover: ## Cover with HTML report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:  ## got vet
	go vet ./...

build: ## Compile the binaries in bin directory
	go build -o bin/worker ./cwd/worker
	go build -o bin/worker ./cmd/starter

clean: ## clean ouputs
	rm -rf bin coverage.out coverage.html

