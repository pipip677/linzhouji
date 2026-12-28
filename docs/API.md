# HTTP / WS 接口契约（v1）

- Base URL（测试期）：`https://mingli.bond/linzhouji/api/v1`
- 认证：登录、健康检查、模块广场与头像读取免认证；其他接口带 `Authorization: Bearer <JWT>`
- 编码：JSON，时间一律 Unix 秒（int64），错误信封统一
  `{"error":{"code":"FORBIDDEN","message":"仅房主可操作"}}`
- 协议消息结构以 `proto/linzhouji/v1/*.proto` 为唯一契约源，本文定义路由映射

## 1. 认证与模块

| 方法 | 路径 | 说明 | 请求体 | 响应 |
| --- | --- | --- | --- | --- |
| POST | `/auth/wx-login` | code 换 token | `WxLoginRequest` | `WxLoginResponse` |
| POST | `/auth/dev-login` | 开发期临时账号，仅 `LINZHOUJI_DEV_LOGIN=1` 时存在，否则 404 | `{nickname}` | `WxLoginResponse` |
| GET | `/me` | 当前登录用户（需认证） | — | `User` |
| PUT | `/me` | 更新本人昵称头像（JWT 决定身份） | `UpdateProfileRequest` | `User` |
| POST | `/me/avatar` | 上传本人头像（需认证），最大 2 MiB JPEG/PNG | multipart 的 `file` 字段 | `UploadAvatarResponse` |
| GET | `/avatars/{filename}` | 已上传头像的公开持久地址（免认证） | — | 图片 |
| GET | `/modules` | 模块广场（预留机制） | — | `ListModulesResponse` |
| GET | `/healthz` `/readyz` | 存活/就绪（免认证） | — | 纯文本 |

小程序登录与资料保存：

1. 使用 `button open-type="chooseAvatar"` 与 `input type="nickname"` 收集资料（基础库至少 2.21.2；建议使用包含内容安全检测的 2.24.4 以上版本）
2. `wx.login()` 获得 code，`POST /auth/wx-login` 仅提交 code 和可选昵称；服务端调用 `sns/jscode2session` 换 openid，查建 users 并签发 JWT，openid/session_key 不下发
3. 使用该 JWT，`wx.uploadFile` 将临时头像上传到 `/me/avatar`，multipart 字段名 `file`；支持 JPEG/PNG，最大 2 MiB、4096×4096，返回自有服务器永久 `avatarUrl`
4. `PUT /me` 提交 `{"nickname":"好友","avatarUrl":"上传接口返回的地址"}`；只修改 JWT 对应用户，不接受客户端指定身份。省略 `avatarUrl` 保留头像，空字符串清除头像；非本用户上传的 URL、临时路径和外部 URL 均拒绝

昵称去除首尾空白后需为 1–24 个 Unicode 字符。上传文件本身不修改资料，资料保存失败时可重试；重新登录省略昵称头像时保留原资料。旧登录字段 `avatarUrl` 已废弃并忽略，头像统一走上传接口。本功能复用 users 表，无数据库迁移；部署和备份须包含头像目录。

`User` 派生字段 `profileCompleted`（bool，不入库）：已上传自有头像且昵称不是系统默认值「成员」时为 true。微信已下线静默获取头像昵称的能力，前端在进入小程序时静默 `wx.login` 建号，若该字段为 false 则自动弹出 `chooseAvatar` + `type="nickname"` 资料补全弹层，每次冷启动至多引导一次，用户关闭后本次运行不再打扰。

`wx.uploadFile` 与 `wx.request` 的合法域名是两份独立配置：真机上缺少 uploadFile 合法域名时请求在客户端即失败（无 HTTP 状态码），前端按 fail 回调 `errMsg` 转换为明确提示（域名未配置 / 超时 / 断网），不再统一显示「请检查连接」。

## 2. 房间（platform 层）

