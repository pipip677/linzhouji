# 部署说明（测试期 · mingli.bond）

复用 ai-mingli 现网入口 nginx 与 docker 网络，零新增 DNS/证书，与
custom-audio 同一套打法。

## 1. 拓扑

```
微信小程序 / H5
   │ HTTPS / WSS
   ▼
ai-mingli-nginx-1（80/443，TLS 终结）
   │ /linzhouji/api/ → http://linzhouji-api:8090/
   │ /linzhouji/ws   → 同上游，带 Upgrade 头
   │ /linzhouji/     → H5 静态容器（前端上线时）
   ▼
linzhouji-api（Go 单二进制 + SQLite，mingli-net 内网，不暴露宿主端口）
   卷：~/linzhouji/data/app.db
```

## 2. 服务器首次部署

```bash
# 1. 拉代码（GitHub 仓库建好后）
ssh sunan
git clone <repo> ~/linzhouji/src
cd ~/linzhouji/src/backend
cp .env.example ../.env
vim ../.env        # 填 LINZHOUJI_JWT_SECRET（openssl rand -hex 32）、微信 AppID/Secret

mkdir -p ~/linzhouji/data

# 2. 构建启动（compose 文件里的卷路径与 ~/linzhouji/data 对齐）
docker compose -f deploy/docker-compose.yml up -d --build

# 3. 入口 nginx 加 location 片段（见 deploy/nginx-linzhouji.conf.snippet），
#    只读挂载的配置用 root 临时容器改写（与 orbit/custom-audio 同方法），
#    nginx -t && nginx -s reload
```

## 3. 验证

```bash
curl https://mingli.bond/linzhouji/api/v1/modules   # 期望返回 drink 模块 JSON
curl https://mingli.bond/linzhouji/api/healthz      # ok
# WS：wscat -c "wss://mingli.bond/linzhouji/ws?token=<JWT>"
```

## 4. 日常发布

```bash
git pull
docker compose -f deploy/docker-compose.yml up -d --build
# 迁移在容器启动时自动执行（只增不改），失败会拒启，不会污染旧库
```

## 5. 备份与回滚

- 备份：SQLite 单文件，`sqlite3 app.db ".backup ..."` 或直接停容器拷文件，
  建议每日 cron 备份到对象存储
- 回滚：镜像打 git sha 标签，`docker compose up -d` 指定旧镜像；
  迁移只增不删，旧版本二进制兼容新表（新增列/表不影响旧代码）

## 6. 小程序后台配置

- request 合法域名：`https://mingli.bond`
- socket 合法域名：`wss://mingli.bond`
- 开发者工具测试期可勾「不校验合法域名」先行

## 7. 正式上线切换点（测试期不做）

独立域名（如 linzhouji.example.com）+ 独立证书；H5 与 API 拆分静态容器；
SQLite → PostgreSQL（只改各模块 store 层，领域逻辑不动）。
