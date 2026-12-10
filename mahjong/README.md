# 🀄 麻将记账

麻将记账小程序（开发测试阶段：H5），基于 **uni-app (Vue3 + Vite)**，可一套代码编译 H5 / 微信小程序。

## 规则（已定稿）

- 房间 **2~6 人**，每人**起始分数可调**（默认 100，建房时设置）
- **给分制**：玩家之间只能互相给分，A 给 B 转 10 分 → A −10、B +10，**即时到账**，全程零和
- 分数**只能是整数**；**不可撤销**，记错了只能「反向转一笔」冲正（账始终是平的）
- **龙（大胡）**：给分可勾选「龙」，仅作大胡标记 + 收款人全屏特效，不改变分数；流水金色高亮
- 全员可见流水，随时查账；**自己的分数只在自己手机上可见**，显示在玩家卡片上方（卡片上只有名字和头像）
- 每位玩家都可以改**自己的昵称**（房间页底部「改昵称」或点自己的卡片；房主还能点别人卡片上的「···」改别人）
- 收到分需要点「确定」确认（到账弹窗/龙特效）
- 结束由房主**发起结算**，需**任意一名其他玩家确认**才生效（确认期间暂停记分，房主可撤回）；
  结算按最终分 − 起始分 = 净输赢，自动生成谁给谁多少分的转账明细

## 目录结构

```
src/
  api/            # 数据层：index(适配切换) mock(本地实时服务) cloud(uniCloud 真后端)
  store/          # 全局响应式状态（身份、当前房间、龙特效触发）
  utils/          # 房间码/金额/事件总线/昵称池
  components/     # give-sheet(给分弹层) dragon-effect(龙全屏特效)
  pages/
    index/        # 首页：创建/加入房间
    room/         # 房间：分数面板 + 给分 + 流水 + 到账通知
    settle/       # 结算：分差转账明细 + 结算单
uniCloud-tcb/     # uniCloud 腾讯云环境（云函数 + 数据库）
  cloudfunctions/room/   # 房间云函数（动作与 mock 同名同参）
  database/               # mj_rooms 集合初始化与 schema
tests/            # 逻辑单测 + 无头浏览器端到端
```

## 运行与测试

```bash
pnpm install
pnpm dev:h5        # H5 开发调试
pnpm dev:mp-weixin # 微信小程序（需先配置 appid）
pnpm build:h5      # 打包
pnpm test          # 逻辑单测（mock 61 + 云函数 45）+ 单页端到端（13）+ 双标签页全流程（15）
pnpm test:logic    # 只跑逻辑单测（零和/冲正/起始分/改名权限/结算确认/分差结算，含云函数）
pnpm test:e2e      # 单页端到端（seed 数据渲染/龙特效/结算页）
pnpm test:e2e:duo  # 双标签页真实 UI 流程：A 建房→B 加入→开局→龙给分→B 改昵称→A 发起结算→B 确认→结算页
```

> 注：pnpm 请用环境自带版本配合 `pnpm-workspace.yaml`（放行 esbuild 构建脚本）。

## H5 多人联机怎么测（本地 mock 模式）

同一个浏览器开**两个标签页**：

1. 标签页 A：创建房间（设置人数、起始分数）
2. 标签页 B：输入房间号加入
3. A 给 B 转分 → B 的页面实时收到到账通知；勾选「龙」→ B 的屏幕播全屏龙特效

技术细节：房间状态存浏览器 **localStorage**（跨标签页共享），身份/当前房间存 **sessionStorage**（每标签页一个玩家，模拟不同设备），跨标签页靠 **storage 事件 + 1.5s 轮询**同步，与云端轮询架构一致。注意 uni 的 `getStorageSync` 在 H5 是 localStorage，别用它存身份。

## 接入 uniCloud（上真实后端）

代码已就绪于 `uniCloud-tcb/`，页面无需改动。步骤：

1. 用 HBuilderX 打开本目录，**关联 uniCloud 云空间（腾讯云 TCB）**
2. 初始化数据库：导入 `uniCloud-tcb/database/db_init.json`（建集合 `mj_rooms`），或按 `mj_rooms.schema.json` 手动建集合
3. 右键 `uniCloud-tcb/cloudfunctions/room` → **上传并部署（云端安装依赖）**
4. 改 `src/api/index.js`：`USE_CLOUD` 改为 `true`（H5 端需要 uniCloud 前端网页托管/域名；微信小程序端无需备案）
5. 小程序：`manifest.json` 填 `mp-weixin.appid`，运行 `pnpm build:mp-weixin`（或 `pnpm dev:mp-weixin`），产物在 `dist/build/mp-weixin`；用**微信开发者工具 → 导入项目**选择该目录即可调试/预览（当前为本地 mock 模式，可先纯前端体验全部流程）
6. 联调真后端：按第 4 步切 `USE_CLOUD=true` 后，H5 端需要 uniCloud 前端网页托管/域名；**微信小程序端无需备案**，云函数 `room` 上传部署后即可全员实时联机

设计说明：
- 一房间一文档（`_id` = 4 位房间号），动作 `create / join / get / start / give / reverse / updateStart / rename / kick / settle / restart / leave` 全在云函数内完成，集合权限对 clientDB 全部关闭（仅云函数可写）
- 2~6 人低频写操作，单文档读改写足够；并发需求增大后再拆流水子集合

## 设计说明

- 数据的零和不变式：所有玩家分数之和恒为 `人数 × 起始分`；结算时按此做校验（总输 = 总赢）
- 冲正不删流水：反向转生成新记录并标记 `reverseOf`，原记录保留，账目可追溯
- 到账通知识别：房间页记录 `seen` 已读流水表，仅对新出现的「收账」记录触发通知/特效