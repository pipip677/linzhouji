# 2026-12-28 首页更多聚会方式改为固定两列

## 用户可见变化

- 首页「更多聚会方式」下的「吹牛骰子」和「今天吃点甚」固定并排展示，不再受 flex 宽度与自定义组件宿主计算影响而上下堆叠。
- 保留现有 Liquid Glass 卡片样式、文案、点击区域和入口路由。

## 数据与部署影响

- 仅调整首页布局：将 `.tool-grid` 从 flex 换行为显式两列 CSS Grid，并为列单元补充 `min-width: 0`。
- 无接口、数据或迁移影响；合并 main 后随 H5 自动部署，小程序包需本机构建后上传。

## 验证

- `npm run check` 通过：vue-tsc 与 46 个前端单测全部通过。
- `npm run build:h5` 通过，H5 编译 CSS 已生成 `grid-template-columns: repeat(2, minmax(0, 1fr))`。
- `npm run build:mp-weixin` 通过，微信原生 WXSS 编译通过（34 个文件）；构建产物中的 `.tool-cell` 位于 `.tool-grid` 普通 `view` 内，两列规则完整保留。
