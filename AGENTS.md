# 项目协作规范

开发前阅读并遵守 [CLAUDE.md](CLAUDE.md) 与 [docs/WORKFLOW.md](docs/WORKFLOW.md)。

每次功能、修复、UI、协议、数据库迁移、配置、文档或流程改动，必须在同一分支和 PR 更新根目录 [CHANGELOG.md](CHANGELOG.md)。记录最终变化、数据/部署影响与实际验证结果；不能用对话或 PR 描述替代 changelog。提交与合并前核对本轮最终 diff，确保变更日志已同步。


## 项目 skills

涉及微信开发者工具导入、编译、小程序预览或 WXSS/界面排错时，先阅读并使用 [.agents/skills/linzhouji-wechat-devtools/SKILL.md](.agents/skills/linzhouji-wechat-devtools/SKILL.md)。其中记录主检出/工作树与导入目录的对应关系、AppID、开发监听、原生编译验证、软件操作和登录排错边界，供后续智能体与开发者复用。
