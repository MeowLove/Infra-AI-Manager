# Infra AI Manager

[English](README.md) · [产品博客](https://www.cxthhhhh.com/2026/12/21/infra-ai-manager-v2-0-0.html) · [下载发布版](https://github.com/MeowLove/Infra-AI-Manager/releases) · [发布说明](CHANGELOG.md) · [MCP 参考](docs/MCP-REFERENCE.md)

**本文档对应程序版本为 v3.3.0**

Infra AI Manager 是服务器、应用和连接方式的本地台账。使用 Windows 桌面程序管理记录与备份。可通过独立的 MCP 程序，从 Codex、Claude Desktop 或其他 MCP 客户端查询台账。

## 产品概览

你可以阅读 [Infra AI Manager v2 官网产品介绍](https://www.cxthhhhh.com/2026/12/21/infra-ai-manager-v2-0-0.html)，了解第二代产品的主要功能和使用场景。

下面的截图展示桌面程序的主要页面。

### 服务器台账

![Infra AI Manager 服务器台账](docs/img/Demo-Servers.jpg)

### 应用台账

![Infra AI Manager 应用台账](docs/img/Demo-Application.jpg)

### AI 凭据授权

![Infra AI Manager AI 授权](docs/img/Demo-AI-Authorization.jpg)

### 备份与恢复

![Infra AI Manager 备份与恢复](docs/img/Demo-Backup-Recovery.jpg)

## 安装

| 文件 | 用途 |
| --- | --- |
| `infra-ai-manager.exe` | 管理台账、备份和凭据授权的桌面程序。需要 Microsoft Edge WebView2 Runtime。 |
| `infra-ai-manager-mcp.exe` | 通过 stdio 提供只读 MCP 服务，也包含一次性 CLI 命令。 |

**首次安装。** 将 Windows 发布包解压到有写入权限的本地目录。两个程序放在同一目录，然后启动桌面程序。程序会在旁边创建 `data/servers.sqlite`。

本版本采用 SQLite schema 20。GUI 使用该结构初始化新数据库。打开、登记、检查或恢复已有数据库时，要求结构为 schema 20。MCP 以只读方式打开 schema 20 台账。Schema 18 和 19 需要为本版本创建新工作区。

**自定义启动目录。** 两个 EXE 都支持 `-data-dir`。GUI 默认工作区始终使用 EXE 旁的 `data/`。GUI 参数选择启动时打开的工作区。已登记目录沿用配置的 ID，未登记目录作为临时工作区打开，可在工作区页面登记。固定默认入口始终可用。MCP 使用自己的 `-data-dir` 固定连接一套台账，独立于 GUI 的切换。

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data'
```

## 使用桌面程序

### 界面语言

GUI 支持英文、简体中文和俄文，首次默认使用英文。顶部语言选择器将 `language` 保存到 EXE 旁的 `config.json`。同一安装目录下的所有工作区共享该设置，下次启动时读取。语言选择独立于 WebView2 Cookie。浏览器标签、无障碍文本、表单校验、程序错误提示和原生启动提示共用嵌入的 `cmd/infra-ai-manager/web/locales.json` 词条表。启动提醒会等待配置语言加载。用户填写的台账内容、工作区 ID 和描述保留原文，系统诊断详情保留来源文本。日期选择器等浏览器自带控件跟随运行时本地化设置。MCP 和 CLI 协议指引使用英文。

### 工作区

点击侧边栏工作区入口，可以查看登记、切换台账和生成 MCP 配置。登记及描述编辑区默认折叠。固定默认目录在 GUI 中只读，ID 可以为空。额外登记需要唯一 ID 和绝对目录。移除当前登记时返回默认工作区，并保留移除工作区的台账文件。修改当前目录时，先验证并打开目标台账，再完成切换。

每个页面顶部的工作区控制条显示当前工作区名称及数据库中的描述，点击即可打开工作区管理。原生窗口标题同样包含名称和描述，并在修改描述后更新。页面顶部及工作区清单中的描述支持自动换行。

使用「登记已有工作区」打开并校验已有台账。使用「创建新工作区」在空目录或新目录初始化台账并登记。创建后继续打开当前台账，点击「切换工作区」进入新台账。创建操作会拒绝非空目录。初始化成功但配置保存失败时，已创建的数据库会保留，可重试登记。选择尚未初始化的固定默认入口时，如果目录为空或不存在，程序会初始化该目录。GUI 启动参数继续支持初始化指定目录。

GUI 首次启动时自动在 EXE 旁生成 `config.json`。额外工作区包含 `id` 和 `data_dir`。ID 接受 1–48 个小写英文字母、数字、连字符或下划线，并以字母或数字开头。语言及展示偏好作用于同一安装目录。配置写入使用文件锁和原子替换，`config.json.lock` 为本地锁文件。

```json
{
  "language": "en",
  "default_workspace_id": "",
  "workspaces": [],
  "views": {
    "servers": "list",
    "applications": "list",
    "ai_authorization": "cards"
  }
}
```

描述为最多 240 个字符的单行文字，保存在所属 SQLite 的 `workspace_metadata` 表中，并随数据库备份。当前工作区的描述独立于登记信息保存。GUI 和 MCP 共享数据库描述。工作区 ID 继续保存在本地配置中，用于生成 MCP 绑定名称。

每个目录保留独立的台账、备份和凭据授权。切换时清空待确认的导入预览和 GUI 中可复制的授权码缓存。数据库中的已有授权继续有效，直到到期或撤销。已启动的 MCP 进程继续使用各自固定的台账和授权状态。同一次 GUI 会话切换台账时沿用启动目录的 WebView2 profile。

工作区页面会为当前台账生成 Codex MCP 模板，包含明确的 `-data-dir`。描述注释采用 `# Infra AI Manager Workspace description: <描述>`。默认 ID 为空时，抬头为 `[mcp_servers.infra-ai-manager]`。ID 为 `company` 时，抬头为 `[mcp_servers.infra-ai-manager-company]`。将需要开放的条目合并到 Codex 配置中。受信任的项目也可使用项目级 `.codex/config.toml`。项目只应访问一套台账时，需检查实际启用的服务列表。修改 ID 或目录后重新生成模板，修改配置或描述后重启 MCP 客户端。

MCP 初始化信息会说明固定连接的工作区及描述。`get_workspace` 返回 `id`、`name`、`description` 和 `mcp_name`。项目规则可指定使用哪个绑定。任务归属不明确时，Agent 应先确认工作区。每个已连接 MCP 均可在无需凭据授权码的情况下查询元数据。授权码及资源范围属于各自的台账数据库。

### 台账

- **服务器**用于管理硬件、网络和资产信息及连接方式。新增服务器须填写英文名和中文名。
- **应用**用于管理部署和运维信息，可关联服务器。
- 输入时会即时搜索。空格分隔的搜索词都必须匹配可搜索字段。两类台账均支持环境和标签筛选。服务器还可筛选状态、类型、服务商、地区和机柜位置。应用还可筛选状态、所属服务器和部署方式。筛选选项来自当前台账，存在空值时也可选择。搜索覆盖环境、标签及本地资料引用的名称和路径。
- 可见命中内容会高亮显示。若命中列表未显示的详细信息，结果会标出匹配字段。
- 每份清单在本次程序运行期间保留各自的搜索、筛选和排序。名称按中文区域规则自然排序。「最近更新」默认按最新记录优先排序。空的排序值始终排在末尾。「重置」清除搜索和筛选，并恢复名称升序。
- 服务器行显示关联应用数量，点击后打开对应筛选结果。应用行可打开所属服务器。通过列表/卡片按钮切换台账展示方式。窄窗口中的列表支持横向滚动。

服务器、应用和 AI 授权分别保存列表/卡片偏好到 `config.json`。切换授权视图会保留已勾选资源和搜索结果。有效授权显示资源数量、到期时间、倒计时及可展开的范围明细。各语言界面的服务器名称使用英文名字段。应用名称沿用保存值。

记录 ID 由程序生成并保持稳定。导入时，来源 ID 用于重建导入记录之间的关联，导入记录会获得新 ID。

### 编辑与本地资料引用

用途、备注、采购与保修信息、应用依赖、备份方式及运行手册支持多行文本。在这些字段中按 Enter 换行。点击保存按钮或按 Ctrl / Cmd + Enter 提交表单。单行输入框中的 Enter 会保持表单打开。输入法组词和选字正常保留。

打开已有服务器或应用的编辑窗口时，会获取数据库写锁。`writer_active` 表示是否存在写锁。保存、删除及修改服务器访问方式时，在同一事务中核验持有者令牌并写入。关闭编辑窗口、正常退出 GUI 或切换工作区时，释放当前会话的写锁。异常退出后，可点击「解除锁定并编辑」，确认风险后接管条目。接管使原编辑窗口的令牌失效，原窗口需重新打开条目才能保存。

每个条目支持最多 48 个字符的环境和最多 32 个逗号分隔的标签，每个标签最多 48 个字符。标签会去除首尾空白，并忽略大小写去重。列表和卡片均显示环境、标签及编辑锁状态。

服务器和应用均提供备份位置。「选择文件夹」会在文件系统允许时，将本地路径保存为相对于程序所在目录的路径，包括使用 `..` 指向上级目录。跨盘路径保留绝对路径。这些字段用于记录备份位置。台账快照继续保存在各工作区的 `backups/` 目录。

每个条目最多保存 64 项本地资料引用，包含名称、文件或文件夹类型、路径，以及「向 MCP 公开此路径」设置。通过「选择路径」选择文件或文件夹。相对引用路径以程序所在目录为基准。引用默认仅在 GUI 可见。公开的引用参与 MCP 运维详情搜索，并在结果中返回路径元数据。读取文件内容需使用另行授权的工具。SQLite 快照保存引用元数据。迁移或备份安装目录时，请单独保留所引用的文件。

Excel 导入支持可选的 `环境`、`标签`、`备份位置` 和 `资料引用` 列。标签使用逗号或换行分隔。`资料引用` 填写 JSON 数组，包含 `label`、`kind`（`file` 或 `folder`）、`path` 及可选的 `share_with_mcp`（默认 `false`）。导入保留换行，并在导入事务中校验元数据。已有记录会跳过。写锁由编辑窗口获取，导入元数据不包含写锁。

### 连接方式与密钥

1. 为服务器选择主要 IP 类型，并填写一个有效地址。连接可使用「服务器主要 IP」，也可使用独立的「自定义地址」，例如 IP、主机名或 Web 控制台 URL。跟随主要 IP 的连接在地址无效或缺失时无法生成命令，MCP 和 CLI 此时返回空 `host`。
2. 选择 SSH、RDP、VNC、WinRM 或其他支持的协议。新增连接时，Windows 服务器默认建议 RDP 和 3389 端口，其他系统默认建议 SSH 和 22 端口。修改服务器操作系统时，程序会保留已有协议。
3. 使用公钥或私钥字段旁的「导入」「导出」按钮。导入会填入对应字段，点击「保存服务器」后才写入台账。导出保存当前字段内容。单独保存的私钥口令不会写入导出的私钥文件。
4. SSH 认证方式为「仅密钥」时，显示和复制的命令包含 `-i "<私钥路径>"`。运行前，请将占位符替换为本机私钥文件的路径。

## 连接 AI 客户端

配置中需要填写 MCP 程序的完整本地路径。如果使用自定义数据目录，将 `args` 设置为 `["-data-dir", "D:\\Infra-AI-Manager\\data"]`，并按桌面程序的配置修改路径。

### Codex

将以下配置加入 `%USERPROFILE%\.codex\config.toml`。

```toml
[mcp_servers.infra-ai-manager]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = []
```

### Claude Desktop

将以下配置合并到 `%APPDATA%\Claude\claude_desktop_config.json`，并保留已有设置。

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

保存配置后，重启 AI 客户端。运行 `.\infra-ai-manager-mcp.exe help` 查看 CLI 用法。命令、查询匹配方式和返回字段见 [MCP 参考](docs/MCP-REFERENCE.md)。

### 授权读取凭据

1. 打开「AI 授权」，按名称、ID、用途、任意公网或内网 IP、服务商、位置及台账清单支持的其他字段搜索。服务器搜索同时包含关联应用元数据。搜索忽略英文大小写，空格分隔的词须全部匹配。卡片显示资源名称、用途、服务器主要 IP 及匹配字段。各清单显示匹配数和总数。「全选匹配项」「反选匹配项」作用于当前可见的服务器。切换搜索时保留已选项，展开「查看已选资源」可核对完整清单，包括当前隐藏的已选项。
2. 核对已选资源，可选填授权用途。选择默认的「15 分钟」、「1 小时」、「6 小时」、「12 小时」，或选择「自定义分钟」并输入 **10–720 的整数**。点击「生成授权码」。服务器和应用需要分别选择，才能授予各自的凭据范围。
3. 从生成结果或「当前有效授权」中复制授权码。GUI 进程在授权过期、撤销或退出前将授权码保留在内存中。可以同时创建多个授权。列表显示其范围和到期时间，也可逐个撤销。
4. 将授权码交给 AI 客户端。客户端须先调用 `unlock_credentials`，然后才能读取授权范围内的 `get_server_access` 或 `get_application_access`。

有效期从生成授权码时开始计算。解锁及读取凭据都沿用同一个到期时间。可以在到期前撤销授权。较长时长允许在更长时间内读取凭据。

每个 MCP 进程分别保存解锁状态。新 Agent 会话或 MCP 进程重启后，需要使用用户已提供且仍有效的同一个授权码调用 `unlock_credentials`。解锁结果包含绝对到期时间 `expires_at`、剩余有效期 `expires_in` 和恢复指导。遇到 `AUTHORIZATION_REQUIRED` 时，Agent 应先复用原码解锁，再重试一次凭据请求。任务中没有可用授权码，或现有码无法授权目标资源时，再向用户索取授权码。重试失败后，按具体错误的指引处理。

数据库保存授权码哈希、到期时间和资源范围。GUI 在启动时、运行期间每分钟以及生成新授权时，删除过期授权记录及其资源范围。GUI 退出后，已发出的授权码可继续使用，直到到期或撤销。MCP 在每次读取凭据时检查到期时间。GUI 关闭期间遗留的过期记录在下次启动 GUI 时清理。可复制的授权码仅保留在桌面进程内存中，重新打开 GUI 后可以查看有效授权的范围和到期时间。

普通台账列表和搜索无需授权码，且不返回凭据。私有访问方式和私密备注不会通过桌面程序以外的 MCP 途径提供。MCP 也不会返回服务器负责人、序列号、采购与保修信息或备份位置。MCP 以只读方式访问 SQLite。远程连接和操作需要另行授权的工具。

可将以下规则加入 AI 客户端的规则：

```text
需要查询已管理的服务器或应用信息时，使用任务或项目规则指定的 Infra AI Manager MCP 绑定。必要时调用 get_workspace 确认身份。工作区归属不明确时先询问用户。仅读取该工作区桌面程序授权范围内资源的凭据。每个新 MCP 进程先使用用户为本任务提供且仍有效的授权码调用 unlock_credentials。遇到 AUTHORIZATION_REQUIRED 时，复用原码解锁并重试一次凭据请求。重试失败后按具体错误的指引处理。没有可用授权码，或现有码无法授权目标资源时，再向用户索取。远程连接或操作请使用另行授权的工具。
```

## 备份与本地数据

「备份/恢复」页面列出 SQLite 备份并提供下载。程序保留最近 14 份每日备份。删除记录前会另行创建备份。当前数据库和备份包含明文密码及密钥。请将它们保存在你控制的位置。

恢复前，请关闭桌面程序及所有正在使用该台账的 MCP 进程。将下例中的目录和备份路径改为实际路径。第一条命令检查当前数据库，第二条命令从备份恢复。

```powershell
& .\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data' -check
& .\infra-ai-manager.exe -data-dir 'D:\Infra-AI-Manager\data' -restore 'D:\Backups\inventory.sqlite'
```

`-restore` 校验来源及暂存副本，将当前数据库和日志文件以 `.pre-restore-...` 后缀保留，再验证安装后的数据库。失败时尝试回退到保留文件。恢复采用离线命令行入口，因为需要先关闭该台账的全部 GUI 和 MCP 连接。工作区描述随数据库恢复。请单独保留 `config.json` 中的 ID、目录和界面偏好。

### WebView2 存储

桌面程序会在每次启动时复用 `<data-dir>/webview2/profile/`。「备份/恢复」页面显示 `webview2` 目录的总占用和位置，其中包括早期启动遗留的目录。占用超过 500 MiB 时，程序会显示启动提醒，两次提醒至少间隔 30 天。存储检查失败时，可重新打开「备份/恢复」进行重试。

将旧 WebView2 目录移到备份位置前，先关闭正在使用该用户数据目录的桌面窗口，并等待相关 WebView2 进程退出。重建 `profile/` 会重置浏览器缓存、配置和本地存储。清理范围请限定为界面显示的 `webview2` 目录。

## 架构

`gui` 构建将浏览器界面、词条表和本地 HTTP API 嵌入同一个桌面 EXE。WebView2 连接回环监听地址。GUI 同时打开一套可写台账。切换工作区时，先等待当前请求结束、校验目标数据库，再更换 Store，并拒绝旧页面的写入。原生窗口标题跟随工作区和配置语言更新。

`mcp` 构建通过 stdio 提供 JSON-RPC，也支持一次性 CLI 查询。每个进程启动时以只读方式打开一套台账，并在整个生命周期内固定使用该目标。GUI 当前选择作用于当前窗口。每个 MCP 进程独立向所属台账数据库核验临时凭据授权。

| 状态 | 权威存储位置 | 作用范围 |
| --- | --- | --- |
| 界面语言、展示偏好、工作区 ID 和额外登记 | 两个 EXE 旁的 `config.json` | 一套安装 |
| 工作区描述、台账记录、环境、标签、资料引用、编辑锁、凭据授权、备份/提醒元数据 | `<data-dir>/servers.sqlite`，结构版本 20 | 一个工作区 |
| SQLite 快照 | `<data-dir>/backups/` | 一个工作区 |
| WebView2 运行 profile | `<startup-data-dir>/webview2/profile/` | GUI 启动目录 |
| 英文、中文和俄文程序提示 | 嵌入的 `cmd/infra-ai-manager/web/locales.json` | 原生与浏览器 GUI 共用 |

默认入口始终为 EXE 旁的 `data/`。GUI 的 `-data-dir` 选择启动台账和 profile 位置。配置保存 ID 及目录引用，SQLite 保存工作区描述和台账元数据。新工作区通过事务初始化。已有数据库及恢复来源均须采用 schema 20。MCP 以只读方式打开 schema 20，并在启动时读取配置身份及数据库描述。

Schema 20 增加 `servers.environment`、`applications.environment` 和 `applications.backup_location`。`resource_tags` 和 `resource_references` 通过外键关联服务器或应用，并随所属条目级联删除。`record_edit_locks` 为每个锁定条目保存持有者令牌、GUI 会话和创建时间。API 根据该表计算 `writer_active`。SQLite 串行处理锁归属变更和台账写入，使强制接管能够阻止旧窗口保存。锁归属令牌仅在 GUI 编辑协议中使用。

## 源码目录

```text
cmd/infra-ai-manager/    Go 源码、Go 测试与嵌入的 web/ 资源
scripts/                构建与发布脚本
docs/                   MCP 参考文档与截图
tests/                  前端 JavaScript 测试
release/                本地构建与发布产物
```

从仓库根目录执行构建命令。脚本通过自身位置解析仓库路径，生成的 Windows 图标资源位于 `cmd/infra-ai-manager/`，两个可执行文件输出到根目录 `release/`。Go 源码继续使用 `gui` 和 `mcp` 构建标签。

## 构建与打包

Windows 构建需要 Go 1.26 或更新版本和 PowerShell。前端检查需要 Node.js。构建脚本使用固定版本的 `go-winres` 工具，从 `cmd/infra-ai-manager/web/logo.png` 生成嵌入 EXE 的 Windows 图标。如果模块缓存中没有该工具，Go 会下载它。

```powershell
go vet -tags gui ./...
go vet -tags mcp ./...
node --check cmd/infra-ai-manager/web/app.js
node --check cmd/infra-ai-manager/web/i18n.js
node --test tests/*.test.cjs
.\scripts\build.ps1
.\release\infra-ai-manager-mcp.exe version
.\scripts\package-release.ps1
```

`scripts/build.ps1` 会运行 GUI 和 MCP 构建标签的 Go 测试，并将两个程序生成到 `release/`。`scripts/package-release.ps1` 会重新编译程序，检查 MCP 版本是否为 `v3.3.0`，然后生成 ZIP 并输出 SHA-256 校验值。

前端检查覆盖全部支持语言的词条键名与占位符一致性、直接翻译调用、静态无障碍标签、程序自身的 GUI 错误消息、参数原文保留和表单校验提示。GUI 构建标签的 Go 测试还会验证原生提示与嵌入的浏览器资源共用词条表。

Windows amd64 发布 ZIP 包含以下文件。

- 根目录中的 `infra-ai-manager.exe` 和 `infra-ai-manager-mcp.exe`
- 根目录中的 `README.md`、`README_CN.md`、`CHANGELOG.md` 和 `LICENSE`
- `docs/MCP-REFERENCE.md` 及 `docs/img/` 下的四张 README 截图

脚本不会将 `release/` 中的其他文件放入 ZIP。上传前检查 ZIP 文件清单，并将脚本输出的 SHA-256 校验值写入发布记录。

## 许可证

Infra AI Manager 依据 GNU GPL v3.0 许可证发布。详见 [LICENSE](LICENSE)。