| 方法 | 路径 | 权限 | 说明 | 状态 |
| --- | --- | --- | --- | --- |
| POST | `/rooms` | 登录用户 | 开房，body=`CreateRoomRequest`（可空走默认设置，可带 `location`），创建者自动 owner，返回 `RoomSnapshot` | ✅ |
| GET | `/me/rooms?status=&cursor=&limit=` | 登录用户 | 我参与过的酒局（含已关房），倒序游标分页；status 空=全部 | ✅ |
| GET | `/rooms/{code}` | 房间成员 | 全量快照 `RoomSnapshot`，**已关房的档案成员仍可查看**，非成员 403 | ✅ |
| POST | `/rooms/{code}/join` | 登录用户 | 进房，幂等，返回 `RoomSnapshot`；房间满返回 `ROOM_FULL`；已关房 404 | ✅ |
| POST | `/rooms/{code}/guests` | owner | 手动添加成员，body=`AddGuestRequest`；返回 201 `RoomMember`，不签发登录凭证 | ✅ |
| POST | `/rooms/{code}/leave` | 成员 | 退房；owner 退房触发关房，成功返回 204 | ✅ |
| GET | `/rooms/{code}/qrcode` | 房间成员 | 房间小程序码（`image/jpeg` 二进制，非 JSON）；未配置微信凭证返回 `QR_UNAVAILABLE` 503 | ✅ |
| PUT | `/rooms/{code}/location` | owner/admin | 更新酒局地点，body=`UpdateLocationRequest` | ✅ |
| GET | `/rooms/{code}/share` | 房间成员 | 分享卡片数据 `RoomShareInfo`（含转发 path/scene，关房档案也可取） | ✅ |
| PUT | `/rooms/{code}/settings` | owner/admin | 修改进行中酒局的换算率、单位、欠酒开关与标题，body=`UpdateSettingsRequest`，返回 `RoomSnapshot` | ✅ |
| PUT | `/rooms/{code}/members/{uid}/role` | owner | 任命/撤管理员，body=`UpdateRoleRequest` | 计划中 |
| DELETE | `/rooms/{code}/members/{uid}` | owner/admin | 踢人（admin 不能踢 admin/owner） | 计划中 |
| POST | `/rooms/{code}/close` | owner/admin | 结束本局，保留成员与账单，返回 204；重复调用幂等 | ✅ |
| POST | `/rooms/{code}/next` | 原房主/管理员 | 已结束酒局再开一局，返回 201 `RoomSnapshot`；新房号、初始分 0，沿用手动成员身份，真实好友重新邀请 | ✅ |
| GET | `/rooms/{code}/audit-logs?cursor=&limit=` | 成员 | 审计日志游标分页 | 计划中 |

已实现接口的行为约定：

- 房间号大小写不敏感，服务端规范化为大写；含易混字符（0/O/1/I/L）返回 `BAD_REQUEST`
- 房号生成撞唯一索引时服务端自动换号重试（上限 5 次），调用方无感知
- 所有写操作在事务内完成，并推进 `rooms.version`（WS 事件对账基准）；
  审计动作：`room_created` / `member_joined` / `member_left` / `room_closed`
- 关房后禁止加入、添加成员和记分；原成员仍可查看快照、记分板与流水
- `POST /rooms/{code}/guests` 请求示例：`{"nickname":"老张"}`；昵称去除首尾空白后须为 1–24 个字符，否则 `BAD_REQUEST`
- 响应示例：`{"userId":123,"nickname":"老张","avatarUrl":"","role":"member","joinedAt":1797200000,"isGuest":true}`
- 手动成员计入人数上限，可与自行加入的成员共同记分；真实用户加入不会自动认领同名手动成员
- 添加手动成员、写审计 `guest_added`、推进房间版本在同一事务内完成；`isGuest=false` 表示真实加入的成员
- 登录时未填写昵称，默认使用「成员」

房间设置请求示例：`{"settings":{"bottleSize":30,"unitName":"个","allowDebt":true,"title":"好友酒局"}}`。只更新传入字段，换算率须为 1–1000 的整数，单位去空白后为 1–4 个字符，标题最多 40 个字符（可清空恢复默认）。空更新、未知字段与 `initialScore` 修改均返回 `BAD_REQUEST`；普通成员/外人返回 403，已结束或不存在的酒局返回 404。同值保存幂等，不重复推进版本或写审计；成功变更与 `settings_changed` 审计、房间 version+1 同事务提交。初始余额、原有流水和余额不重算，新划瓶按新换算率扣减；瓶/个展示按当前换算率更新。

## 3. 喝酒记分模块（drink）

| 方法 | 路径 | 权限 | 说明 | 状态 |
| --- | --- | --- | --- | --- |
| GET | `/rooms/{code}/drink/scoreboard` | 成员 | 记分板：成员余额/累计喝酒（含瓶个展示）+ 统计卡片 | ✅ |
| GET | `/rooms/{code}/drink/records?cursor=&limit=` | 成员 | 流水分页（最新在前，含已撤销标记） | ✅ |
| POST | `/rooms/{code}/drink/records` | owner/admin | 记分，body=`CreateDrinkRecordRequest` | ✅ |
| POST | `/rooms/{code}/drink/records/{id}/revoke` | owner/admin | 撤销（软删+审计），成功 204 | ✅ |

