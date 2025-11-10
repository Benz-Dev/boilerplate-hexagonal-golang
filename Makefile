.PHONY: help run build test test-coverage test-unit test-integration docker-up docker-down migrate-up migrate-down lint fmt clean

# Variables
APP_NAME=hexagonal-api
MAIN_PATH=./cmd/api
BUILD_DIR=./bin
COVERAGE_DIR=./coverage

# Colors for output
COLOR_RESET=\033[0m
COLOR_BOLD=\033[1m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m
COLOR_BLUE=\033[34m

## help: Muestra esta ayuda
help:
	@echo '${COLOR_BOLD}${COLOR_BLUE}Hexagonal API - Makefile Commands${COLOR_RESET}'
	@echo ''
	@echo '${COLOR_BOLD}Comandos disponibles:${COLOR_RESET}'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## run: Ejecuta la aplicación localmente
run:
	@echo '${COLOR_GREEN}Running application...${COLOR_RESET}'
	@go run $(MAIN_PATH)/main.go

## build: Compila la aplicación
build:
	@echo '${COLOR_GREEN}Building application...${COLOR_RESET}'
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)/main.go
	@echo '${COLOR_GREEN}Build complete: $(BUILD_DIR)/$(APP_NAME)${COLOR_RESET}'

## test: Ejecuta todos los tests
test:
	@echo '${COLOR_GREEN}Running all tests...${COLOR_RESET}'
	@go test -v -race ./...

## test-coverage: Ejecuta tests con reporte de cobertura
test-coverage:
	@echo '${COLOR_GREEN}Running tests with coverage...${COLOR_RESET}'
	@mkdir -p $(COVERAGE_DIR)
	@go test -v -race -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	@go tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@go tool cover -func=$(COVERAGE_DIR)/coverage.out
	@echo '${COLOR_GREEN}Coverage report generated: $(COVERAGE_DIR)/coverage.html${COLOR_RESET}'

## test-unit: Ejecuta solo tests unitarios
test-unit:
	@echo '${COLOR_GREEN}Running unit tests...${COLOR_RESET}'
	@go test -v -race ./internal/domain/... ./internal/application/...

## test-integration: Ejecuta solo tests de integración
test-integration:
	@echo '${COLOR_GREEN}Running integration tests...${COLOR_RESET}'
	@go test -v -race ./tests/integration/...

## docker-up: Inicia los servicios de Docker (MySQL, Redis)
docker-up:
	@echo '${COLOR_GREEN}Starting Docker services...${COLOR_RESET}'
	@docker-compose up -d
	@echo '${COLOR_GREEN}Docker services started${COLOR_RESET}'
	@echo '${COLOR_YELLOW}MySQL: localhost:3306${COLOR_RESET}'
	@echo '${COLOR_YELLOW}Redis: localhost:6379${COLOR_RESET}'
	@echo '${COLOR_YELLOW}phpMyAdmin: http://localhost:8081${COLOR_RESET}'
	@echo '${COLOR_YELLOW}Redis Commander: http://localhost:8082${COLOR_RESET}'

## docker-down: Detiene los servicios de Docker
docker-down:
	@echo '${COLOR_YELLOW}Stopping Docker services...${COLOR_RESET}'
	@docker-compose down
	@echo '${COLOR_GREEN}Docker services stopped${COLOR_RESET}'

## docker-logs: Muestra logs de los servicios Docker
docker-logs:
	@docker-compose logs -f

## docker-clean: Detiene y elimina volúmenes de Docker
docker-clean:
	@echo '${COLOR_YELLOW}Cleaning Docker services and volumes...${COLOR_RESET}'
	@docker-compose down -v
	@echo '${COLOR_GREEN}Docker cleanup complete${COLOR_RESET}'

## lint: Ejecuta el linter (golangci-lint)
lint:
	@echo '${COLOR_GREEN}Running linter...${COLOR_RESET}'
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --timeout 5m; \
	else \
		echo '${COLOR_YELLOW}golangci-lint no está instalado. Instálalo con: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest${COLOR_RESET}'; \
	fi

## fmt: Formatea el código
fmt:
	@echo '${COLOR_GREEN}Formatting code...${COLOR_RESET}'
	@go fmt ./...
	@echo '${COLOR_GREEN}Code formatted${COLOR_RESET}'

## tidy: Limpia dependencias no utilizadas
tidy:
	@echo '${COLOR_GREEN}Tidying dependencies...${COLOR_RESET}'
	@go mod tidy
	@echo '${COLOR_GREEN}Dependencies tidied${COLOR_RESET}'

## deps: Instala las dependencias del proyecto
deps:
	@echo '${COLOR_GREEN}Installing dependencies...${COLOR_RESET}'
	@go mod download
	@echo '${COLOR_GREEN}Dependencies installed${COLOR_RESET}'

## clean: Limpia archivos generados
clean:
	@echo '${COLOR_YELLOW}Cleaning generated files...${COLOR_RESET}'
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@echo '${COLOR_GREEN}Cleanup complete${COLOR_RESET}'

## dev: Inicia el entorno de desarrollo completo
dev: docker-up
	@echo '${COLOR_GREEN}Waiting for services to be ready...${COLOR_RESET}'
	@sleep 5
	@echo '${COLOR_GREEN}Starting application...${COLOR_RESET}'
	@go run $(MAIN_PATH)/main.go

## stop: Detiene el entorno de desarrollo
stop: docker-down

## install-tools: Instala herramientas de desarrollo
install-tools:
	@echo '${COLOR_GREEN}Installing development tools...${COLOR_RESET}'
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/cosmtrek/air@latest
	@echo '${COLOR_GREEN}Tools installed${COLOR_RESET}'

## air: Ejecuta la aplicación con hot-reload (requiere air)
air:
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo '${COLOR_YELLOW}air no está instalado. Instálalo con: make install-tools${COLOR_RESET}'; \
	fi
