---
name: linzhouji-delivery
description: 在麟州集执行多会话编码、验证、git 提交、推送、GitHub PR、CI 轮询与发布时使用；集中记录 Orca 空 worktree、PR 合并后误推、shell 引号、空响应轮询和 dist 不入库等真实事故。
---

# 麟州集交付护栏（每次提交/推送/PR 前读）

本文件记录 2026-12-15～16 真实犯过的错。每条都对应一次返工或误导，不是泛泛的 git 建议。

## 1. 先确认你在哪个仓库、哪份代码

- **Orca 会话的 CWD 可能是空脚手架**：`~/orca/projects/my-orbit` 及
  `~/orca/workspaces/my-orbit/<fish>` 曾只有一个 "Initial commit"，没有业务代码。
  麟州集真实仓库是 `~/go/src/linzhouji`。动手前先执行
  `git rev-parse --show-toplevel && git ls-files | head`；若几乎为空，立即切到真实仓库，
  不要在空 worktree 里新建文件。
- 这是多会话共用的 checkout。其他 Claude 会话可能同时在同一分支提交、推送或合并。
  每次开始改代码、commit、push 前都重新 `git fetch origin`、`git status --short`、
  `git log --oneline -5`，不要依赖几轮对话前的分支认知。
- 发现工作区/文件被其他会话改动时，先读当前内容，不要把旧上下文整文件覆盖回去；
  不要 `git reset --hard`、不要清理不属于自己的未跟踪文件。`.codegraph/` 等工具目录
  不入库，也不要擅自删除。

## 2. PR 已合并后，不要继续往旧分支推

真实事故：PR #39 合并后远端分支被自动删除，我没查 PR 状态就 `git push`，
结果把旧分支重新创建，修复没有进 main，只能再 cherry-pick 开 PR #40。

正确顺序：

1. 推送后续修复前查 PR 状态（`gh` 未登录时用 GitHub API，见第 3 节）。
2. 若已 merged/closed：`git switch main && git pull --ff-only`，
   `git switch -c fix/<scope>-<desc>`，再把修复 commit `git cherry-pick <sha>` 过来。
3. 确认 `git log origin/main..HEAD` 只有本次要交付的提交，再推送开新 PR。
4. 如果误重建了已合并的远端分支，确认 PR 已合并且提交已有后续去向后，用
   `git push origin --delete <branch>` 清理。

用户明确说过「直接干所有事情、不用审批，PR 后自己去 GitHub 合并」：
可以自主 commit/push/开 PR/查 CI，但**不要替用户合并 PR**，除非用户另行明确要求。

## 3. GitHub API 与 shell：不要把 Markdown 塞进双引号

- 本机 `gh` CLI 未登录。使用 keychain 中的 GitHub token：

  ```bash
  TOKEN=$(printf "protocol=https\nhost=github.com\n\n" | git credential fill 2>/dev/null \
    | sed -n 's/^password=//p')
  ```

  只用于请求头，**禁止 echo/打印 token**；不要写入仓库或临时 PR 正文文件。
- **真实事故**：把含反引号的 PR Markdown 放进 shell 双引号里的 `python3 -c "..."`，
  反引号被 shell 当命令替换执行，出现 `command not found: .forest,`、
  甚至在错误目录触发 `npm error ENOENT`。
- 正确做法：用 Write 工具把 PR 标题/正文写到独立临时文件，再用 Python `-I` 或 `jq`
  生成**请求 JSON 文件**，最后 `curl --data-binary @payload.json`。不要用字符串拼接 JSON：

  ```bash
  python3 -I -c 'import json,sys; json.dump({"title": sys.argv[1], "body": open(sys.argv[2]).read()}, open(sys.argv[3], "w"))' \
    "PR 标题" pr-body.md /tmp/pr-payload.json
  curl -sS -X POST -H "Authorization: Bearer $TOKEN" \
    -H "Accept: application/vnd.github+json" \
    https://api.github.com/repos/pipip677/linzhouji/pulls \
    --data-binary @/tmp/pr-payload.json
  ```

- 构造 JSON 后先校验再发请求（曾因 Python 少一个 `)` 导致 GitHub 返回 400）。
  创建 PR 后从响应读取 `html_url`；若只有 `message`/`errors`，说明没有创建成功，
  不要凭印象给用户链接。
- PR 描述必须与最终 diff 一致：有 proto 变更就不能勾「无 proto」；后续修改了范围
  （例如从「修 padding」扩大到「改主题 + 加入口」）要同步更新标题、正文和 changelog。

## 4. CI 轮询要容忍空响应

- 轮询 check-runs 时曾遇到 curl 返回空/非 JSON，`json.load` 直接抛
  `JSONDecodeError`。网络抖动、限流或 API 暂时异常都可能发生。
- 脚本应检查 curl 退出码与 HTTP 状态；空响应时打印「本轮无有效响应」并继续重试，
  不要把解析异常当成 CI 失败或成功。只有看到 check run 的
  `status=completed` 且 `conclusion=success` 才算绿。
- 分支刚推送时 check-runs 可能为空，等待 20～30 秒再查；以 PR 的
  `mergeable_state`/合并状态辅助判断，不要频繁请求触发限流。

## 5. 验证、dist 与发布边界

- 后端改动：`cd backend && make check`（vet + `go test -race ./...`）。
- 前端改动：`cd frontend && npm run check`（vue-tsc + vitest），
  再跑 `npm run build:mp-weixin`（含微信原生 WXSS 检查）和 `npm run build:h5`。
  只改文档时不必伪造测试结论，写明「仅文档，未跑代码检查」。
- **`frontend/dist/` 在 `.gitignore` 中**：push 不会更新 dist，也不会把小程序包发布出去。
  用户问「push 了 dist 为什么没更新」时，先解释这条边界，并检查本机 dist 的构建时间
  与产物内容，不要去 git 历史里找 dist。
- 合并到 main 后 `.github/workflows/deploy.yml` 自动构建并部署**后端与 H5**；
  **mp-weixin 不在流水线内**，必须本机构建后用微信开发者工具导入
  `frontend/dist/build/mp-weixin` 手动上传。手机端还要杀进程冷启动以刷新包/域名缓存。
- 新模块除了前端页面，还要核对后端 `cmd/linzhouji/main.go` 的模块清单、
  `entryPaths` 和自定义前缀挂载；部署后可请求 `/v1/modules` 确认模块已下发。
  线上有模块不代表小程序包已更新，这两条链路要分开说。
- 构建通过只证明可编译，不等于真机视觉/登录/上传验收；没有真机证据时如实表述。

## 6. 用户偏好：不要截图

- 用户明确说过「你不要截图」。除非用户当次要求看图，否则不要启动无头浏览器截图，
  也不要把截图发到对话里。样式问题优先通过代码、编译产物和尺寸规则定位。
- 如果之前为自查启动过本地静态服务器、Chrome CDP 或生成过临时截图，结束时清理进程、
  临时目录和图片，不要把它们留在仓库或工作区。

## 7. 同类错误的详细技术清单

- 微信头像上传误判域名、401 子树陷阱、带 JWT 的现网探测：
  见 `.agents/skills/linzhouji-wechat-login/SKILL.md`「排查纪律」。
- 特色卡主题漏结构样式、自定义组件宿主导致两列变单列、H5 base/视口、WXSS 兼容：
  见 `.agents/skills/linzhouji-liquid-ui/SKILL.md`「踩坑清单」。
