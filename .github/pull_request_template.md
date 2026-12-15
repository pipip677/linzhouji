<!--
合并规定（docs/WORKFLOW.md 第 3 节）：仅 Squash and merge；
CI 全绿、分支跟上最新 main、自查清单全部勾选后才可合并。
-->

## 变更内容

<!-- 这个 PR 做了什么，为什么这么做；关联 issue：Closes # -->

## 协议 / 数据变更

- [ ] 无 proto 与 API 变更
- [ ] 有变更：已先改 `proto/linzhouji/v1/` 与 `docs/API.md`，字段只增不删
- [ ] 无数据库迁移
- [ ] 有迁移：新增 SQL 文件（未改动已发布迁移），已验证空库启动与旧库升级

## 测试

<!-- 列出验证方式：单测命令、手动验证步骤、curl/截图等证据 -->

- [ ] 本地 `make check`（后端）/ `npm run check`（前端）全绿
- [ ] 涉及权限（owner/admin/member）的分支已覆盖
- [ ] 领域规则变更已同步 `docs/DOMAIN-DRINK.md`

## 部署影响

- [ ] 无环境变量变化
- [ ] 新增变量已同步 `.env.example`
- [ ] 合并后需部署 test 环境（mingli.bond），回滚方式：

## 自查

- [ ] `changelog/` 日期记录与 `CHANGELOG.md` 索引已记录本轮最终改动、部署影响与验证结果

- [ ] 后端模块遵守 WORKFLOW 第 4 节分层（domain/service/server/store/module 不串层，
      service 不依赖 net/http，server 不写 SQL），未新增 cmd 入口
- [ ] 前端代码落在对应 `src/modules/<name>/`，未跨模块 import 内部文件
- [ ] 无 `.env`、密钥、`*.db`、`node_modules` 入库
- [ ] 提交信息符合 Conventional Commits
- [ ] 文档（README / docs/）随代码一起更新
