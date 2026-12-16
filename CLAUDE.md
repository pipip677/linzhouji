# CLAUDE.md — 麟州集项目协作指令

本文件是 AI 编程助手在本仓库工作时的强制指令；完整规定见
[docs/WORKFLOW.md](docs/WORKFLOW.md)，冲突时以 WORKFLOW 为准。

## 项目是什么

品牌名**麟州集**（神木古称麟州，「集」为模块化聚会平台，命名约定见
[docs/BRANDING.md](docs/BRANDING.md)）：面向陕西榆林神木本地聚会场景的
模块化微信小程序，首个模块是喝酒记分（drink），品牌不绑定单一玩法。
面向用户的文字统一用「麟州集」；`linzhouji`/`linzhouji` 是技术标识，
代码标识符维持现状，不随品牌改动。

技术栈：Go 1.23 标准库后端 + SQLite（纯 Go 驱动，免 CGO）+ uni-app(Vue3+TS)
双端前端，测试期部署在 mingli.bond（nginx `/linzhouji/` 路径，服务器 `ssh sunan`）。
业务规则唯一来源 [docs/DOMAIN-DRINK.md](docs/DOMAIN-DRINK.md)，
协议契约在 `proto/linzhouji/v1/`，HTTP/WS 映射见 [docs/API.md](docs/API.md)。

## 技术栈红线（最高优先级）

**只能用项目既有技术栈，禁止引入第二套后端或云服务**（详见 WORKFLOW 4.0）：

- 后端必须是 Go，模块放 `backend/internal/modules/<name>/`，按
  domain/service/server/store 分层；**禁止 uniCloud 云函数、Node/Python 服务、Serverless**
- 数据库必须是 SQLite + migrations；禁止 MongoDB/云数据库、前端直连库
- 前端业务代码必须进 `frontend/src/modules/<name>/`；禁止在仓库内另起独立
  uni-app 工程或独立云空间
- 身份统一走 `internal/auth` 的 JWT + users 表；禁止模块自造本地 uid 体系
- 麻将模块已完成 uniCloud → Go 迁移（见 docs/MIGRATION-MAHJONG.md）：
  后端在 `internal/modules/mahjong`，前端在 `frontend/src/modules/mahjong`
  与 `frontend/src/pages/mahjong`，旧的顶层 `mahjong/` uniCloud 工程已删除

## 必须遵守的流程

1. **不许直接在 main 上开发**。从最新 main 拉短期分支：
   `git switch main && git pull --ff-only && git switch -c feat/<scope>-<desc>`
   （类型：feat/fix/chore/docs/hotfix，scope 用模块名，全小写 kebab-case）
2. **Proto First**：新接口先改 proto 与 docs/API.md，再写实现；
   字段只增不删、字段号不复用，破坏性变更走 /v2
3. **小步增量，拒绝梭哈式大改**；一个分支只做一件事
4. 推送前本地门槛必须全绿：后端 `cd backend && make check`
   （vet + `go test -race`），前端就位后 `npm run check`
5. 完成后 push 分支开 PR，**Squash and merge** 回 main，合并后删分支；
   禁止 force push main，rebase 只用 `--force-with-lease`
6. 迁移只增不改：追加新 SQL 文件，不改已发布迁移；新变量同步 `.env.example`
7. 多会话状态确认、commit/push、开 PR、轮询 CI 与发布前，必须先读
   [`.agents/skills/linzhouji-delivery/SKILL.md`](.agents/skills/linzhouji-delivery/SKILL.md)；
   微信登录/上传与 UI 调整分别读 `linzhouji-wechat-login`、`linzhouji-liquid-ui` skill

## 变更日志（强制）

任何功能、修复、UI、协议、迁移、配置、文档或工作流改动，都必须在同一分支、同一 PR 更新 `changelog/` 内按日期命名的记录，并同步根目录 `CHANGELOG.md` 索引。按日期倒序，写清用户可感知变化、数据/部署影响与验证结果；提交前检查 changelog 已覆盖最终改动范围。不能只在对话或 PR 描述中说明而漏记项目 changelog。

## 提交规范

Conventional Commits 中文描述：`feat(drink): 主题` / `fix(auth): 主题`。
AI 生成的提交结尾保留 `Co-Authored-By: Claude Code <noreply@anthropic.com>`。
仓库级 git 身份使用 GitHub noreply 邮箱，禁止 uneed 公司邮箱。

## 工程约定

- **模块强制分层（WORKFLOW 第 4 节，开工从 service、server 两层起步）**：
  每个 `internal/modules/<name>/` 固定含 `domain.go`（纯函数零平台依赖）、
  `service.go`（用例/权限/事务，禁止 import net/http）、`server.go`
  （HTTP 路由与请求解析，禁止写 SQL 和业务规则）、`store.go`（全部 SQL）、
  `module.go`+`schema.sql`（装配与迁移）；依赖单向 server→service→store→domain，
  模块间禁止 import 对方内部包
- **cmd 全仓库唯一**：只有 `cmd/linzhouji/main.go` 能做 main 包与 ListenAndServe，
  模块清单与路由总注册只在统一入口；模块禁止自建 cmd、禁止 init() 里注册路由/建连接，
  只暴露 `New(deps) Module`
- **前端同样分模块**：uni-app 代码放 `src/modules/<name>/{api.ts,store.ts,
  components/,pages/}`，与后端模块一一对应；跨模块只走公共 store 与 API 契约，
  不直接 import 对方内部文件
- 后端分层：`cmd` 只装配；`internal/platform` 平台能力（房间/成员/房号）；
  `internal/modules/<name>` 业务模块，实现 Module 接口（自带迁移与路由），
  模块间不跨读对方的表；领域纯函数放 `domain.go` 并配单测
- 统一错误信封 `{error:{code,message}}`，错误码登记在 apperr 与 API.md
- WS 只推事件不承载权威状态；事件带房间 version，客户端版本跳跃即拉 HTTP 快照对账
- 不入库：`.env`、`*.db`、`node_modules/`、dist 产物
- 部署、分支保护与 hotfix 流程见 [docs/DEPLOY.md](docs/DEPLOY.md) 与
  [docs/WORKFLOW.md](docs/WORKFLOW.md) 第 3、7、8 节

## 仓库与保护状态

远端 <https://github.com/pipip677/linzhouji>（公开仓库），main 已启用
分支保护且 `enforce_admins=true`（所有者同样受限，直推返回 GH006）：
必须 PR、CI 检查 `backend` 必过、分支须与 main 同步、禁止 force push 与删除。
所有变更一律走分支 + PR，无例外；合并后远程分支自动删除。
