# 项目说明

## 范围与语言

- Infra AI Manager 为独立项目，项目文件保存在本仓库内。
- 英文文档和项目指引为权威版本。保持 `README_CN.md`、`AGENTS_CN.md` 与对应英文版本一致。
- 功能、接口或安全边界变更时，同步受影响的 README、`docs/MCP-REFERENCE.md` 和测试。

## 架构

- 保持 `gui` 和 `mcp` Go 构建标签入口相互独立。
- GUI 管理台账和备份。MCP 以只读方式打开 SQLite。远程操作由另行授权的工具执行。
- 默认工作区位于 EXE 旁的 `data/`。GUI 的 `-data-dir` 选择初始工作区。每个 MCP 进程固定绑定启动时的工作区。
- `config.json` 保存工作区 ID、登记信息和界面偏好，SQLite 保存工作区描述。
- 在 MCP 和 CLI 中保持短时桌面凭据授权范围、到期与撤销校验，以及私有字段排除规则。MCP 仅提供明确允许共享的本地资料引用路径元数据。
- 在台账写入的同一事务中校验记录锁归属令牌。拒绝来自旧工作区页面的写入。
- 在 `cmd/infra-ai-manager/web/locales.json` 中使用英文源文案和英文回退。保持中文、俄语翻译的键名与占位符和英文一致。本地化时保留用户填写的工作区 ID 和描述原文。

## 数据保护

- 运行配置、SQLite/WAL/SHM、备份、WebView2 数据、日志和生成的程序保留在本地，并通过 Git 忽略。
- 真实基础设施身份信息、凭据和授权码须排除在版本控制之外。测试、日志和交接记录使用合成台账数据。
- 以 `schemaVersion` 为数据库结构约定。已有数据库及恢复来源须匹配该版本。通过事务初始化新库，并保留经过验证的备份与恢复回滚行为。

## 验证

- Go 改动应运行受影响构建标签的测试和对应 `go vet` 检查。共享 Go 代码改动须同时检查 `gui` 和 `mcp`。
- 前端改动应运行 `node --check cmd/infra-ai-manager/web/app.js`、`node --check cmd/infra-ai-manager/web/i18n.js` 和 `node --test tests/*.test.cjs`。在可行时检查受影响的 GUI 布局与交互。
- 可执行程序行为或构建输入变更时，推送前运行 `scripts/build.ps1`，并确认 `release/` 中的两个可执行文件。
- 准备发布时，运行 `scripts/package-release.ps1`，校验 ZIP 内容、文档链接和报告版本。
- 提交前运行 `git diff --check`，并检查暂存路径中的运行数据、程序文件和无关文件。

## 变更与 GitHub 同步

- 实质变更通过验证后，及时提交并推送到目标分支。
- 推送前确认分支、远端状态和提交文件。保留无关的工作区变更。
