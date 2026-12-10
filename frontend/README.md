# 前端（uni-app · Vue3 + TS）

一套代码双端编译：微信小程序（主）+ H5（测试/分享）。本目录在骨架阶段只放
规划，工程初始化命令如下，执行后即产生完整 node 工程。

## 1. 初始化

```bash
# 需 Node 18+，npx 拉取官方 vue3-ts 模板
npx degit dcloudio/uni-preset-vue#vite-ts .
npm install
# 微信端：npm run dev:mp-weixin，用微信开发者工具导入 dist/dev/mp-weixin
# H5 端：npm run dev:h5
```

## 2. 目录约定（强制按模块分目录，见 WORKFLOW 第 4 节）

```
src/
├── pages/                   # 仅平台级页面：模块广场、我的
│   ├── index/index.vue      # 模块广场：GET /v1/modules 驱动，未上线显示敬请期待
│   └── mine/index.vue       # 我的：昵称头像、我参与的房间
├── modules/                 # 业务模块，与后端 internal/modules 一一对应
│   └── drink/               # 喝酒记分模块，自包含、禁止被其他模块直接 import 内部
│       ├── api.ts           # 本模块 HTTP/WS 调用，类型对齐 proto
│       ├── store.ts         # pinia 模块状态
│       ├── components/
│       │   ├── ScoreBoard.vue   # 成员余额表（瓶/个换算展示）
│       │   ├── RecordDialog.vue # 记分弹层（仅 owner/admin 可操作）
│       │   └── RankCards.vue    # 喝最多/欠最多/酒王/总进度
│       └── pages/
│           ├── join.vue    # 进房：wx.scanCode 扫码 / 手输 6 位房间号
│           └── detail.vue  # 房间主页：记分板、统计卡片、流水/审计 Tab
├── api/                     # 仅跨模块公共客户端（JWT 注入、错误信封）
├── components/              # 仅跨模块公共组件
├── realtime/                # WS 公共客户端：订阅、心跳、版本对账、重连
├── store/                   # 平台级 pinia（auth、当前房间）
└── utils/
```

新模块 = 新建 `src/modules/<name>/` 自包含目录 + 在模块广场注册一次，
不修改其他模块目录，从结构上避免并行开发的合并冲突。

## 3. 双端差异（条件编译）

| 能力 | 微信小程序 | H5 |
| --- | --- | --- |
| 进房 | `wx.scanCode` 扫小程序码 + 手输 | 仅手输房间号（JSSDK 扫码留后续） |
| 登录 | `wx.login` → `/v1/auth/wx-login` | 昵称+设备 ID 临时账号，不可当房主 |
| WS | `wss://` 直连 | 同左，浏览器原生 WebSocket |
|  API 基址 | `https://mingli.bond/linzhouji/api/v1` | 同左 |

## 4. 实时性约定（与后端 ARCHITECTURE.md 第 3 节对齐）

1. 进房先 GET 快照，再 WS subscribe
2. 收到事件比对 `version`，不连续立即重新 GET 快照
3. 30s 无任何消息主动拉一次快照兜底
4. WS 断开指数退避重连，重连成功后重新订阅当前房间

## 5. 首个验收场景（drink 模块端到端）

房主开房（20 个=1 瓶、允许欠账）→ 两人扫码进房 → 房主给成员 +3、+18 →
界面显示「1 瓶 1 个」→ 再 -1 触发欠账卡片「欠 1 个」→ 普通成员看不到记分按钮
→ 切到日志 Tab 能看到每条操作人和时间 → 杀进程重进分数一致。
