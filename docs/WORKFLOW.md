# 开发工作流规定

本文件是本仓库**强制性**的开发流程规定，适用于所有协作者与 AI 编程助手。
AI 助手的精简常驻版见仓库根 `CLAUDE.md`，内容冲突时以本文件为准。

## 1. 分支模型

| 分支 | 生命周期 | 用途 | 谁能写入 |
| --- | --- | --- | --- |
| `main` | 永久 | 始终可部署到测试环境（mingli.bond） | 仅通过 PR 合并，禁止直接 push |
| `feat/<scope>-<desc>` | 短期 | 新功能 | 分支作者 |
| `fix/<scope>-<desc>` | 短期 | 缺陷修复 | 分支作者 |
| `chore/<desc>` | 短期 | 工程化、依赖、配置 | 分支作者 |
| `docs/<desc>` | 短期 | 文档 | 分支作者 |
| `hotfix/<desc>` | 短期 | 线上紧急修复，从 main 拉、合回 main | 分支作者 |

命名规则：

- 全小写、kebab-case，`<scope>` 用模块名（`drink`/`platform`/`auth`/`realtime`…）
- 示例：`feat/drink-score-record`、`fix/auth-jwt-expiry`、`chore/ci-go-cache`
- 一个分支只做一件事，寿命不超过 3 天；做不完拆小，不在长命分支上堆功能

## 2. 标准开发流程（从拉分支到合并）

```bash
# ① 开工前同步主干
git switch main
git pull --ff-only

# ② 从最新 main 拉特性分支
git switch -c feat/drink-score-record

# ③ 小步开发，按语义频繁提交（提交规范见第 6 节）
git add -p
git commit -m "feat(drink): 新增记分流水写入与欠账校验"

# ④ 推送前必须本地全绿（后端）
cd backend && make check         # go vet + go test -race
# 前端工程就位后：cd frontend && npm run check

# ⑤ 首次推送并建立上游
git push -u origin HEAD

# ⑥ 开 PR（gh 未配置时在 GitHub 网页开，模板会自动加载）
gh pr create --fill

# ⑦ CI 全绿 + 评审通过 → GitHub 上 Squash and merge → 删除远程分支
git switch main && git pull --ff-only && git branch -d feat/drink-score-record
```

硬性门槛：

1. **本地 `make check` 不绿不许 push**
2. PR 的 CI 不绿不许合并
3. 合并前分支必须跟上最新 main（GitHub 设置 required branches up-to-date）
4. 任何时候禁止 `git push --force` 到 main；特性分支自己负责，rebase 后
   需要 `--force-with-lease`，不许用裸 `--force`

## 3. 合并到 main 的规定

- 唯一合并方式：**Squash and merge**。main 上一个 PR 对应一个语义提交，
  合并标题必须符合 Conventional Commits（见第 6 节）
- 合并后立即删除远程特性分支，本地分支用 `git branch -d` 清理
- main 的每次合并都应可部署、可回滚；不允许「先合进去后面再补」的半成品
- 合并到 main 即触发测试环境部署（部署方式见 DEPLOY.md），部署失败按 hotfix 处理
- 仓库建立远端后，按第 8 节清单配置分支保护，把上述规定变成 GitHub 强制项

## 4. 分层与模块结构（强制）

本节是模块开发的结构规定，目的是让多人并行时各写各的目录，把合并冲突
压缩到极少数公共文件。新模块开工**必须从 service 层、server 层起步**，
不允许把 HTTP、业务、SQL 混写在一个文件里。

### 4.0 技术栈红线（不可绕过）

麟州集是**单一技术栈的单体仓库**，所有功能必须落在统一架构内，禁止引入
第二套后端或独立云服务。新增模块前先确认技术选型，不符合红线的 PR 不予合并：

| 层 | 唯一允许的技术 | 明确禁止 |
| --- | --- | --- |
| 后端语言/运行时 | **Go（标准库 net/http + 分层）**，模块放 `backend/internal/modules/<name>/` | Node 云函数、Python/Java 服务、Serverless 函数（含 uniCloud） |
| 数据库 | **SQLite**（modernc 纯 Go 驱动），迁移走 `backend/internal/storage/migrations/` | 第二套数据库、MongoDB/云数据库、前端直连数据库 |
| 实时 | 统一 WS Hub（realtime），未就绪前用 HTTP 轮询 | 各模块自建长连接/第三方推送 |
| 前端 | **uni-app(Vue3+TS)**，业务代码进 `frontend/src/modules/<name>/` | 仓库内另起独立 uni-app 工程、独立 manifest/独立云空间 |
| 身份 | 统一 JWT（`internal/auth`）+ users 表 | 模块自造本地 uid 身份体系 |
| 部署 | 主仓库 compose + mingli.bond 反代 | 独立云空间、独立域名/备案 |

