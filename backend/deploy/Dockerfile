# 麟州集后端运行镜像。Go 二进制在镜像外交叉编译（见 deploy/build.sh），
# 本文件只负责打包，不在容器内编译，规避 QEMU 模拟构建的不稳定。
# 前置：deploy/bin/linzhouji 为 linux/amd64 静态二进制（CGO_ENABLED=0）。
FROM alpine:3.20 AS certs
RUN apk add --no-cache ca-certificates

FROM scratch
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY deploy/bin/linzhouji /usr/local/bin/linzhouji
VOLUME ["/data"]
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/linzhouji"]
