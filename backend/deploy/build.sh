#!/usr/bin/env bash
# 麟州集后端：本地交叉编译 linux/amd64 静态二进制，再构建运行镜像。
# 用法（在 backend/ 下执行）：deploy/build.sh
set -euo pipefail

cd "$(dirname "$0")/.."
mkdir -p deploy/bin

echo "==> 交叉编译 linux/amd64 静态二进制（vendor 模式，离线）"
# 确保 vendor 是最新的
go mod vendor
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -mod=vendor -ldflags="-s -w" -o deploy/bin/linzhouji ./cmd/linzhouji
file deploy/bin/linzhouji

echo "==> 构建运行镜像 linzhouji-api:dev"
docker buildx build --platform linux/amd64 -t linzhouji-api:dev \
  -f deploy/Dockerfile --load .
echo "完成: linzhouji-api:dev"
