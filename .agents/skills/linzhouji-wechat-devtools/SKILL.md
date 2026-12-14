---
name: linzhouji-wechat-devtools
description: 为麟州集 uni-app 项目接入本地微信开发者工具，完成编译产物导入、AppID 核对、模拟器调试及 WXSS/样式兼容排错。用户提到微信开发者工具、小程序导入、预览或小程序运行报错时使用；普通 H5 或 Go 后端改动无需加载。
---

# 麟州集微信开发者工具

## 项目与路径

麟州集使用 uni-app Vue3 + TypeScript，微信开发者工具运行的是编译后的小程序。源码在仓库 `frontend/src/`；后端是既有 Go API，导入时选择「不使用云服务」。

先确认当前仓库根目录、分支和用户工具实际打开的项目目录，避免改了工作树 A 却在工具里运行主检出 B。当前这台 Mac 的主检出是 `/Users/sunan/go/src/linzhouji`，其他机器或工作树以实际路径为准。

| 用途 | 相对仓库根目录的路径 |
| --- | --- |
| 源码 | `frontend/src/` |
| AppID 配置 | `frontend/src/manifest.json` 的 `mp-weixin.appid` |
| 一次性生产构建、直接导入 | `frontend/dist/build/mp-weixin` |
| 开发监听、保存后更新 | `frontend/dist/dev/mp-weixin` |
| 编译后的项目配置 | 对应产物目录里的 `project.config.json` |
| 样式兼容检查 | `frontend/scripts/check-wechat-styles.mjs` |

`dist/` 是生成物，不在里面修业务代码，也不提交生成物；已有 `project.private.config.json` 是开发者工具个人配置，同步产物时保留用户自己的设置。不要为了导入再建一个独立小程序工程。

## 编译与导入

在仓库的 `frontend` 目录执行。依赖尚未安装时先 `npm ci`。

```bash
npm run build:mp-weixin
```

此命令生成 `dist/build/mp-weixin` 并自动检查 WXSS。确认目录内有 `app.json`、`app.js`、`app.wxss` 和 `project.config.json`，读取生成的 `project.config.json` 核对 `appid`。

1. 微信开发者工具扫码登录，选择「小程序 → 导入项目」
2. 目录选本次生成的 `frontend/dist/build/mp-weixin`；本机完整路径为 `/Users/sunan/go/src/linzhouji/frontend/dist/build/mp-weixin`
3. 项目名称「麟州集」，AppID 与 manifest 一致；当前是 `wx22e3ba3fed4c96bc`，后续以仓库配置为准
4. 后端服务选择「不使用云服务」，开发模式选择「小程序」，创建后点击「编译」或按 `⌘R`
5. 确认页面和控制台实际结果，不能把“导入成功”当成“运行成功”

Mac 文件选择框可按 `⌘⇧G` 粘贴目录。若出现 `touristappid`，检查 `mp-weixin.appid` 并重新构建；manifest 顶层 `appid` 是 uni-app 的另一项配置，不要混填。不要只手改生成的 project 配置，否则下次构建会覆盖。

持续开发时改用：

```bash
npm run dev:mp-weixin
```

保持该进程运行，工具应导入 `frontend/dist/dev/mp-weixin`。监听更新的是 dev 目录，已打开 build 目录不会因此更新。切换分支或工作树时重新确认源码、构建来源与工具 `projectpath` 对应一致。

## 智能体操作本地软件

本机应用路径是 `/Applications/wechatwebdevtools.app`。若当前环境提供 CUA，可用 `mcp__cua_repl.js` 的原生应用接口连接：

```javascript
var wxTools = await cua.getApp('/Applications/wechatwebdevtools.app');
```

首次调用只做这一个入口操作，先阅读工具返回的 API 文档与当前窗口状态，再操作。查看窗口中的 `projectpath` 和 `appid`，读取 Console 的具体错误；操作后获取新状态，再决定下一步，不复用旧的元素编号。截图用于确认颜色、图标、圆角、卡片层叠和弹层布局；只读文字树不能证明画面正常。用户切换了界面时重新读取状态。

