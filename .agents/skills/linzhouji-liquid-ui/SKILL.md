---
name: linzhouji-liquid-ui
description: 为麟州集 uni-app H5/微信小程序维护浅色绿系 Liquid Glass 界面，覆盖叠层玩法卡片、公共卡片、底栏、弹层、输入与按钮。
---

# 麟州集 Liquid Glass

参考 ai-mingli 的 `apps/web/app/globals.css` 中 `.liquid-glass`（半透明背景、背景模糊、渐变边缘、内高光）与 `docs/prompts/HOME_STYLE_PROMPT.md`（单一焦点、克制留白、移动优先）。该检出没有独立 Liquid SKILL.md；本文件把其中适合 uni-app 的规则收口，不能声称复用了不存在的 skill。

## 视觉规则

- 保留麟州集浅色绿系，背景用淡绿/暖白柔光；字体与账目必须清楚。Liquid 是材质，不意味着把页面改成深空风格
- **首页主推玩法卡统一绿色体系**（drink/mahjong/dice 都用 `forest` 或既有 `sage`）。
  不要因为某个玩法的独立页面是深色（如骰子酒桌），就给首页卡片另造深蓝/黑金主题；
  独立玩法页的沉浸风格不能反过来破坏首页设计一致性，除非用户明确要求
- 卡片、底栏和弹层采用透明渐变、细亮边、顶部内高光与柔和投影；背景模糊只用于这些有限区域，不在整个滚动页面叠加多层 blur
- 首页前层卡片保持较实的底色与清楚的动作，后层错位缩小、露出足够面积，只显示材质与拖动纹理，不显示「下一张」或玩法名
- 只对按钮等真实操作控件做轻微按压缩放；不要让表单、弹层、账单整体随点击缩放
- 所有状态从公共 token 与组件演进；保留 tabs 的 switchTab 路由和房间规则，不因视觉改动改变业务行为

## 双端实现

- 视觉 token 在 `frontend/src/components/ui/theme.css`；公共组件使用 `ui-theme`，沿用已验证的 CSS @import 引入
- CSS 使用明确 class，禁止通配选择器；微信组件内避免属性/标签选择器决定样式
- ai-mingli 的 mask-composite 渐变边缘用普通边框、渐变背景与 inset 阴影适配；避免引入 WebGL/SVG 滤镜或新 UI 框架
- backdrop-filter 同时写 WebKit 前缀；即使不支持模糊，基础底色、边框与文字对比也应完整可用
- CSS 动态 transform 仅用 px，rpx 放静态样式中由 uni 编译，避免 H5 动态样式出现无效单位
- 不对麻将内部独立页面做全局覆盖，仅修改显式公共组件与 ui-theme

## 踩坑清单（2026-12-16 首页卡片返工）

### 1. 给公共组件加主题时，漏改的不只是颜色

`UiFeatureCard` 的 padding、圆角、`overflow: hidden`、定位和阴影原本只写在
`.feature-card.forest, .feature-card.sage` 这组**结构选择器**里。新增 `midnight` 时
只写了颜色/按钮/预览态，结果卡片直角、内容贴边、按钮满宽。

规则：

- 新 tone 必须同时检查基础结构、`is-preview`、grip、dot、action 等所有按主题分支的规则；
  先 grep 现有主题名，逐项确认，而不是只看颜色。
- 更稳妥的做法是**不新增 tone**，复用 forest/sage。本次最终已删除 midnight；
  若以后确需新增，把结构样式抽到不带主题的公共选择器，主题只覆盖颜色变量。

### 2. 自定义组件宿主不是普通 view：两列被挤成一列

「更多聚会方式」里直接给 `UiCard` 设置
`flex: 0 0 calc(50% - 10rpx); padding: 28rpx 24rpx`。编译后类落在
`<ui-card class="tool-card">` **宿主节点**上，全局
`view, text, button, input { box-sizing: border-box }` 管不到这个自定义组件宿主；
宿主按 content-box 计算，外宽 = 50% - 10rpx + 48rpx，两张卡超过一行，第二张换行。
内层 `.ui-card` 自己还有 32rpx padding，又造成双重内边距。

