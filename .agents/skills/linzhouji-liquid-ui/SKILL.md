---
name: linzhouji-liquid-ui
description: 为麟州集 uni-app H5/微信小程序维护浅色绿系 Liquid Glass 界面，覆盖叠层玩法卡片、公共卡片、底栏、弹层、输入与按钮。
---

# 麟州集 Liquid Glass

参考 ai-mingli 的 `apps/web/app/globals.css` 中 `.liquid-glass`（半透明背景、背景模糊、渐变边缘、内高光）与 `docs/prompts/HOME_STYLE_PROMPT.md`（单一焦点、克制留白、移动优先）。该检出没有独立 Liquid SKILL.md；本文件把其中适合 uni-app 的规则收口，不能声称复用了不存在的 skill。

## 视觉规则

- 保留麟州集浅色绿系，背景用淡绿/暖白柔光；字体与账目必须清楚。Liquid 是材质，不意味着把页面改成深空风格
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

## 验证

执行前端类型/现有单测、H5 和小程序构建；本机微信原生 WXSS 校验通过才说明样式可编译。视觉/手势需要实际界面验证，控制工具不可用时如实记录，不能把构建当成真机验收。同步更新 changelog/ 和根目录索引。
