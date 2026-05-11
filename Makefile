.PHONY: run ingest tidy lint test vet migrate-up migrate-down eval-retrieval load-test

run:
	go run ./cmd/api

ingest:
	go run ./cmd/ingest

migrate-up:
	migrate -path migrations -database $$DATABASE_URL up

migrate-down:
	migrate -path migrations -database $$DATABASE_URL down

tidy:
	go mod tidy

lint:
	golangci-lint run

test:
	go test ./...

vet:
	go vet ./...

eval-retrieval:
	python3 eval/run_retrieval_eval.py --base-url http://localhost:8186 --endpoint /api/v1/hybrid-search --k 5

load-test:
	python3 benchmarks/load_test.py --base-url http://localhost:8186 --endpoint /api/v1/hybrid-search --requests 100 --concurrency 8
