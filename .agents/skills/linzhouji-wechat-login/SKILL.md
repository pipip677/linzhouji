---
name: linzhouji-wechat-login
description: 为麟州集维护微信小程序登录、头像昵称填写和自有 Go 服务端资料持久化；排查 wx-login、头像上传或微信凭证配置失败时使用。
---

# 麟州集微信登录

沿用 uni-app Vue3/TypeScript、Go `internal/auth`、SQLite users 和 JWT。小程序收集资料并拿 code，服务端负责身份识别与持久化；禁止另建云服务或本地 uid。

## 实现位置

- `frontend/src/store/auth.ts`：共享登录、恢复原 token、保存资料后刷新用户状态
- `frontend/src/modules/auth/api.ts`：微信登录、头像上传与资料保存顺序
- `frontend/src/modules/auth/components/profile-sheet.vue`：“我的”资料填写弹层
- `frontend/src/modules/mahjong/api.ts`：复用公共 auth store 保存头像，禁止缓存临时头像作为永久资料
- `backend/internal/auth/`：server 解析 HTTP，service 编排身份与资料，store 写 SQL，avatar_store 保存图片
- `proto/linzhouji/v1/platform.proto`、`docs/API.md`：先维护契约，再改实现

## 正确链路

1. `button open-type="chooseAvatar"` 的回调拿临时头像路径；`input type="nickname"` 收集昵称。基础库至少 2.21.2，建议使用 2.24.4 以上版本；检测不通过可能没有头像回调或昵称被清空，禁止用旧缓存回填绕过清空结果
2. `uni.login({provider:'weixin'})` 编译为微信登录并取得 code，`POST /v1/auth/wx-login` 提交 code。服务端用 AppID/Secret 调 `https://api.weixin.qq.com/sns/jscode2session`，按 openid 查建用户、签发 JWT；openid、session_key、AppSecret 均不下发
3. 使用 JWT，通过 `uni.uploadFile`（小程序端对应 `wx.uploadFile`）上传头像到 `POST /v1/me/avatar`，字段名 `file`。服务端验证文件并持久保存，返回自有域名 `avatarUrl`
4. `PUT /v1/me` 保存昵称和上传后的永久 URL。身份只从 JWT 取，不能接受客户端 openid/userId 指定身份；上传失败不得将临时路径写进资料

| 检查项 | 正确做法 | 避免 |
| --- | --- | --- |
| 头像昵称 | chooseAvatar + type="nickname" | wx.getUserInfo、open-data 代替收集 |
| 身份 | wx.login → Go → jscode2session | 前端自行取得或生成 openid |
| 头像 | 临时文件上传 → 永久 URL → users | 将 wxfile:// 等临时路径直接入库 |
| 微信端点 | sns/jscode2session | 公众号 sns/userinfo |
| 再次登录 | 保留已有用户及省略的资料 | 静默切 dev-login、默认资料覆盖 |

产品提出「进入小程序就获取头像昵称」时，不能承诺静默拿到：2022 年后
`getUserProfile`/`getUserInfo` 不再返回真实头像昵称。当前落地方式是启动时静默
`wx.login` 建号/恢复身份，`User.profileCompleted=false`（无头像或昵称仍是默认
「成员」）时首页自动弹出资料 sheet，每次冷启动至多引导一次；用户关闭后不反复打扰。
不要用硬编码「昵称 == 成员」在前端判断，也不要把微信返回的灰色默认头像当成已完善。

## 配置与排查

`LINZHOUJI_WX_APPID` 与 manifest 的小程序 AppID 一致；Secret 使用服务端 `LINZHOUJI_WX_APP_SECRET`，兼容旧名 `LINZHOUJI_WX_APPSECRET`。只检查变量是否存在及脱敏微信错误码，不读取或打印 Secret 的值。网络错误可能包含带凭证的 URL，不能直接返回客户端。

`LINZHOUJI_PUBLIC_API_URL` 是外部 API 根地址，不带 `/v1`；`LINZHOUJI_AVATAR_DIR` 默认与 SQLite 同级的 `avatars/`，容器为 `/data/avatars`，备份需包含图片。头像目前接受不超过 2 MiB、4096×4096 的 JPEG/PNG，nginx 需允许 3 MiB 请求体。

微信后台 request/uploadFile/downloadFile 合法域名均配置 `https://mingli.bond`；开发者工具“不校验域名”不能替代真机验证。正式环境关闭 dev-login。

## 排查纪律：没有证据不要把「域名没配」当结论

2026-12-15 真机头像上传失败时，曾仅凭「普通 request 正常、uploadFile 失败、
未认证 POST `/me/avatar` 返回 401」就判断是 uploadFile 合法域名缺失。后来带有效 JWT
实测上传 200，且微信后台截图显示四类域名早已配置；最初的根因并未被证实。

必须遵守：

1. **未认证 401 不能证明路由存在**。`main.go` 把整个 `/v1/me/` 子树都挂在鉴权中间件后，
   `/v1/me/avatar` 和一个不存在的 `/v1/me/nonexistent` 用坏 token 都会返回 401。
   要验证路由是否部署，必须带有效 token 走完整业务链路，或查启动日志/路由注册。
2. 先用 upload fail 回调里的 `errMsg` 区分：
   - `url not in domain list`：才是域名白名单/缓存问题；
   - `timeout`：网络或服务端耗时；
   - 有 HTTP 状态码：看状态码与错误信封（413 请求体、400 图片、401 token 等）。
   没有真机 errMsg 时，只能给可能原因和下一步，不要下定论。
3. 测试环境若开启 `LINZHOUJI_DEV_LOGIN=1`，可用 dev-login 拿 JWT 做端到端探测：
   上传一张合法的小 PNG → `PUT /me` 保存返回的 avatarUrl → 免认证 GET 头像。
   这能一次验证路由、multipart、图片编码、avatar 目录、静态读取和鉴权。
   注意：**探测会真实创建 users 行和头像文件**，用专门的测试昵称，记录 user id/文件，
   能清理就清理，不要反复创建；生产环境禁止用 dev-login 探测。
4. 微信后台 request/uploadFile/downloadFile 是各自独立的名单，配置后也可能有客户端缓存；
   让用户彻底杀掉小程序冷启动（开发者工具重新编译）再验证。改配置不等于立即生效。
5. 普通 `wx.request` 与 `wx.uploadFile` 都走 `https://mingli.bond`，但两者域名名单、
   请求体限制和超时表现不同；排查时分层：客户端 errMsg → nginx access/error log →
   应用日志 → 磁盘头像目录，不要只看其中一层。

## 验证与交付

使用隔离 SQLite、临时目录和微信 HTTP mock 覆盖身份复用、资料保留、并发建号、上传失败、外部/其他用户头像拒绝、图片重启后读取及凭证错误脱敏。执行 `backend/make check`、`frontend/npm run check`、H5 与小程序构建；本机原生 WXSS 通过只证明样式可编译，不能写成真实微信登录通过。

真实登录另行在微信开发者工具或真机验证新 code 交换成功、上传与重开后资料保留。没有实际验证时如实记录。变更记录放 `changelog/`，更新根目录索引，按 AGENTS.md/WORKFLOW 的分支和 PR 流程交付。
