# 麟州集前端（uni-app · Vue3 + TS）

一套代码双端编译：**微信小程序**（主）+ **H5**（测试/分享）。
品牌名「麟州集」，工程标识与后端 `linzhouji` 对齐。

微信开发者工具的项目导入、AppID、开发监听、智能体接入和排错流程，统一见 [项目 skill](../.agents/skills/linzhouji-wechat-devtools/SKILL.md)。后续开发者可直接按该文档操作。

## 1. 环境与命令

Node 18+（本机 Node 25 验证通过），包管理用 npm：

```bash
npm install
npm run dev:h5           # H5 本地开发
npm run dev:mp-weixin    # 微信小程序开发，产物 dist/dev/mp-weixin 用微信开发者工具导入
npm run build:h5         # H5 生产构建 → dist/build/h5
npm run build:mp-weixin  # 小程序生产构建 → dist/build/mp-weixin
npm run check            # vue-tsc 类型检查 + vitest 单测（CI 同款）
npm run test             # 仅跑 vitest
```

> 依赖锁定注意：`@types/node` 用 package.json `overrides` 锁到 20.x，
> 否则最新版用了 TS5 语法，与模板的 TypeScript 4.9 冲突。
> vitest 用独立 `vitest.config.ts`（不加载 uni 插件，纯函数测试）。

## 2. 目录结构（WORKFLOW 第 4.3 节分层）

```
src/
├── config/            # API/WS 基址，VITE_ 环境变量注入
├── api/               # 跨模块公共 HTTP 客户端（JWT 注入、错误信封、401 清 token）
├── types/api.ts       # 与后端 proto/linzhouji/v1 对齐的 TS 类型
├── store/auth.ts      # 平台级登录状态（轻量 composable，无额外状态库）
├── modules/           # 业务模块，与后端 internal/modules 一一对应，自包含
│   ├── auth/          #   登录（wx.login / dev-login）
│   ├── room/          #   房间生命周期、历史、地点、分享、小程序码、scene 解析
│   └── drink/         #   喝酒记分：api、domain 纯函数（瓶个换算）
├── pages/             # 平台级页面
│   ├── index/         #   模块广场（GET /modules 驱动，未上线显示敬请期待）
│   ├── room/join      #   进房：手输房号 + 扫码，scene 冷启动解析
│   ├── room/detail    #   房间详情：按成员累计总账单、划瓶横线、右上角操作日志、统计卡片
│   └── mine/          #   我的房间：跨模块历史、类型/日期/房号筛选
├── components/        # 跨模块组件：ui/ 公共界面组件、房间邀请二维码卡片
├── App.vue            # 启动回查登录态
├── pages.json         # 路由与导航样式
└── manifest.json      # 应用配置（mp-weixin.appid 已配置，应用名麟州集）
```

模块内部文件不被其他模块直接 import；跨模块只走 `api/`、`store/` 与 `types/`。

## 3. 双端差异（条件编译）

| 能力 | 微信小程序 | H5 |
| --- | --- | --- |
| 进房 | `uni.scanCode` 扫房间码 + 手输 | 手输房号；手机相机可扫邀请卡 H5 二维码 |
| 登录 | `uni.login` → `/v1/auth/wx-login` | dev-login 临时账号（后端开关） |
| API | `https://mingli.bond/linzhouji/api/v1` | 同左 |
| WS | `wss://`（realtime 分支接入） | 同左 |

条件编译写法见 `store/auth.ts`：平台差异在函数体内单次赋值，
保证 vue-tsc（不识别条件编译注释）不报重复声明。

## 4. 当前范围与下一步

已落地：工程初始化、HTTP 基础设施、类型契约、auth/room/drink 三个模块的
API 封装、瓶个换算纯函数、房间邀请二维码（官方小程序码优先、H5 二维码兜底）、
跨模块“我的房间”历史与类型/日期/房号筛选，H5 与小程序双端构建通过。

