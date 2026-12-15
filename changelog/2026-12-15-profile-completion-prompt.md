# 进入小程序引导补全资料与头像上传诊断

## 用户可见变化

- 进入小程序时静默 `wx.login` 建立身份，若头像或自定义昵称未完善，首页自动弹出「编辑个人资料」底部弹层；每次冷启动至多引导一次，关闭后本次运行不再打扰，仍可在「我的」页手动编辑
- 微信 2022 年后已下线静默获取头像昵称，弹层继续使用唯一合规的 `button open-type="chooseAvatar"` 与 `input type="nickname"`，需要用户点一下授权
- 头像上传在真机失败时不再笼统提示「请检查连接」：区分「小程序后台未配置 uploadFile 合法域名」「上传超时」「断网」三种文案，原始 `errMsg` 同时打到 console 便于真机调试
- `User` 新增派生字段 `profileCompleted`：已上传自有头像且昵称非系统默认「成员」时为 true，纯计算字段、不入库

## 数据与部署影响

- proto `User` 新增 `bool profile_completed = 4`（字段只增不删，旧客户端忽略该字段不受影响）；无数据库迁移
- 本次真机上传失败的根因是微信后台域名配置：request 与 uploadFile 是两份独立合法域名名单，只配 request 时 `wx.uploadFile` 在客户端直接被拦截（无 HTTP 状态码、服务器无日志）。需在小程序管理后台给 uploadFile/downloadFile 合法域名补上 `https://mingli.bond`，详见 `docs/DEPLOY.md` 新增的「头像上传真机失败排查」
- 后端需随本分支部署；nginx 与头像目录配置不变

## 验证

- `cd backend && make check`：vet 与全部包 race 测试通过，auth 包新增 `TestProfileCompleted`、`TestProfile_CompletionFlag`
- `npm run check`：vue-tsc 通过，32 项测试通过（新增 `src/api/request.test.ts` 4 项，覆盖上传成功、401 清 token、域名名单、超时/断网文案）
- `npm run build:mp-weixin`：小程序构建通过，29 个 WXSS 文件通过微信原生编译
- `npm run build:h5`：H5 构建通过
- 线上探测：未认证 `POST /linzhouji/api/v1/me/avatar` 返回标准 401 信封、`GET /modules` 返回 200，排除服务端路由故障
