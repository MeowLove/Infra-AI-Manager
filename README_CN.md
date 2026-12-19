# Infra AI Manager

Infra AI Manager 是一款本地服务器、应用和连接方式台账。Windows 桌面程序用于管理记录和备份。独立的只读 MCP 服务可供 Codex、Claude 和其他 AI Agent 查询台账，并在用户进行短时授权后读取连接凭据。

当前程序版本：**v1.1.0**。

[English](README.md)

MCP 不会修改台账，也不会连接或操作远程主机。Agent 使用用户指令允许的其他工具处理连接信息。

MCP 将服务器和应用的概览与运维详情分开。负责人、序列号、采购与保修信息、备份位置、私密备注和私有访问方式永不向 Agent 提供。临时凭据授权不会解除这些限制。

## 功能

- 使用 Microsoft Edge WebView2 的 Windows 桌面 GUI
- 服务器和应用清单支持即时搜索、组合筛选及升降序排序
- SQLite 数据库保存在程序旁，便于便携使用
- 每台服务器可管理多种连接方式，包括 SSH、RDP、VNC、WinRM 和 Web 控制台
- 服务器可分别登记 CPU 型号和核心数
- 可登记服务器序列号、MAC 地址、采购与保修信息及机柜位置
- 支持仅在 GUI 中保存的私密备注，并可将访问方式设为 Agent 永不可见
- 可选择服务器主要 IP 类型，每个连接可跟随主要 IP 或使用自定义地址
- 独立的 MCP 和单次 CLI 程序
- MCP 只读台账查询，支持多个按资源范围控制的限时凭据授权
- 本地数据库完整性检查、备份和恢复

服务器、应用和连接方式的 ID 均由程序生成随机字符串，并在记录关联期间保持不变。导入时仅使用导入文件中的来源 ID 重建记录关联，所有导入记录都会重新分配程序生成的 ID。新增服务器必须同时填写英文名和中文名。程序仅在空数据目录中初始化新数据库，不迁移旧数据库结构。

## 运行

下载并将 Windows 发布包解压到固定的本地目录。请将 `infra-ai-manager.exe` 和 `infra-ai-manager-mcp.exe` 放在同一目录。运行 `infra-ai-manager.exe` 并完成首次初始化。GUI 会在程序旁创建 `data` 目录，并在其中初始化 `servers.sqlite`。

### 配置 Codex

将以下配置加入 `%USERPROFILE%\.codex\config.toml`，并把程序路径替换为本机的完整路径。

```toml
[mcp_servers.infra-ai-manager]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = []
```

### 配置 Claude Desktop

将以下 MCP 服务项加入 `%APPDATA%\Claude\claude_desktop_config.json`。请保留文件中的其他设置。

```json
{
  "mcpServers": {
    "infra-ai-manager": {
      "command": "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe",
      "args": []
    }
  }
}
```

如果 GUI 数据库位于其他目录，请在任一配置的 `args` 中加入 `-data-dir` 和该目录的路径。路径必须指向包含 `servers.sqlite` 的目录。例如 Codex TOML 可写为 `args = ["-data-dir", "D:\\Infra-AI-Manager\\data"]`。GUI 和 MCP 必须使用同一个数据目录。MCP 通过 stdio 与客户端通信，并以只读方式打开 SQLite 数据库。

保存配置后，重启 Codex 或 Claude Desktop。客户端应显示 `infra-ai-manager` 工具。运行 `infra-ai-manager-mcp.exe help` 可查看一次性 CLI 命令。各工具的参数和返回字段见 [MCP-REFERENCE.md](MCP-REFERENCE.md)。

普通台账查询无需授权码。读取凭据时，请在 GUI 的“AI 授权”页面选择所需服务器和应用并生成五分钟授权码。Agent 需要先用 `unlock_credentials` 提交授权码，再调用 `get_server_access` 或 `get_application_access`。服务器和应用授权范围相互独立。私密访问方式和私密备注在授权后仍不会通过 MCP 暴露。

### 台账筛选与排序