本次新增：房主手动添加成员、邀请链接与微信分享、owner/admin 加减分弹层；
主页、我的房间及喝酒记分页使用公共浅色墨绿组件，麻将页面保留现有 UI。

下一步：WS 实时刷新、canvas 战报分享图、
pinia 引入评估（当前 composable 够用）。

房主/管理员可在房间列表或酒局详情结束本局，历史账单及操作日志继续保留。
「我的」支持点击摘要数字筛选及全部/进行中/已结束状态筛选，喝酒历史会读取全部分页。
创建酒局前提示上次同桌成员及欠酒；沿用上次手动成员再开一局时创建新房号，初始分为 0。
点击提醒中的成员可打开上一局账单并定位对应成员列；真实好友需要重新加入新局。
登录初始化优先恢复已有 token 对应身份，并发页面共享恢复/登录请求。


## 5. 公共 UI 组件

`src/components/ui/` 提供跨模块界面组件，显式引入即可复用，不依赖喝酒业务。
`theme.css` 仅作用于 `.ui-theme` 容器，页面底色为白色，输入区使用独立 inset 色值，卡片圆角通过公共 token 控制；不覆盖 `App.vue` 或旧麻将主题。
首页喝酒与麻将入口统一使用 `ui-feature-card.vue`；房间历史只从底部「我的」进入。

| 组件 | 用途 | 主要参数 |
| --- | --- | --- |
| `ui-page.vue` | 页面容器、移动端留白与可选底部导航 | `activeTab`（home/mine，可省略） |
| `ui-feature-card.vue` | 玩法入口大卡片，插画使用 art 插槽 | `title`、`eyebrow`、`description`、`actionText`、`tone`（forest/sage）、`disabled` |
| `ui-card.vue` | 卡片 | `tone`（default/primary/soft/warm）、`compact` |
| `ui-button.vue` | 操作按钮，支持微信分享 | `variant`、`size`、`loading`、`disabled`、`openType` |
| `ui-input.vue` | 输入框与标签 | `v-model`、`label`、`maxlength`、`monospace` |
| `ui-avatar.vue` | 头像或名字首字 | `name`、`src`、`size`、`tone` |
| `ui-badge.vue` | 角色、状态标签 | `tone`、`dot` |
| `ui-sheet.vue` | 底部操作弹层 | `title`、`description`、`busy`、`scrollable`、`close` 事件 |
| `ui-empty.vue` | 空数据、加载或错误反馈 | `title`、`description`、操作插槽 |

```vue
<UiPage>
  <UiCard>
    <UiInput v-model="nickname" label="成员名字" />
    <UiButton :loading="saving" @click="save">保存</UiButton>
  </UiCard>
</UiPage>
```

麻将未来改版时可以按页面逐步引入这些组件，本次不修改其页面或全局样式。


喝酒总账单按完整历史流水生成累计值，例如 `8 → 16 → 24`，主动划掉一瓶（20 个）后显示横线和结余 `4`，继续加 3 则显示 `7`。普通冲减与划瓶使用独立类型；右上角操作日志保留操作人、时间和撤销标记。读取期间核对房间版本，避免并发记分导致汇总与账单不同步。


微信小程序 AppID 已在 `src/manifest.json` 的 `mp-weixin.appid` 配置为 `wx22e3ba3fed4c96bc`。开发者工具导入 `dist/build/mp-weixin`（生产构建）或 `dist/dev/mp-weixin`（开发监听），后端服务选择「不使用云服务」。编译会将该 AppID 写入生成的 `project.config.json`，不需要手工维护编译产物。服务端微信登录仍需通过环境变量配置相同 AppID 及对应 AppSecret。


小程序构建会自动检查 WXSS 通配选择器和公共主题是否进入产物；本机已安装微信开发者工具时，还会调用其原生 WXSS 编译器验证全部样式。Linux CI 运行静态兼容检查。可在前端目录单独运行 `node scripts/check-wechat-styles.mjs`，避免仅凭 uni 编译通过就误判微信运行正常。