> 历史背景：麻将模块早期以独立 uni-app + uniCloud 云函数验证玩法，
> 现已完整迁入统一架构（Go 模块 `internal/modules/mahjong` + 前端
> `frontend/src/modules/mahjong`，见 docs/MIGRATION-MAHJONG.md），旧的
> 顶层 `mahjong/` uniCloud 工程已删除。任何"临时另起一套"的方案都要先在
> issue/PR 说明并经评审，不能默认开绿灯。

### 4.1 后端模块标准结构

每个业务模块固定落在 `backend/internal/modules/<name>/`，文件职责如下：

| 文件 | 层 | 职责 | 禁止事项 |
| --- | --- | --- | --- |
| `domain.go` | 领域层 | 纯函数业务规则（瓶个换算、排名、校验） | 禁止 import `net/http`、`database/sql` 等平台包，必须可零依赖单测 |
| `service.go` | service 层 | 业务用例：权限校验、事务编排、调用 store 与 domain | 禁止 import `net/http`；入参出参用普通结构体，保证脱离 HTTP 可单测 |
| `server.go` | server 层（HTTP） | 路由声明、请求解析与校验、调 service、用 apperr 写统一响应 | 禁止写业务规则、禁止直接写 SQL |
| `store.go` | 数据层 | 本模块全部 SQL，只收 `*sql.DB`/`*sql.Tx` | 禁止出现 HTTP 类型、禁止拼业务分支 |
| `module.go` + `schema.sql` | 装配 | Module 接口实现、依赖注入、本模块建表 | 不放业务逻辑 |

依赖方向单向，反向依赖一律不允许：

```
server.go → service.go → store.go
                ↓
            domain.go（不依赖任何层）
```

- 模块之间禁止 import 对方的 internal 包，跨模块只能通过 platform 能力
  与 proto 契约交互
- 平台层（`internal/platform`、`auth`、`realtime`）只要暴露 HTTP，
  同样按 service / server 两层拆分，规则不变
- 每个层配各自的测试：`domain_test.go`（纯函数）、`service_test.go`
  （权限与用例，注入 store 接口）、`server` 用 httptest 覆盖参数与状态码

### 4.2 统一入口：cmd 全仓库唯一

- `backend/cmd/linzhouji/main.go` 是**全仓库唯一的 main 包、唯一
  `ListenAndServe` 所在**
- 模块清单、路由总注册、中间件装配只允许出现在 main.go；规模增长后
  可整体抽到 `internal/server/server.go`，但全仓库仍只保留这一个注册点
- 模块**禁止自建 cmd 目录、禁止自行监听端口、禁止在包级 `init()` 里
  注册路由或建连接**
- 模块对外只暴露：Module 接口实现与构造函数 `New(deps) Module`，
  装配细节由统一入口掌握

### 4.3 前端模块结构（uni-app）

前端同样按模块自包含组织，页面、状态、接口封装不跨目录堆放：

```
frontend/src/
├── modules/<name>/          # 与后端模块一一对应，如 modules/drink/
│   ├── api.ts               # 本模块 HTTP/WS 调用，类型对齐 proto
│   ├── store.ts             # pinia 模块状态
│   ├── components/          # 仅本模块使用的组件
│   └── pages/ 或 views/     # 本模块页面
├── api/                     # 仅放跨模块公共客户端（JWT 注入、错误信封）
├── components/              # 仅放跨模块公共组件
├── realtime/                # WS 公共客户端
└── pages/                   # 模块广场、我的等平台级页面
```

- 模块内部文件不许被其他模块直接 import；跨模块交互只走公共 store 与 API 契约
- 新增模块 = 新建 `src/modules/<name>/` + 在模块广场注册一次，不改别的模块目录

### 4.4 合并冲突规避约定

1. 每个模块的后端目录与前端目录完全独立，并行开发各自只碰自己的目录
2. 公共文件（main.go 模块清单、proto、前端模块广场注册）的改动在分支
   **最早一个提交**完成，后续提交不再回头改，缩小与主干的冲突面
3. proto 契约在分支开头定稿（见第 5 节 Proto First），并行双方依赖同一份契约开发
4. 确需修改公共组件/公共客户端时，在 PR 描述显式标注「公共文件变更」，
   评审优先检查冲突面与影响范围

## 5. Proto First 与数据库迁移规定

### 协议（proto/linzhouji/v1/）

1. 新接口/字段**先改 proto 与 docs/API.md，评审契约，再写实现**
2. 字段只增不删，字段号（tag number）永不复用；废弃字段标 `deprecated` 保留一个版本周期
3. 传输层当前用 JSON，字段名与 proto camelCase 同名；破坏性变更开 `/v2`，不动 `/v1`

### 数据库迁移

