.PHONY: run-api run-worker run-scheduler run-consumer build test lint docker-build docker-run clean

APP_NAME=jptrack-framework
BINARY=jptrack

# ─── Lancement local ──────────────────────────────────────────────────────────

run-api:
	go run ./cmd/jptrack api

run-worker:
	go run ./cmd/jptrack worker

run-scheduler:
	go run ./cmd/jptrack scheduler

run-consumer:
	go run ./cmd/jptrack consumer

# ─── Build ────────────────────────────────────────────────────────────────────

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/$(BINARY) ./cmd/jptrack

# ─── Tests ────────────────────────────────────────────────────────────────────

test:
	go test ./... -v -race -cover

test-short:
	go test ./... -short -race

# ─── Qualité ──────────────────────────────────────────────────────────────────

lint:
	golangci-lint run ./...

vet:
	go vet ./...

# ─── Docker ───────────────────────────────────────────────────────────────────

docker-build:
	docker build -t $(APP_NAME):latest -f deployments/docker/Dockerfile .

docker-run-api:
	docker run -p 8080:8080 --rm $(APP_NAME):latest api

docker-run-worker:
	docker run --rm $(APP_NAME):latest worker

# ─── Kubernetes ───────────────────────────────────────────────────────────────

k8s-apply:
	kubectl apply -f deployments/k8s/

k8s-delete:
	kubectl delete -f deployments/k8s/

# ─── Nettoyage ────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/
