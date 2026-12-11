# 麻将模块迁移方案：uniCloud → Go 统一架构

> **状态：已完成（2026-12）。** 五个阶段全部落地，顶层 `mahjong/` uniCloud
> 工程已删除，模块现由 Go 后端 `backend/internal/modules/mahjong/` 与
> `frontend/src/modules/mahjong` + `frontend/src/pages/mahjong/` 承载。
> 本文保留作为架构决策与字段映射的历史记录。

> 背景：麻将记账最初以独立 uni-app + uniCloud 云函数（仓库 `mahjong/` 目录）
> 验证玩法。根据 WORKFLOW 4.0 技术栈红线，所有后端必须收敛到 Go + SQLite，
> 本文件记录迁移目标与分阶段计划。迁移完成后删除 `mahjong/uniCloud-tcb`，
> 前端并入 `frontend/src/modules/mahjong`。

## 1. 现状与目标对照

| 维度 | 现状（mahjong/uniCloud） | 目标（统一架构） |
| --- | --- | --- |
| 后端 | 云函数 `room/index.js`，14 个 action | Go 模块 `backend/internal/modules/mahjong/` |
| 数据库 | 集合 mj_rooms（单房间单文档） | SQLite 关系表（迁移 0003） |
| 身份 | 前端本地 uid（匿名） | 统一 JWT，玩家关联 users.id |
| 房号 | 4 位字符 | 保留 4 位（独立房号空间，表内唯一） |
| 前端 | 独立 uni-app（JS，mock/cloud 适配） | frontend 内 `modules/mahjong`（TS） |
| 实时 | 1500ms 短轮询 | 先保留轮询，realtime 分支后切 WS |
| 测试 | cdp 浏览器测试 | Go 单测（domain/service）+ vitest |

## 2. 数据模型（SQLite，迁移 0003）

```
mj_rooms        房间主表
  id, code(4位,unique), host_user_id, capacity, start_score,
  status(等待waiting/进行playing/已结算settled/已结束ended),
  pending_settlement_json, settlement_json,
  created_at, started_at, settled_at, ended_at, updated_at, version

mj_players      房间玩家
  id, room_id, user_id, nickname, avatar, score, seat, joined_at,
  UNIQUE(room_id, user_id)

mj_records      转分流流水
  id, room_id, from_user_id, to_user_id, amount,
  type(normal/dragon), reverse_of_id, created_at
```

身份切换是最大改动：云函数的 `playerId`（本地随机串）替换为 users.id；
前端不再自己生成 uid，先经统一登录拿 JWT。

## 3. 云函数 action → Go 接口映射

| uniCloud action | Go 接口（/v1/mahjong/...） | 权限 |
| --- | --- | --- |
| create | POST /rooms | 登录用户 |
| join | POST /rooms/{code}/join | 登录用户 |
| get | GET /rooms/{code} | 房间成员 |
| start | POST /rooms/{code}/start | 房主 |
| give | POST /rooms/{code}/transfers | 房间成员 |
| reverse | POST /transfers/{id}/reverse | 原收款人 |
| updateStart | PUT /rooms/{code}/start-score | 房主 |
| rename | PUT /players/{id}/nickname | 本人/房主 |
| kick | DELETE /rooms/{code}/players/{id} | 房主 |
| requestSettle | POST /rooms/{code}/settlement/request | 房主 |
| confirmSettle | POST /rooms/{code}/settlement/confirm | 非房主成员 |
| cancelSettle | POST /rooms/{code}/settlement/cancel | 成员 |
| restart | POST /rooms/{code}/restart | 房主 |
| leave | POST /rooms/{code}/leave | 成员 |

## 4. 分阶段（每阶段一个可合并 PR）

1. **proto + domain（纯函数）**：定义 mahjong.proto；移植 `buildSettlement`
   转账配对算法、起始分校验、房号生成到 Go，单测覆盖零依赖逻辑
2. **store + 迁移 0003**：三张表与 CRUD，事务内读改写
3. **service + server**：14 个用例按权限/状态机实现，HTTP 路由挂鉴权中间件
4. **前端迁移**：页面迁入 `frontend/src/modules/mahjong`，api 改调 Go，
   身份接 JWT；移除 mock/cloud 双适配
5. **收尾**：删除 `mahjong/uniCloud-tcb` 与独立工程，更新模块广场注册，
   cdp 测试替换为 vitest

## 5. 不可妥协的约束

- 遵守 Proto First：先改 `proto/linzhouji/v1/mahjong.proto` 再写实现
- domain 纯函数不依赖 DB/HTTP；service 不 import net/http；SQL 全在 store
- 复用 platform 的房间码字符集、auth 中间件、apperr 错误信封，不重复造轮子
- 迁移期保持后端 `make check` 与前端 `npm run check` 全绿