1. 迁移只增不改：已发布的 SQL 文件不许编辑，新变更追加
   `backend/internal/storage/migrations/0002_xxx.sql`（平台表）或模块内新版 schema
2. 迁移必须向后兼容旧二进制（只加表/列/索引），保证回滚镜像能启动
3. 迁移在服务启动时事务内自动执行；本地验证至少跑一次「空库启动」和「旧库升级启动」

### 领域规则

业务规则有争议时，先改 `docs/DOMAIN-DRINK.md`（或对应模块领域文档），
再改代码；文档与实现不一致视为缺陷。

## 6. 提交信息规范

### 变更日志（强制）

- 每次项目改动必须同步更新 `changelog/YYYY-MM-DD-主题.md` 与根目录 `CHANGELOG.md` 索引，与代码放在同一分支和 PR
- 功能、修复、UI、协议/迁移、配置、文档和工作流变更均适用
- 日期倒序记录用户可见行为、兼容/部署影响与实际验证结果；未验证时不得写已通过
- 交付前以最终 diff 核对条目，后续范围变化必须同步改写；无 changelog 更新不得合并


Conventional Commits，中文描述：

```
<type>(<scope>): <主题>

<正文：为什么这么做，必要时说明取舍>

<脚注>
```

- type：`feat` 新功能 / `fix` 缺陷 / `docs` 文档 / `refactor` 重构 /
  `test` 测试 / `chore` 工程化 / `perf` 性能 / `ci` 流水线
- scope：模块或层名，如 `drink`、`platform`、`auth`、`realtime`、`deploy`
- 主题一句话说清「做了什么」，正文说「为什么」
- AI 协作产生的提交，结尾保留：
  `Co-Authored-By: Claude Code <noreply@anthropic.com>`
- 示例：`feat(drink): 撤销流水改为软删并写审计日志`

## 7. 环境与发布晋升

| 环境 | 触发 | 数据 | 域名 |
| --- | --- | --- | --- |
| local | 本机 `make run` | 本地 SQLite 文件（不入库） | localhost:8090 |
| test | main 分支合并后部署 | 服务器 SQLite volume | mingli.bond/linzhouji |
| prod | 打 tag `vX.Y.Z` 后手动发布（正式期启用） | 独立备份 | 独立域名（待定） |

- 配置只走环境变量（12-factor），`.env` 不入库，新变量必须同步 `.env.example`
- 测试期微信凭证用小程序测试号；正式 AppID/Secret 只存在服务器 `.env`
- 版本号遵循语义化版本，发布时更新 CHANGELOG 并打 annotated tag

### Hotfix 流程

```bash
git switch main && git pull --ff-only
git switch -c hotfix/jwt-nil-panic
# 修复 + 补回归测试 + make check
git push -u origin HEAD      # 开 PR，标题标 hotfix
# 合并后立即部署 test 验证，再按正式期流程发布
```

不允许在服务器上直接改代码/数据库「救火」；紧急处置后必须补 hotfix PR 留痕。

## 8. GitHub 分支保护（已配置）

仓库 <https://github.com/pipip677/linzhouji> 已公开并对 `main` 启用保护
（公开仓库免费）。当前生效项与下列清单一致，后续调整在 Settings → Branches：

- [x] Require a pull request before merging
  - 个人开发期 Required approvals 可设 0，但保留 PR 机制；有协作者后设 1
- [x] Require status checks to pass before merging，勾选 `ci/backend`
- [x] Require branches to be up to date before merging
- [x] Require conversation resolution before merging
- [x] Do not allow bypassing the above settings（已启用 `enforce_admins`，
  仓库所有者同样不能绕过，直推 main 实测返回 GH006）
- [x] Restrict deletions（禁止删 main）
- [x] Block force pushes

## 9. 测试与评审自查清单

每个 PR 合并前自查：

- [ ] `changelog/` 日期记录与 `CHANGELOG.md` 索引已覆盖本轮最终改动及实际验证结果

- [ ] `make check`（后端 vet + race 测试）/ `npm run check`（前端）本地全绿
- [ ] 新模块按第 4 节分层：domain / service / server / store / module 职责不串层，
      service 不依赖 net/http、server 不写 SQL
- [ ] 前端新功能落在 `src/modules/<name>/`，未跨模块直接 import 对方内部文件
- [ ] 未新增 cmd 入口、未在 `init()` 里注册路由/建连接，装配只在统一入口
- [ ] 新业务规则有单测；纯函数优先，平台/WX 相关能力靠接口隔离
- [ ] proto/API 文档与实现一致；迁移只增不改且空库可启动
- [ ] 权限矩阵（owner/admin/member）的每个分支至少一个用例覆盖
- [ ] 无 `.env`、密钥、数据库文件、`node_modules` 入库
- [ ] PR 描述写清测试方式与部署影响（见 PR 模板）
