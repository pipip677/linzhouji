# 架构设计：麟州集

## 1. 总览

一个围绕「房间」组织的微信小程序，首模块是喝酒记分，后续持续加模块。

```
微信小程序（uni-app 编译产物 A）        H5（同一份 uni-app 编译产物 B）
        │ wx.login / wx.scanCode              │ 浏览器/微信内打开
        └──────────────┬───────────────────────┘
                       │ HTTPS JSON  +  WSS 事件推送
                       ▼
            ai-mingli-nginx（现有入口，TLS 终结）
            location /linzhouji/api/  → 反代（含 Upgrade 头）
            location /linzhouji/      → H5 静态资源
                       │
                       ▼
        ┌──────────────────────────────┐
        │ linzhouji-api（Go 单二进制）│  接入 mingli-net，不暴露宿主端口
        │  HTTP 路由 + WS Hub + 模块注册表 │
        │  SQLite（挂载宿主 volume）       │
        └──────────────────────────────┘
```

- 测试期复用 `mingli.bond` 证书与入口 nginx，零新增 DNS/证书；
  正式上线可换独立域名（部署文档留了切换点）
- 前端一套 uni-app（Vue3 + TS）代码，条件编译区分小程序原生能力与 H5 降级

## 2. 后端分层与模块预留

```
backend/
├── cmd/linzhouji/main.go            # 组装启动，不含业务
└── internal/
    ├── config/                  # 环境变量配置
    ├── auth/                    # wx code2session、JWT 签发与校验
    ├── storage/                 # SQLite 连接、迁移（embed SQL）
    ├── realtime/                # WS Hub：房间频道、事件广播、心跳
    ├── apperr/                  # 统一错误码与 HTTP 映射
    ├── platform/                # 平台基础能力：user、room、member、audit
    └── modules/
        ├── module.go            # 模块接口与注册表（预留的核心）
        └── drink/               # 喝酒记分（第一个业务模块）
            ├── domain.go        # 纯函数：瓶个换算、统计排名（零平台依赖）
            ├── service.go       # service 层：用例、权限、事务（不 import net/http）
            ├── server.go        # server 层：HTTP 路由、请求解析、统一响应
            ├── store.go         # 数据层：本模块全部 SQL
            ├── module.go        # Module 实现与依赖装配
            ├── schema.sql       # 本模块建表迁移
            └── *_test.go        # domain/service/server 各自单测
```

模块内依赖单向：`server → service → store`，`service → domain`，
domain 不依赖任何层；模块间禁止相互 import 内部包。强制分层规定与
前端模块结构见 WORKFLOW.md 第 4 节。

### 模块接口（扩展点）

```go
type Module interface {
    Name() string
    Migrate(tx *sql.Tx) error                       // 自带建表迁移
    RegisterRoutes(mux Router, auth Middleware)    // 自带 HTTP 路由
    RegisterWS(hub *realtime.Hub)                  // 自带事件类型
}
```

- `main.go` 只维护一个模块清单 `[]Module{{drink.New()}}`，新模块 =
  新建 `internal/modules/<name>/` + 清单加一行，平台代码零改动
- 房间是 platform 层的通用容器，模块通过 `room_id` 挂载自己的数据，
  不允许跨模块直接读对方的表
- 前端首页「模块广场」由 `GET /v1/modules` 驱动，未上线模块服务端不下发，
  前端天然只展示已上线的；预留位在前端只表现为接口里的开关，不写死页面

## 3. 实时同步：WS 推送 + HTTP 对账

房间内多人同看一块记分板，需要秒级同步，但不追求 IM 级复杂协议：

```
进房：GET /v1/rooms/{code}          先拉全量快照（设置/成员/余额/统计/日志首页）
      WSS 连接 + subscribe {room}   再订阅增量
在线：服务端任何写操作成功后向房间频道广播 RoomEvent
断线：WS 自动重连，重连后重新 GET 快照对账（以 HTTP 数据为准）
```

- 事件信封统一：`{type, room, version, payload}`，`version` 是房间单调
  递增版本号，客户端发现版本跳跃就触发全量对账，丢弃乱序/重复事件
- WS 只做「通知」，所有状态真相在 HTTP 接口；WS 丢消息不会导致数据错误，
  最多多一次轮询兜底（客户端 30s 无事件主动拉一次快照）
- 传输编码 v1 用 JSON（字段名与 proto 契约一致）；proto 文件作为唯一
  契约源保留，后续要压缩/强校验时可平滑切换 protobuf 编解码

## 4. 身份与鉴权

```
小程序 wx.login() 拿 code
  → POST /v1/auth/wx-login {code}
  → 服务端调微信 code2session 换 openid
  → 查/建 user，签发 JWT（HS256，7 天）
后续请求：Authorization: Bearer <token>
WS：连接时 query 带 token，服务端握手期校验，失败直接关闭
```

- H5 端没有 wx.login：v1 用「昵称 + 设备 ID」的临时账号，拿到的 token
  权限与小程序用户相同，但不能当房主（房主必须 openid，保证可追溯）；
  后续 H5 接微信网页授权时账号合并迁移
- 角色（owner/admin/member）存在 room_member 表，每次写请求实时查，
  不放进 JWT，避免撤权后旧 token 仍生效

## 5. 存储

- **SQLite（WAL 模式）**：单文件、零运维、备份就是拷文件；酒局场景
  单房间几十人、全平台并发写远低于 SQLite 承受上限
- 迁移：`storage/migrations/*.sql` 用 `embed` 编进二进制，启动时按
  `schema_migrations` 表顺序执行，只增不改
- 数据文件挂载宿主 `~/linzhouji/data/app.db`，容器无状态可随时重建
- 预留升级路径：所有查询收敛在各模块 store.go，换 PostgreSQL 时只改 store 层

## 6. 可观测与配置

- 配置全部走环境变量（12-factor）：监听端口、JWT secret、微信 AppID/Secret、
  SQLite 路径、静态资源地址；`.env.example` 列全
- 日志：结构化 JSON 到 stdout，docker logs 直接采集
- 健康检查：`GET /healthz`（存活）、`GET /readyz`（DB 可写）
- 错误响应统一信封 `{error:{code,message}}`，业务错误码定义在 apperr

## 7. 测试策略

| 层 | 测什么 | 方式 |
| --- | --- | --- |
| domain 纯函数 | 瓶个换算、欠账、排名、房间码 | Go 单测，无依赖，CI 必跑 |
| service | 权限矩阵、欠账拦截、冲销 | 接口级单测 + 临时 SQLite |
| handler | HTTP 状态码、鉴权、参数校验 | httptest |
| realtime | 事件广播、版本号、退订 | 内存 WS 测试 |
| 前端 | 记分板换算展示 | vitest 纯函数测试 |

## 8. 不做（v1 明确排除）

微服务拆分、消息队列、Redis、服务端推送模板消息、后台管理端
（管理动作先由房主在小程序内完成）、多语言（先只做中文）。