### 上次酒局与欠酒提醒

- `GET /me/drink/previous`：当前用户最近一次已结束酒局，返回 `PreviousSessionResponse`；没有历史时 `{"session":null}`
- `GET /rooms/{code}/drink/previous`：当前房间成员查看上一局；优先使用关联的上一局，否则查本人在该房间创建前参与的最近已结束酒局。仅返回本人参与过的历史，不向外人泄露旧账
- 响应示例：`{"session":{"roomCode":"ABC234","title":"上次酒局","closedAt":1797200000,"bottleSize":20,"unitName":"个","canRestart":true,"members":[{"userId":123,"nickname":"老张","balance":-5,"isGuest":true}]}}`
- `balance < 0` 表示上次欠酒，`balance >= 0` 展示结余；提醒不计入新局，不修改历史
- `POST /rooms` 可传 `{"previousRoomCode":"ABC234"}` 关联本人已结束酒局，无权查看或来源未结束则拒绝；不沿用成员、初始分为 0
- 原房主/管理员可 `POST /rooms/ABC234/next`，请求体为空，返回新房间且 `room.previousRoomCode="ABC234"`
- 来源追溯使用服务端房间 ID 与成员 ID，不按昵称猜测同一个人；历史成员及流水永久保留，已结束酒局不能继续记分

## 4. 麻将记账模块（mahjong）

| 方法 | 路径 | 权限 | 说明 | 状态 |
| --- | --- | --- | --- | --- |
| GET | `/mahjong/rooms?cursor=&limit=` | 登录用户 | 当前用户参与过的麻将房间摘要，倒序游标分页 | ✅ |

历史接口只从 JWT 解析当前用户，不接受客户端传入的 `userId`；返回结果仅包含本人作为房主或成员参与的房间。

记分校验规则（服务端强制）：

1. `delta != 0`，绝对值 ≤ 100（防误触/刷接口），否则 `INVALID_DELTA`
2. `allow_debt=false` 时，写入后目标余额必须 ≥ 0，否则返回 `DEBT_NOT_ALLOWED`
3. 目标用户必须是本房间成员，否则 `MEMBER_NOT_FOUND`；操作者非 owner/admin 返回 `FORBIDDEN`
4. 写成功 → 房间 version+1 → 审计 `drink_record_added`（WS 广播在 realtime 分支接入）
5. 新增 `kind` 字段：省略或 `score` 为普通记分；`bottle` 为划掉一瓶，客户端 `delta` 须省略或为 0，后端按房间 `bottleSize` 写入对应负数，支持 1–1000 的换算率，不受普通单笔 100 个限制
   - 请求示例：`{"targetUserId":123,"kind":"bottle"}`
   - 响应示例（20 个/瓶）：`{"id":8,"roomCode":"ABC234","targetUserId":123,"targetNickname":"老张","delta":-20,"operatorUserId":1,"operatorNickname":"房主","remark":"","revoked":false,"createdAt":1797200000,"kind":"bottle"}`
   - 未知类型或划瓶时指定非零 delta 返回 `BAD_REQUEST`；欠账规则、成员校验、权限与归档限制沿用普通记分
   - 总账单按 ID 从小到大累计有效记录，初始余额只加一次；划瓶显示横线与扣减后的结余，已撤销记录仅在操作日志保留
   - 页面通过已有游标接口读取全部流水，不能只用最近一页生成总账单
   - `MemberScore.clearedBottles` 为未撤销的 `kind=bottle` 流水条数；`top_balance` 卡片与 2-1-3 酒王领奖台按该值排名，`total_bottles` 为全员有效划瓶总数。`drunkTotal` 保留为正向流水累计，不参与酒王排名
   - 账单导出由前端使用分页接口返回的完整流水和当前记分板生成 PNG 长图，不新增服务端接口；H5 下载图片，小程序保存到相册
6. 撤销为软删（`revoked/revoked_by/revoked_at`），统计自动排除，重复撤销返回 `RECORD_REVOKED`

## 4A. 今天吃点甚大转盘（wheel）

| 方法 | 路径 | 权限 | 请求与响应 |
| --- | --- | --- | --- |
| GET | `/wheel/items` | 登录用户 | 返回 `ListWheelItemsResponse`，按添加顺序排列 |
| POST | `/wheel/items` | 登录用户 | 请求 `AddWheelItemRequest`，成功返回 201 和 `AddWheelItemResponse` |
| DELETE | `/wheel/items/{id}` | 登录用户 | 删除本人条目，成功返回 204，条目不存在或属于其他用户时返回 404 |
| POST | `/wheel/items/reset` | 登录用户 | 将本人清单恢复为默认项，返回 `ResetWheelItemsResponse` |

