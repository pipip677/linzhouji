.DEFAULT_GOAL := help

.PHONY: help tidy build test vet check run docker-build

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

tidy: ## 整理依赖
	go mod tidy

build: ## 编译到本地 bin/
	mkdir -p bin && CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/linzhouji ./cmd/linzhouji

test: ## 运行全部单测
	go test ./... -race -count=1

vet: ## 静态检查
	go vet ./...

check: vet test ## 提交前完整检查（CI 同款）

run: ## 本地运行（需先 cp .env.example .env 并填 LINZHOUJI_JWT_SECRET）
	go run ./cmd/linzhouji

docker-build: ## 构建容器镜像
	docker build -f deploy/Dockerfile -t linzhouji-api:dev .
