.PHONY: help build test run clean docker-build docker-run docker-stop deploy

# Variáveis
APP_NAME=clima
DOCKER_IMAGE=clima-app
DOCKER_TAG=latest

help: ## Mostra esta ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Compila a aplicação
	go build -o $(APP_NAME) .

test: ## Executa os testes
	go test -v ./...

run: ## Executa a aplicação localmente
	go run .

clean: ## Remove arquivos de build
	rm -f $(APP_NAME)
	go clean

docker-build: ## Constrói a imagem Docker
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run: ## Executa o container Docker
	docker run -d --name $(APP_NAME) -p 8080:8080 $(DOCKER_IMAGE):$(DOCKER_TAG)

docker-stop: ## Para o container Docker
	docker stop $(APP_NAME) || true
	docker rm $(APP_NAME) || true

docker-compose-up: ## Inicia com docker-compose
	docker-compose up -d

docker-compose-down: ## Para com docker-compose
	docker-compose down

docker-compose-logs: ## Mostra logs do docker-compose
	docker-compose logs -f

deploy: ## Deploy no Google Cloud Run (requer gcloud configurado)
	gcloud run deploy $(APP_NAME) \
		--source . \
		--platform managed \
		--region us-central1 \
		--allow-unauthenticated \
		--port 8080

deploy-prod: ## Deploy em produção
	gcloud run deploy $(APP_NAME)-prod \
		--source . \
		--platform managed \
		--region us-central1 \
		--allow-unauthenticated \
		--port 8080

logs: ## Mostra logs do Cloud Run
	gcloud logging read "resource.type=cloud_run_revision AND resource.labels.service_name=$(APP_NAME)" --limit=50

install-deps: ## Instala dependências
	go mod download
	go mod tidy

fmt: ## Formata o código
	go fmt ./...

vet: ## Verifica o código
	go vet ./...

lint: ## Executa linter (se disponível)
	golangci-lint run

all: clean install-deps fmt vet test build ## Executa todas as verificações e build