输入搜索词时，列表会即时更新。以空格分隔的多个词必须全部匹配记录的可搜索信息。服务器可按状态、类型、服务商、地区和机柜位置筛选。服务器搜索还涵盖序列号、MAC 地址、采购与保修信息及机柜位置。应用可按状态、所属服务器（包括未关联的应用）和部署方式筛选。筛选选项来自当前台账，有空值时会提供对应选项。

选择排序字段后，可切换升序或降序。名称采用支持中文的自然排序，例如 `server-2` 排在 `server-10` 前。排序字段为空的记录在两个方向均排在末尾。结果计数显示匹配数和总数。在本次运行期间，切换页面或保存记录后，每份清单会保留各自的搜索、筛选和排序条件。点击“重置”可清除筛选并恢复按名称升序排列。

### 连接地址

服务器主要 IP 类型可选择公网 IPv4、公网 IPv6 或内网 IP。对应字段须填写一个有效 IP 地址。选择“使用服务器主要 IP”的连接会随该地址变化。选择“自定义地址”的连接使用独立的 IP、主机名或 Web 控制台 URL。所选主要地址为空或无效时，GUI 会显示提示，修正地址后才能复制连接命令。此时 MCP 和 CLI 返回的连接 `host` 为空。

新增服务器时，必须明确选择主要 IP 类型。连接可选择“使用服务器主要 IP”跟随该地址，也可选择“自定义地址”保存独立目标。所选主要地址必须符合对应类型。

新增连接时，Windows 默认建议 RDP 和 3389 端口，其他操作系统默认建议 SSH 和 22 端口。用户可选择任意支持的协议。修改操作系统会保留已有连接协议。IPv6 地址会按连接格式需要添加方括号。

### WebView2 存储

桌面 GUI 在每次启动时复用 `<data-dir>/webview2/profile/`。使用同一数据目录的多个桌面窗口共享该用户数据目录。“备份/恢复”页面显示整个 `webview2` 目录的文件逻辑总大小和路径，包含历史上按次启动生成的子目录。

启动时，总占用超过 500 MiB 会显示可忽略的提醒。上次提醒时间保存在 SQLite 中，多次启动和并发窗口共用至少 30 天的提醒间隔。存储统计与台账加载分别执行。统计失败时，可重新进入存储页面重试。

手动清理前，请关闭使用该数据目录的所有桌面窗口，并等待相关 WebView2 进程退出。可先将历史的 `<进程 ID>-<随机数>` 子目录移至受控备份位置，再重新打开程序验证。重建 `profile/` 会重置浏览器缓存、配置和本地存储。请将清理范围限定在界面显示的 `webview2` 目录内。

## 凭据处理

SQLite 数据库和备份中包含明文密码和密钥。MCP 以只读模式打开数据库。普通列表和搜索工具无需授权码即可使用，且不会返回凭据。在桌面程序的“AI 授权”页面中，可为每个授权码勾选一个或多个服务器和应用。授权码有效五分钟，提供给 Agent 后只允许读取勾选的资源。勾选服务器只授予服务器连接凭据，应用凭据需要单独勾选应用。多个授权码可以同时有效，也可以立即撤销。请将数据目录和备份视为敏感数据。

为引导 AI Agent 在合适时机使用本 MCP，建议将以下规则加入 Agent 的全局规则和运维 Skill：

```text
需要查询已管理的服务器或应用信息时，如已配置，请使用 `infra-ai-manager` MCP。仅读取 GUI 授权范围内资源的凭据。远程连接或操作请使用另行授权的工具。
```

服务器概览包含基本信息、主要 IP、公网和内网 IP、服务商、地区/机房、操作系统与版本、CPU 核心数、内存和磁盘。服务器详情搜索增加其他非私密运维字段，包括 MAC 地址、机柜位置、CPU 型号、备注和最后核验日期。详情排除负责人、序列号、采购与保修信息、备份位置、私密备注和所有访问方式字段。应用概览返回身份、状态、用途和关联服务器信息。应用详情搜索增加 URL、端口、部署和运维信息，可按所有已返回详情字段搜索，但排除管理员凭据和私密备注。`get_server_access` 只返回已启用且非私有的访问方式。`get_application_access` 返回应用身份、服务器关联、URL、端口、管理员账号和密码。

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
