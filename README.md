# 麟州集 · linzhouji

> **麟州集**——神木人的聚会工具箱（麟州为神木古称，「集」取集市/集合之意，
> 是模块化平台而非单一酒局应用）。品牌命名规则见 [docs/BRANDING.md](docs/BRANDING.md)。
>
> 仓库：<https://github.com/pipip677/linzhouji>（公开，main 已启用分支保护，
> 开发流程见 [docs/WORKFLOW.md](docs/WORKFLOW.md)）

面向陕西榆林神木本地聚会场景的微信小程序，模块化平台设计，首个模块是
**喝酒记分**：扫码/房间号进房，全员可见分数，仅房主与管理员可改分，
按神木习惯以「个」记分（默认 20 个 = 1 瓶），支持欠账、统计卡片与操作日志。
后续饭局、牌局、AA、活动等模块在同一平台扩展，品牌不绑定单一玩法。

> 状态：后端平台层与喝酒记分模块已落地，WS 推送与 uni-app 前端按小步增量推进。
> 注：`linzhouji`/`linzhouji` 为技术标识，面向用户统一称「麟州集」。

## 技术选型

| 层 | 选型 | 理由 |
| --- | --- | --- |
| 前端 | uni-app（Vue3 + TS） | 一套代码出微信小程序 + H5，扫码用原生能力，H5 降级手输房号 |
| 后端 | Go 1.23，标准库 net/http | 单二进制、零框架负担，1.22+ 原生路由满足需求 |
| 存储 | SQLite（WAL，纯 Go 驱动） | 单文件免运维，store 层收敛查询，后续可平滑换 PostgreSQL |
| 实时 | WebSocket + HTTP 快照对账 | WS 只推事件，真相在 HTTP，丢消息可自愈 |
| 身份 | 微信 openid + 自签 JWT | 换设备认人，权限/日志可追溯 |
| 部署 | docker + 现有 nginx，测试期 mingli.bond | 复用证书与 mingli-net，零新增 DNS |

## 目录

```
linzhouji/
├── proto/linzhouji/v1/          # 协议契约（平台层/喝酒模块/WS 事件），唯一事实源
├── docs/
│   ├── DOMAIN-DRINK.md      # 神木喝酒记分领域规则（业务唯一来源）
│   ├── ARCHITECTURE.md      # 架构、模块预留机制、实时同步设计
│   ├── API.md               # HTTP/WS 接口与错误码
│   ├── MINIPROGRAM-RELEASE-NOTES.md # 面向用户的小程序版本日志与审核简短说明
│   ├── WORKFLOW.md          # 分支/PR/分层结构/发布的强制流程规定（第 4 节为模块分层）
│   └── DEPLOY.md            # 测试期 mingli.bond 部署
├── CLAUDE.md                # AI 协作常驻指令（WORKFLOW 的精简强制版）
└── .github/                 # CI、PR 与 Issue 模板、分支保护清单见 WORKFLOW
├── backend/
│   ├── cmd/linzhouji/           # 唯一 main 包与路由总注册入口，不含业务
│   ├── internal/
│   │   ├── platform/        # 房间号等平台基础能力
│   │   ├── modules/         # 模块接口 + drink 喝酒记分（首个模块）
│   │   │   └── drink/       # 固定分层 domain/service/server/store/module
│   │   ├── storage/         # SQLite 与迁移编排
│   │   ├── auth/ realtime/ config/ apperr/
│   └── deploy/              # Dockerfile、compose、nginx 片段
└── frontend/                # uni-app，src/modules/<name>/ 按模块自包含
└── mahjong/                 # 独立子应用：麻将记账（uni-app H5/微信小程序，本地 mock + uniCloud 云函数）
```

> 后端模块强制 `domain → service → server → store` 单向分层、cmd 全仓库唯一、
> 前端按模块分目录（减少并行开发合并冲突），完整规定见
> [WORKFLOW.md 第 4 节](docs/WORKFLOW.md)。

## 模块预留怎么落地

- 后端：新模块实现 `internal/modules/module.go` 的 Module 接口，
  在 main 的模块清单加一行，自带建表迁移与路由，平台代码零改动
- 前端：首页模块广场由 `GET /v1/modules` 驱动，服务端不下发的模块不展示
- 房间是平台层通用容器，业务模块通过 room_id 挂数据，不跨模块读表

## 本地开发

```bash
cd backend
cp .env.example .env        # 填 LINZHOUJI_JWT_SECRET
make check                  # vet + 单测（CI 同款）
make run                    # 先建分支再动手，流程见 docs/WORKFLOW.md
curl localhost:8090/healthz
```

## 已落地 / 下一步

- [x] 领域规则与瓶/个/欠账纯函数（含单测）、房间码生成器（含单测）
- [x] proto 契约、HTTP/WS 接口文档、模块扩展接口
- [x] SQLite 迁移编排、模块注册装配、健康检查、模块广场接口
- [x] 完整开发流程规定：[WORKFLOW.md](docs/WORKFLOW.md)（拉分支→测试→PR→Squash 合并）
- [x] 微信登录与 JWT（code2session、HS256 自签 token、鉴权中间件、dev-login 测试通道、`/v1/me`）
- [x] 房间生命周期（开房/进房幂等/快照/退房/房主退房关房、房号重试、审计与版本号）
- [x] 扫码进房（getwxacodeunlimit 小程序码生成/缓存、scene 解析、token 续期、503 降级）
- [x] 通用房间邀请二维码（官方小程序码优先，未配置微信凭证时回退 H5 链接码）
- [x] 酒局档案（地点字段、历史酒局分页、关房档案可读、分享卡片数据、迁移 0002）
- [x] “我的房间”跨模块历史（喝酒/麻将分类，日期与房号/房名筛选，仅返回当前 JWT 用户数据）
- [x] drink 喝酒记分（记分/撤销软删、欠账拦截、瓶个展示、统计卡片、流水分页、权限）
- [ ] 房间管理接口（设置变更、管理员任命、踢人、审计日志分页）与权限矩阵
- [ ] WS Hub 实时广播与版本号对账
- [x] uni-app 前端工程初始化（双端构建通过：HTTP 客户端、类型契约、模块 API、四个页面骨架、domain 单测）
- [ ] 前端记分交互弹层、WS 实时刷新、canvas 战报分享图
