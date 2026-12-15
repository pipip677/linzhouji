# 微信登录与用户资料

## 用户可见变化

- 小程序“我的”页面使用微信 `chooseAvatar` 选择头像、`type="nickname"` 填写昵称；空昵称拒绝提交，头像仅在微信回调返回后接收
- `wx.login()` 只把临时 code 发到服务端，服务端通过 `jscode2session` 换 openid 并签发现有 JWT
- 头像通过 `wx.uploadFile` 上传到自有 Go 服务，重新编码为 JPEG/PNG 后保存为永久 URL；临时 `wxfile://` 路径不会进入数据库
- H5/开发端继续使用原有 dev-login，资料接口与小程序共用同一 JWT 用户身份
- 麻将页头像改走同一上传与资料保存接口，取消把临时路径作为永久头像缓存的做法
- 新增微信登录项目 skill，记录 API 选择、身份边界、内容检测行为、凭证与合法域名配置
- 变更记录移入 `changelog/`，根目录保留索引；同步更新协作规范与 PR 模板

## 数据与部署影响

- 新增 `PUT /v1/me`、`POST /v1/me/avatar` 和公开 `GET /v1/avatars/{filename}` 接口
- 头像文件保存在 `LINZHOUJI_AVATAR_DIR`，默认是 SQLite 文件同级 `avatars/`；生产容器应挂载到 `/data/avatars`
- `LINZHOUJI_WX_APP_SECRET` 为规范配置名，兼容旧的 `LINZHOUJI_WX_APPSECRET`；AppSecret 只放服务端环境变量
- nginx 头像上传请求体上限设置为 3 MiB，应用层限制图片文件 2 MiB、4096×4096
- 沿用现有 users 表，无新增 SQL 迁移；头像与数据库一起备份，旧头像文件暂保留
- 重复登录保留省略的资料，并发首次登录复用同一 openid 用户；微信失败响应不暴露 AppSecret 或带凭证 URL
- 微信后台 request/uploadFile/downloadFile 合法域名均需配置；现网启用新资料功能须部署本分支后端与 nginx 配置

## 验证

- `make check`：Go vet 与全部包 race 测试通过
- `npm run check`：前端类型检查与 28 项测试通过
- `npm run build:mp-weixin`：小程序构建通过，28 个 WXSS 文件通过微信原生编译
- `npm run build:h5`：H5 构建通过
- 开发者工具实际导入 `/Users/sunan/go/src/linzhouji/frontend/dist/build/mp-weixin`，AppID `wx22e3ba3fed4c96bc`、基础库 3.18.1；资料弹层显示、输入与空昵称校验正常，微信昵称候选栏显示
- 真实 `POST https://mingli.bond/linzhouji/api/v1/auth/wx-login` 返回 200，登录身份建立成功；线上旧后端的 `PUT /me` 返回 405，故本次未宣称现网资料保存或真机上传通过。新版后端 HTTP 测试已覆盖上传、保存、图片重启后读取及用户隔离