固定写法：

```html
<view class="tool-grid">
  <view v-for="m in modules" :key="m.id" class="tool-cell">
    <UiCard class="tool-card">...</UiCard>
  </view>
</view>
```

```css
.tool-cell { flex: 0 0 calc(50% - 10rpx); min-width: 0; }
.tool-card { width: 100%; } /* 不再给宿主设列宽和 padding */
```

推广：凡是对 `UiCard`/`UiButton`/`UiInput` 等自定义组件做 flex 子项、宽度计算、
margin/padding 或定位，优先在外面包一层普通 `view` 承担布局，组件自身只负责外观。
H5 与小程序的宿主盒模型可能不同，不能只凭 H5 判断。

### 3. 小程序布局异常要检查编译产物

构建后可直接看
`frontend/dist/build/mp-weixin/pages/index/index.wxml` 与同名 `.wxss`，确认 class
到底落在普通 `view` 还是 `<ui-card>` 宿主、flex-basis 编译成什么。
`npm run build:mp-weixin` 通过只代表语法/编译成功，不代表两列布局正确。

### 4. H5 本地预览的两个假象

- `src/manifest.json` 的 H5 base 是 `/linzhouji/`。直接把 `dist/build/h5` 挂到
  `http://127.0.0.1:<port>/` 会因请求 `/linzhouji/assets/...` 404 而**白屏**。
  要在静态根目录下放 `linzhouji/` 目录（或软链）再访问 `/linzhouji/`。
- H5 有原生导航栏，`100vh` 会高出可视区域。全屏玩法页使用
  `min-height: calc(100vh - var(--window-top, 0px))`（小程序中该变量为 0），
  并为底部按钮保留 `env(safe-area-inset-bottom)`。
- 无头 Chrome 的 `--window-size=390,844` 可能受最小窗口宽度限制，截图里出现右侧裁切；
  真要量尺寸时用 CDP `Emulation.setDeviceMetricsOverride` 设 mobile/390 宽，
  不要把最小窗口造成的 500px 布局当成页面 bug。**用户已明确不要截图时跳过截图验证。**

### 5. 核心玩法道具要做视觉打磨，不能只交功能

骰盅第一版只是直筒渐变 + 腰带，用户明确反馈「稍微好看一点，最好可以选杯子」。
后续补上椭圆杯口/内壁、竖向高光、底部弧面与投影、腰带徽记，并提供流金/翡翠/
朱漆/玄铁四款皮肤。教训：参考图里的核心道具就是界面主角，不能用一个普通矩形
凑合；至少要有体积感、材质高光和状态反馈（摇动/揭开），并把外观选择放进设置、
持久化到本机。皮肤用 CSS 变量实现，避免为每种外观引入图片资源。

### 6. WXSS 只用稳妥的 CSS 子集

曾在杯身光晕里使用 `color-mix(in srgb, ...)`，考虑小程序基础库兼容性后改成普通
`rgba()`。不要在未验证的情况下使用 color-mix、复杂 mask-composite 等新特性；
渐变、flex、grid、transform、rgba 等已在项目中验证的优先。

## 首页新增模块的入口清单

新增玩法只加页面和后端注册还不够，首页至少核对：

1. `frontend/src/pages.json` 注册页面路径；
2. `pages/index/index.vue` 的 `MODULE_ENTRY`；
3. `featureModules`（主推轮播）或 `otherModules`（更多玩法网格）的归类；
4. `FEATURE_COPY`（主推卡文案/tone）或 `TOOL_COPY`（网格描述/行动文案）；
5. 后端 `cmd/linzhouji/main.go` 的 `entryPaths[moduleID]` 与模块清单。

主推轮播与「更多玩法」可以同时保留同一模块（骰子就是如此），不要误以为进了轮播
就必须从网格排除。

## 验证

执行前端类型/现有单测、H5 和小程序构建；本机微信原生 WXSS 校验通过才说明样式可编译。视觉/手势需要实际界面验证，控制工具不可用时如实记录，不能把构建当成真机验收。同步更新 changelog/ 和根目录索引。
