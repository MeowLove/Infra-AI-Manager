# Infra AI Manager

Infra AI Manager 是一款本地服务器、应用和连接方式台账。Windows 桌面程序用于管理记录和备份。独立的只读 MCP 服务可供 Codex、Claude 和其他 AI Agent 查询台账，并在用户进行短时授权后读取连接凭据。

[English](README.md)

MCP 不会修改台账，也不会连接或操作远程主机。Agent 使用用户指令允许的其他工具处理连接信息。

## 功能

- 使用 Microsoft Edge WebView2 的 Windows 桌面 GUI
- SQLite 数据库保存在程序旁，便于便携使用
- 每台服务器可管理多种连接方式，包括 SSH、RDP、VNC、WinRM 和 Web 控制台
- 独立的 MCP 和单次 CLI 程序
- MCP 只读台账查询，凭据访问需要限时授权
- 本地数据库完整性检查、备份和恢复

## 运行

下载并解压 Windows 发布包。运行 `infra-ai-manager.exe` 打开桌面程序。将 MCP 主机配置为通过标准 stdio 方式启动 `infra-ai-manager-mcp.exe`。

程序默认在可执行文件旁创建 `data` 目录。使用 `-data-dir <目录>` 指定其他数据位置。GUI 和 MCP 必须指向同一个数据目录。

运行 `infra-ai-manager-mcp.exe help` 查看单次 CLI 命令。MCP 程序不带参数时，会等待 stdin 中的 JSON-RPC 消息，并将协议响应写入 stdout。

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

SQLite 数据库和备份中包含明文密码和密钥。MCP 以只读模式打开数据库。普通列表和搜索工具不会返回凭据。需要读取凭据时，在桌面程序中生成五分钟有效的授权码，在 Agent 询问时提供该授权码，并授权当前 MCP 进程。请将数据目录和备份视为敏感数据。

准确的命令、查询匹配规则、工具参数和返回字段见 [MCP-REFERENCE.md](MCP-REFERENCE.md)。

## 从源码构建

需要 Go 1.26 或更新版本。Windows 桌面 GUI 需要 WebView2 Runtime。

```powershell
go test -tags gui ./...
go test -tags mcp ./...
go vet -tags gui ./...
go vet -tags mcp ./...
node --check web/app.js
./build.ps1
```

构建脚本会将程序写入仓库根目录内的 `release/`，不受当前工作目录影响。该目录只包含生成文件，因此由 Git 忽略。程序从该目录启动时，会默认将运行数据写入 `release/data/`。

Go 构建标签确保 MCP 程序不依赖 WebView2 和 GUI 写入 API。

## 许可证

Infra AI Manager 按 GNU GPL v3.0 许可证发布。详见 [LICENSE](LICENSE)。
