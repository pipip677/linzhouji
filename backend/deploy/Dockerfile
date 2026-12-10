# 麟州集后端镜像：纯 Go 静态构建（modernc.org/sqlite 免 CGO），scratch 运行。
FROM golang:1.23-alpine AS build
WORKDIR /src

# 先装依赖以利用层缓存
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" -o /out/linzhouji ./cmd/linzhouji

FROM scratch
# 健康检查与 TLS 根证书（微信 API 是 HTTPS）
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/linzhouji /usr/local/bin/linzhouji
# 数据卷，compose 挂宿主目录
VOLUME ["/data"]
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/linzhouji"]
