# Agent skill 沉淀：本次开发事故与排查纪律

## 用户可见变化

- 无直接界面变化。本次把头像上传误判、首页卡片主题/布局返工、PR 合并后误推分支、shell 反引号执行、CI 空响应等真实错误写入项目 skill，避免后续会话重复踩坑。

## 数据与部署影响

- 无代码、协议、数据库、环境变量与部署变化。
- 新增 `.agents/skills/linzhouji-delivery/SKILL.md`，并在 `AGENTS.md`、`CLAUDE.md` 的强制流程中挂上入口。
- `linzhouji-wechat-login` 增加「没有 errMsg/有效 JWT 实测不得断言域名根因」「`/v1/me/` 子树 401 不代表路由存在」「带 token 的端到端头像探测会创建测试用户与文件」等排查纪律。
- `linzhouji-liquid-ui` 增加主题变体必须覆盖公共结构选择器、自定义组件宿主盒模型导致两列变单列、H5 base 与 `--window-top`、WXSS 避免未验证的新 CSS、首页模块入口清单等规则。

## 验证

- 仅文档与协作规范变更，未改前后端代码，无需重新跑 `make check` / `npm run check`。
- 已人工核对 AGENTS/CLAUDE 中链接指向的文件均存在；提交前检查 `git diff --check`。
