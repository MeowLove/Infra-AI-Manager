# Infra AI Manager

Infra AI Manager 是一款本地服务器、应用和连接方式台账。Windows 桌面程序用于管理记录和备份。独立的只读 MCP 服务可供 Codex、Claude 和其他 AI Agent 查询台账，并在用户进行短时授权后读取连接凭据。

[English](README.md)

MCP 不会修改台账，也不会连接或操作远程主机。Agent 使用用户指令允许的其他工具处理连接信息。

## 功能

- 使用 Microsoft Edge WebView2 的 Windows 桌面 GUI
- SQLite 数据库保存在程序旁，便于便携使用
- 每台服务器可管理多种连接方式，包括 SSH、RDP、VNC、WinRM 和 Web 控制台
- 可选择服务器主要 IP 类型，每个连接可跟随主要 IP 或使用自定义地址
- 独立的 MCP 和单次 CLI 程序
- MCP 只读台账查询，支持多个按资源范围控制的限时凭据授权
- 本地数据库完整性检查、备份和恢复

服务器、应用和连接方式的 ID 均由程序生成随机字符串，并在记录关联期间保持不变。数据库升级会保留已有 ID。导入时只用来源 ID 重建记录关联，新记录会分配程序生成的 ID。服务器记录分别保存英文名和中文名。升级旧数据库时，原服务器名称会复制到两个名称字段。

## 运行

下载并解压 Windows 发布包。运行 `infra-ai-manager.exe` 打开桌面程序。将 MCP 主机配置为通过标准 stdio 方式启动 `infra-ai-manager-mcp.exe`。

桌面 GUI 会在可执行文件旁创建并初始化 `data` 目录。MCP 以只读方式运行，需要已存在的 `servers.sqlite`。请先启动 GUI 初始化数据库，或在 MCP 主机配置中使用 `-data-dir <目录>` 指向包含该数据库的目录。GUI 和 MCP 必须指向同一个数据目录。

运行 `infra-ai-manager-mcp.exe help` 查看单次 CLI 命令。MCP 程序不带参数时，会等待 stdin 中的 JSON-RPC 消息，并将协议响应写入 stdout。数据库位于自定义目录时，请将 MCP 主机的 `args` 设置为 `["-data-dir", "<目录>"]`，并指向包含 `servers.sqlite` 的目录。

### 连接地址

服务器主要 IP 类型可选择公网 IPv4、公网 IPv6 或内网 IP。对应字段须填写一个有效 IP 地址。选择“使用服务器主要 IP”的连接会随该地址变化。选择“自定义地址”的连接使用独立的 IP、主机名或 Web 控制台 URL。所选主要地址为空或无效时，GUI 会显示提示，修正地址后才能复制连接命令。此时 MCP 和 CLI 返回的连接 `host` 为空。

已有连接会迁移为“自定义地址”，保留原有连接目标。需要跟随服务器设置时，请将对应连接切换为“使用服务器主要 IP”。已有服务器初始按公网 IPv4、公网 IPv6、内网 IP 的顺序自动选择首个有效地址。选择明确类型后，将仅使用对应字段。

新增连接时，Windows 默认建议 RDP 和 3389 端口，其他操作系统默认建议 SSH 和 22 端口。用户可选择任意支持的协议。修改操作系统会保留已有连接协议。IPv6 地址会按连接格式需要添加方括号。

### WebView2 存储

桌面 GUI 在每次启动时复用 `<data-dir>/webview2/profile/`。使用同一数据目录的多个桌面窗口共享该用户数据目录。“备份/恢复”页面显示整个 `webview2` 目录的文件逻辑总大小和路径，包含历史上按次启动生成的子目录。

启动时，总占用超过 500 MiB 会显示可忽略的提醒。上次提醒时间保存在 SQLite 中，多次启动和并发窗口共用至少 30 天的提醒间隔。存储统计与台账加载分别执行。统计失败时，可重新进入存储页面重试。

手动清理前，请关闭使用该数据目录的所有桌面窗口，并等待相关 WebView2 进程退出。可先将历史的 `<进程 ID>-<随机数>` 子目录移至受控备份位置，再重新打开程序验证。重建 `profile/` 会重置浏览器缓存、配置和本地存储。请将清理范围限定在界面显示的 `webview2` 目录内。

### Codex 配置

```toml
[mcp_servers.infra-ai-manager]
command = "C:\\path\\to\\infra-ai-manager-mcp.exe"
args = []
```

### Claude Desktop 配置

```json
{
  "mcpServers": {
    "infra-ai-manager": {
      "command": "C:\\path\\to\\infra-ai-manager-mcp.exe",
      "args": []
    }
  }
}
```

## 凭据处理

SQLite 数据库和备份中包含明文密码和密钥。MCP 以只读模式打开数据库。普通列表和搜索工具无需授权码即可使用，且不会返回凭据。在桌面程序的“AI 授权”页面中，可为每个授权码勾选一个或多个服务器和应用。授权码有效五分钟，提供给 Agent 后只允许读取勾选的资源。勾选服务器只授予服务器连接凭据，应用凭据需要单独勾选应用。多个授权码可以同时有效，也可以立即撤销。请将数据目录和备份视为敏感数据。

可按名称或 ID 搜索资源，勾选需要的资源卡片，并核对已选数量。可选填授权用途，便于稍后辨认。点击“生成授权码”后，再点击“复制授权码”。授权码只在当前页面显示。“当前有效授权”列表显示范围和到期时间，并可逐项撤销。

准确的命令、查询匹配规则、工具参数和返回字段见 [MCP-REFERENCE.md](MCP-REFERENCE.md)。

## 从源码构建

需要 Go 1.26 或更新版本。Windows 桌面 GUI 需要 WebView2 Runtime。

```powershell
go test -tags gui ./...
go test -tags mcp ./...
go vet -tags gui ./...
go vet -tags mcp ./...
node --check web/app.js
node --test tests/*.test.cjs
./build.ps1
```

构建脚本会将程序写入仓库根目录内的 `release/`，不受当前工作目录影响。该目录只包含生成文件，因此由 Git 忽略。程序从该目录启动时，会默认将运行数据写入 `release/data/`。

Go 构建标签确保 MCP 程序不依赖 WebView2 和 GUI 写入 API。

## 许可证

Infra AI Manager 按 GNU GPL v3.0 许可证发布。详见 [LICENSE](LICENSE)。
