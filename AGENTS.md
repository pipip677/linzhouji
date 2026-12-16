# 项目协作规范

开发前阅读并遵守 [CLAUDE.md](CLAUDE.md) 与 [docs/WORKFLOW.md](docs/WORKFLOW.md)。

每次功能、修复、UI、协议、数据库迁移、配置、文档或流程改动，必须在同一分支和 PR 更新 [changelog/](changelog/) 内按日期命名的记录，并同步根目录 [CHANGELOG.md](CHANGELOG.md) 索引。记录最终变化、数据/部署影响与实际验证结果；不能用对话或 PR 描述替代 changelog。提交与合并前核对本轮最终 diff，确保变更日志已同步。

涉及微信登录、头像昵称收集或头像上传时，使用 [.agents/skills/linzhouji-wechat-login/SKILL.md](.agents/skills/linzhouji-wechat-login/SKILL.md)。

公共 UI、卡片、底栏和弹层视觉调整，使用 [.agents/skills/linzhouji-liquid-ui/SKILL.md](.agents/skills/linzhouji-liquid-ui/SKILL.md)，统一采用浅色绿系 Liquid Glass。

涉及多会话仓库状态、commit/push、GitHub PR、CI 轮询、自动部署或小程序发布时，使用 [.agents/skills/linzhouji-delivery/SKILL.md](.agents/skills/linzhouji-delivery/SKILL.md)，其中记录了本项目已发生的误推分支、shell 引号、dist 不入库等事故与规避方法。
