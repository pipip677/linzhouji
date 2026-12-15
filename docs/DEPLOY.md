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

> 网络约束：测试服务器无法直连 docker.io（拉取 golang/node/nginx 官方镜像
> 超时），因此采用「本地跨架构构建 → save 分发 → 服务器 load」的离线镜像方案，
> 不在服务器执行镜像构建。

```bash
# 1. 服务器拉代码（公开仓库免凭证）
ssh sunan
git clone https://github.com/pipip677/linzhouji ~/linzhouji/src
cd ~/linzhouji/src
openssl rand -hex 32   # 生成 JWT secret
cat > .env <<'EOF'
LINZHOUJI_JWT_SECRET=<上一步生成>
LINZHOUJI_DEV_LOGIN=1
LINZHOUJI_HTTP_ADDR=:8090
LINZHOUJI_DB_PATH=/data/app.db
LINZHOUJI_PUBLIC_API_URL=https://mingli.bond/linzhouji/api
LINZHOUJI_AVATAR_DIR=/data/avatars
LINZHOUJI_WX_APPID=<小程序 AppID>
LINZHOUJI_WX_APP_SECRET=<服务器端 AppSecret>
LINZHOUJI_ROOM_MAX_MEMBER=50
EOF
chmod 600 .env
mkdir -p ~/linzhouji/data
```

本地（Apple Silicon 需指定 amd64，与服务器 x86_64 对齐）：

```bash
# 后端镜像
docker buildx build --platform linux/amd64 -t linzhouji-api:dev \
  -f backend/deploy/Dockerfile --load backend/
# 前端镜像
docker buildx build --platform linux/amd64 -t linzhouji-web:dev \
  -f frontend/deploy/Dockerfile --load frontend/
# 打包分发
docker save linzhouji-api:dev linzhouji-web:dev | gzip > /tmp/linzhouji-images.tgz
scp /tmp/linzhouji-images.tgz sunan:/tmp/
```

服务器加载并启动（`--no-build` 直接用 load 进来的镜像）：

```bash
ssh sunan
docker load < /tmp/linzhouji-images.tgz
cd ~/linzhouji/src/backend/deploy
LINZHOUJI_DATA_DIR=/home/sunan/linzhouji/data docker compose up -d --no-build
docker ps | grep linzhouji
```

入口 nginx 加 location 片段（配置在宿主机 root 拥有、容器只读挂载，
用 root 临时容器改写，与 orbit/custom-audio 同方法），完成后
`docker exec ai-mingli-nginx-1 nginx -t && nginx -s reload`。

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
- 头像随 `/data/avatars` 持久保存，须与数据库一起备份和恢复；更换公开域名时需同时迁移已保存的头像 URL
- 回滚：镜像打 git sha 标签，`docker compose up -d` 指定旧镜像；
  迁移只增不删，旧版本二进制兼容新表（新增列/表不影响旧代码）

## 6. 小程序后台配置

- request 合法域名：`https://mingli.bond`
- uploadFile、downloadFile 合法域名：`https://mingli.bond`，头像上传与下载分别使用
- socket 合法域名：`wss://mingli.bond`
- 开发者工具测试期可勾「不校验合法域名」先行
- 头像上传接口为 `/linzhouji/api/v1/me/avatar`，头像文件随 SQLite 数据卷保存在 `/data/avatars`；nginx 需允许至少 3 MiB 请求体
- 生产环境只在服务器 `.env` 配置 AppSecret，前端只拿 `wx.login()` 的临时 code，不保存或提交 Secret
- `LINZHOUJI_WX_APPID` 必须与 `frontend/src/manifest.json` 中 `mp-weixin.appid` 一致；生产环境关闭 `LINZHOUJI_DEV_LOGIN`

### 头像上传真机失败排查

现象：开发者工具正常，真机点头像保存提示「头像上传失败，请检查连接」或「未配置 uploadFile 合法域名」，
而普通 `wx.request` 接口照常工作。

- request 与 uploadFile 合法域名是**两份独立名单**，只配 request 域名时上传请求在客户端即被拦截，
  不会产生 HTTP 状态码（服务器日志也看不到这次请求）
- 处理：小程序管理后台 → 开发管理 → 开发设置 → 服务器域名，给 **uploadFile 合法域名**
  （及 downloadFile 合法域名，头像回显用）补上 `https://mingli.bond`，每月可修改 50 次
- 前端会把 fail 回调的 `errMsg` 打到 console（真机调试/vConsole 可见），
  `url not in domain list` 即域名名单问题，`timeout` 为网络超时
- 若客户端返回了 HTTP 状态码（如 413），则是 nginx `client_max_body_size` 或应用层 2 MiB 限制，
  与域名名单无关

## 7. 正式上线切换点（测试期不做）

独立域名（如 linzhouji.example.com）+ 独立证书；H5 与 API 拆分静态容器；
SQLite → PostgreSQL（只改各模块 store 层，领域逻辑不动）。