编译按钮或 `⌘R` 只说明触发了编译，还要等页面、Console 或原生编译器提供结果。结束 CUA 活动时按该工具自身要求发送 completion。没有可用的应用控制工具时，说明已完成的编译/静态验证，并给出用户需要点击的准确步骤，不声称看过模拟器。

有些版本随软件提供 `Contents/Resources/app.asar.unpacked/wechatide-skill/`。若环境已接入其专用工具，按随软件提供的 project-manager、initializer、compiler、debugger 文档操作；不要把文档里的命令名当成当前环境必定可调用的工具。GitHub 扩展登录弹窗与小程序导入、编译无关，无须为调试而授权该扩展。

导入和调试任务默认完成于本地验证；上传、提审、发布按用户实际授权范围执行。

## 验证层次与已有排错经验

`uni build` 成功、微信原生样式编译成功、模拟器正常显示、业务登录成功是不同结果，分别验证与报告。

```bash
npm run check
npm run build:h5
npm run build:mp-weixin
node scripts/check-wechat-styles.mjs
```

最后一个命令可单独复查现有产物；检查 dev 产物时附加 `dist/dev/mp-weixin` 参数。脚本检测通配选择器及公共主题变量；本机安装微信工具时还会调用其 `wcsc` 编译全部 WXSS。Linux CI 没有这个本机编译器时，只能证明静态检查通过。

原生编译器当前位于：

```text
/Applications/wechatwebdevtools.app/Contents/Resources/app.asar.unpacked/node_modules/wcc-exec/wcsc
```

路径或工具版本变化时先核对安装内容与现有检查脚本，不另造一套编译结果判定。

| 现象 | 本项目的定位与处理 |
| --- | --- |
| `score-sheet.wxss ... error at token *` | 曾由 `.direction > *` 引起；使用明确 class 和布局容器，核对生成 WXSS，再运行原生校验 |
| 主题色/圆角消失，出现空的 `theme.css_vue_type_style...js` | 曾因 Vue 外置 `style src` 没有进入小程序样式；公共主题使用 style 内的 CSS `@import`，检查 `ui-page.wxss`、`ui-sheet.wxss` 内确有 `--ui-bg` 和 `--ui-card-radius` 定义 |
| 卡片左边有残留绿块、白色内容盖住背景，看起来像图标乱码 | 先检查组件节点和样式隔离；本项目玩法卡片由自身根 view 绘制背景，UiCard 配合 `virtualHost`、`addGlobalClass` 与 manifest 的 `mergeVirtualHostAttributes`，不要盲目换字体或图标 |
| 属性/标签选择器警告 | 优先用明确 class，结合具体组件处理；例如按钮禁用态用 `is-disabled`，不用组件属性选择器来决定布局 |
| `POST .../auth/wx-login 401` | 这是微信身份交换问题，单独检查服务端响应和对应微信凭证；不是 WXSS 错误，也不能为了显示页面而静默切成另一个临时用户 |

修改公共 UI 时验证相关页面和弹层，保留麻将内部页面的既有外观；不要因为一次兼容修复重写所有模块。

## 微信登录与接口配置

前端 API 配置见 `frontend/src/config/index.ts`，默认请求 `https://mingli.bond/linzhouji/api/v1`。服务端使用：

- `LINZHOUJI_WX_APPID`：应与本次小程序 AppID 一致
- `LINZHOUJI_WX_APP_SECRET`：该 AppID 对应的服务端凭证，仅通过服务器配置提供，不写入前端、skill、日志或提交

导入了真实 AppID 不代表服务端凭证也已配置。登录失败时只核对必要配置、脱敏错误和匹配关系，不在聊天中索取或展示 AppSecret。

微信后台 request 合法域名为 `https://mingli.bond`，socket 合法域名为 `wss://mingli.bond`，详见 `docs/DEPLOY.md`。开发者工具当前“不校验域名”的状态不能替代真机域名配置验证。

## 交付记录

项目改动同步更新根目录 `CHANGELOG.md`，按 `AGENTS.md`、`CLAUDE.md` 和 `docs/WORKFLOW.md` 的分支/检查流程处理。记录实际打开的产物目录、AppID 是否正确、原生校验结果、模拟器观察，以及业务登录是否验证；不要把未验证的登录或真机表现写成通过。