身份取自 JWT。首次使用时初始化八个默认选项（羊肉面、凉皮、麻辣烫、火锅、烧烤、盖饭、饺子、炒菜），条目删完后保留空清单。每位用户最多保留 16 项，名称去掉首尾空白后须为 1–12 个 Unicode 字符，同一人清单内名称唯一。名称不合法、重名或达到上限时返回 `BAD_REQUEST`。转动时由客户端等概率选中一个格子，至少需要两个条目。

## 4B. 吹牛骰子（dice）

纯端上玩法，**无业务接口、无数据表、无 proto 消息**：每台手机本地摇骰并只在本机展示点数，叫点与开盅在线下完成，因此不存在玩家间点数同步。后端 `internal/modules/dice` 仅实现 `modules.Module`，让 `GET /v1/modules` 下发入口与版本（entryPath `/modules/dice/pages/index`）。

骰子数量 1–6（默认 5）与骰盅皮肤（gold/jade/cinnabar/midnight，默认 gold）保存在本机 storage，key 分别为 `linzhouji_dice_count`、`linzhouji_dice_skin`，脏值回落默认。酒局详情页进行中的房间展示快捷入口，URL 携带 `room=<房号>` 仅用于返回本局，不产生服务端关联。

页面使用手机加速度计检测晃动并触发摇骰，同时保留中央摇骰按钮作为无传感器或未授权时的操作方式；摇动时播放本地音效 `static/audio/dice-rattle.mp3`。骰子落定后，用户按住骰盅向上拖动开盅、向下拖动盖好，不提供独立的开盅按钮。视角为斜上方俯视桌面，骰子与骰盅只在端上渲染。

## 5. WebSocket

- 握手：`wss://mingli.bond/linzhouji/ws?token=<JWT>`，nginx 需透传
  `Upgrade/Connection` 头
- 鉴权失败：HTTP 401 拒绝升级；鉴权通过后进入事件循环

客户端上行（`ClientEvent` JSON）：

```json
{ "subscribeRoom": { "roomCode": "ABC234", "snapshotVersion": 12 } }
{ "heartbeat": {} }
```

服务端下行（`ServerEvent` JSON）：

```json
{ "type": "drink_record_added", "roomCode": "ABC234",
  "version": 13, "ts": 1796810000,
  "payloadJson": { "...": "DrinkRecord 字段" } }
```

连接约定：

- 一个连接可订阅多个房间（多次 subscribe），退房/关房自动退订
- 服务端 25s 发一次 ping，客户端 30s 无消息发 heartbeat；连续失败由客户端重连
- 收到事件先比对 `version`：不连续立即 `GET /rooms/{code}` 全量对账

## 6. 错误码表（apperr）

| code | HTTP | 触发场景 |
| --- | --- | --- |
| `BAD_REQUEST` | 400 | 请求体非法、必填字段缺失 |
| `UNAUTHORIZED` | 401 | 缺/坏 token，WS 握手失败 |
| `WX_LOGIN_FAILED` | 401 | code2session 失败（code 失效/凭证配置错误） |
| `QR_UNAVAILABLE` | 503 | 未配置微信凭证，小程序码服务不可用 |
| `FORBIDDEN` | 403 | 角色不足、admin 越权管 admin |
| `NOT_FOUND` | 404 | 通用不存在（如未开启的 dev-login 端点） |
| `ROOM_NOT_FOUND` | 404 | 房间号不存在或已关房 |
| `MEMBER_NOT_FOUND` | 404 | 记分目标不在房间 |
| `DEBT_NOT_ALLOWED` | 422 | 关欠账后试图打成负余额 |
| `INVALID_DELTA` | 422 | delta 为 0 或超范围 |
| `ROOM_FULL` | 422 | 成员上限（v1 限 50 人） |
| `RATE_LIMITED` | 429 | 单用户写操作限流（10 次/秒） |
| `RECORD_REVOKED` | 409 | 流水已撤销，重复操作 |
| `INTERNAL` | 500 | 未预期错误，带 request_id |

## 7. 版本与兼容

- URL 带 `/v1`，破坏性变更走 `/v2` 并行；字段只增不删，废弃字段保留一个版本周期
- proto 与 JSON 字段同名（camelCase），客户端 TS 类型由契约文档手写维护，
  规模上来后接 buf 自动生成
