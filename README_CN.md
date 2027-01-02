# Infra AI Manager

[English](README.md) · [官网](https://www.cxthhhhh.com/2026/12/28/infra-ai-manager-v3.html) · [下载](https://github.com/MeowLove/Infra-AI-Manager/releases) · [发布说明](CHANGELOG.md) · [MCP 参考](docs/MCP-REFERENCE.md)

**v3.6.0 · Windows 桌面程序 · SQLite schema 20**

Infra AI Manager 通过本地工作区管理服务器台账、应用资料和连接凭据。在桌面程序中维护记录，将 AI 客户端接入指定工作区，并在任务需要时临时授权读取所选资源的凭据。

产品模型、工作区架构和 AI 协作流程见 [Infra AI Manager v3 产品介绍](https://www.cxthhhhh.com/2026/12/28/infra-ai-manager-v3.html)。

## 可以管理什么

- **服务器和应用**，包含部署资料、连接方式、记录关联、环境和标签。
- **独立工作区**，用于个人、公司或项目基础设施。每个工作区拥有独立数据库、描述、备份和凭据授权。
- **可搜索的台账视图**，支持筛选、排序、关联跳转，以及各页面独立保存的列表或卡片偏好。
- **本地资料引用和备份位置**，支持原生文件或文件夹选择，并可逐项设置资料引用的 MCP 共享权限。
- **协同编辑保护**，通过数据库记录锁协调编辑，并为遗留锁提供明确的接管操作。
- **限定范围的 AI 访问**，通过只读 MCP 服务和桌面程序生成的临时凭据授权码完成。
- **本地备份和 Excel 导入**，以及英文、简体中文和俄文界面。首次默认使用英文。

## 桌面程序截图

点击缩略图可查看完整尺寸的截图。

<table>
  <tr>
    <td><a href="docs/img/Demo-Servers.jpg"><img src="docs/img/Demo-Servers.jpg" alt="服务器台账" width="360"></a><br><strong>服务器</strong></td>
    <td><a href="docs/img/Demo-Application.jpg"><img src="docs/img/Demo-Application.jpg" alt="应用台账" width="360"></a><br><strong>应用</strong></td>
  </tr>
  <tr>
    <td><a href="docs/img/Demo-AI-Authorization.jpg"><img src="docs/img/Demo-AI-Authorization.jpg" alt="AI 授权" width="360"></a><br><strong>AI 授权</strong></td>
    <td><a href="docs/img/Demo-Backup-Recovery.jpg"><img src="docs/img/Demo-Backup-Recovery.jpg" alt="备份与恢复" width="360"></a><br><strong>备份与恢复</strong></td>
  </tr>
  <tr>
    <td><a href="docs/img/Demo-Workspaces.jpg"><img src="docs/img/Demo-Workspaces.jpg" alt="工作区登记与切换" width="360"></a><br><strong>工作区</strong></td>
    <td></td>
  </tr>
</table>

## 快速开始

1. 下载 Windows amd64 ZIP，解压到具有写入权限的本地目录。
2. 将 `infra-ai-manager.exe` 和 `infra-ai-manager-mcp.exe` 放在一起。桌面程序需要 Microsoft Edge WebView2 Runtime。
3. 启动 `infra-ai-manager.exe`。程序会在 EXE 旁创建 `config.json` 和位于 `data/` 的默认工作区。
4. 添加服务器和应用。通过**工作区**页面填写当前台账的用途描述，或创建其他工作区。
5. 接入 AI 客户端时，复制当前工作区生成的 MCP 配置，并按下文完成设置。

当前版本创建并打开 SQLite schema 20 台账。已有数据库及恢复来源均须采用 schema 20。

## 工作区与配置

### 创建、登记和切换

紧凑工作区控件常驻页头，展示当前名称和单行描述。悬停可查看完整文本，点击可打开工作区管理。窄窗口会将控件放在页面标题下方。切换工作区后显示约四秒的确认提示。原生窗口标题也包含工作区名称和描述。在登记表单中，先选择“登记已有工作区”或“创建新工作区”，再使用唯一的操作按钮提交。

- **默认工作区**始终指向 EXE 旁的 `data/`。可以编辑其 ID 和数据库描述，目录固定。
- **创建新工作区**会初始化一个空目录或新目录，并以唯一 ID 登记。点击**切换工作区**后进入该台账。
- **登记已有工作区**会校验并登记包含现有 schema 20 台账的目录。
- 其他登记项支持修改 ID 和目录。移除登记会保留台账文件。移除当前使用的登记项时，GUI 会切回默认工作区。

工作区 ID 决定 MCP 绑定名称。ID 使用 1–48 个小写字母、数字、连字符或下划线，以字母或数字开头。默认工作区还允许使用空 ID。其他工作区目录须为绝对路径。

描述用于说明台账用途，例如“个人基础设施”或“公司生产基础设施”。描述为单行文本，最多 240 个字符，保存在工作区数据库中。当前描述与登记信息分开编辑。描述随数据库备份保存，并由 GUI 和 MCP 共享。

### EXE 旁的配置文件

`config.json` 保存整个安装目录共用的语言、页面显示偏好、工作区 ID 和其他目录登记信息。固定默认目录根据 EXE 位置计算。以下示例将默认工作区命名为 `personal`，并登记一个公司工作区。

```json
{
  "language": "en",
  "default_workspace_id": "personal",
  "workspaces": [
    { "id": "company", "data_dir": "D:\\Infrastructure\\Company" }
  ],
  "views": {
    "servers": "list",
    "applications": "list",
    "ai_authorization": "cards"
  }
}
```

语言支持 `en`、`zh-Hans` 和 `ru`。各视图支持 `list` 或 `cards`。GUI 会自动保存这些设置。配置更新使用共享的 `config.json.lock` 文件和原子替换。空锁文件会保留在磁盘上，操作系统锁仅在更新配置期间持有。

语言选择器依次列出英文、中文和俄语。浏览器与原生 GUI 的共享词条表以英文源文案定义，并以英文作为回退语言。中文和俄语使用这些英文文案作为翻译键。台账内容和工作区描述保留用户填写的语言。

### 启动时选择工作区

普通 GUI 启动会打开固定默认工作区。通过 `-data-dir` 可以选择其他初始台账。

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infrastructure\Company'
```

已登记的目录使用配置中的 ID。未登记的目录作为临时工作区打开，可在 GUI 中登记。使用该启动参数时，固定默认入口和 EXE 旁的 `config.json` 仍然可用。窗口内切换工作区时，GUI 持续使用启动时选定的 WebView2 profile。

## 通过 MCP 接入 AI

### 为目标工作区生成配置

打开**工作区**页面，切换到目标台账，复制生成的 Codex 配置。模板包含 EXE 和数据目录的绝对路径、描述注释，以及工作区对应的绑定名称。

| 工作区 ID | MCP 绑定名称 |
| --- | --- |
| 默认 ID 为空 | `infra-ai-manager` |
| `personal` | `infra-ai-manager-personal` |
| `company` | `infra-ai-manager-company` |

将两个 EXE 与同一份 `config.json` 放在一起，确保它们解析到相同的 ID 和登记信息。修改配置、工作区 ID 或描述后，重启对应的 MCP 服务。

### Codex

将生成的 TOML 合并到 `%USERPROFILE%\.codex\config.toml`。受信任项目的 `.codex/config.toml` 可以保存项目级 MCP 设置。例如，以下两项分别接入个人和公司台账。请修改所有示例路径，并使用桌面程序中已登记的 ID。

```toml
# Infra AI Manager Workspace description: Personal infrastructure
[mcp_servers.infra-ai-manager-personal]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = ["-data-dir", "C:\\Infra-AI-Manager\\data"]

# Infra AI Manager Workspace description: Company production infrastructure
[mcp_servers.infra-ai-manager-company]
command = "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe"
args = ["-data-dir", "D:\\Infrastructure\\Company"]
```

使用第一项时，将默认工作区 ID 设置为 `personal`。保留空 ID 时，程序生成的模板使用 `infra-ai-manager` 绑定名称。每个 MCP 进程打开一套固定台账。GUI 切换工作区作用于当前 GUI 窗口。AI 客户端会将配置中的 EXE 作为本地 STDIO 服务启动。

请检查各项目在客户端中实际启用的 MCP 服务。每个已连接实例都会向 Agent 提供允许读取的台账元数据。项目规则用于引导工作区选择，客户端启用设置用于控制接入哪些台账。当前配置选项见 [Codex 官方 MCP 指南](https://developers.openai.com/codex/mcp/)。

### 其他本地 MCP 客户端

使用支持启动本地 STDIO MCP 服务的客户端。命令填写 `infra-ai-manager-mcp.exe` 的绝对路径，参数通过 `-data-dir` 指定目标工作区目录。采用 `mcpServers` JSON 配置的客户端，例如 Claude Desktop，可以在其 MCP 配置中使用以下形式。

```json
{
  "mcpServers": {
    "infra-ai-manager-company": {
      "command": "C:\\Infra-AI-Manager\\infra-ai-manager-mcp.exe",
      "args": ["-data-dir", "D:\\Infrastructure\\Company"]
    }
  }
}
```

将该项与客户端现有设置合并，然后重启 MCP 连接。直接启动 EXE 且未提供 CLI 命令时，程序会运行 STDIO 服务并等待 MCP 请求。

### 帮助 Agent 选择工作区

初始化会显示固定工作区的名称、ID 和 Codex 绑定。查询台账或凭据前，应在选定绑定上调用 `get_workspace`，并将返回的 `id` 和 `mcp_name` 与任务目标核对。资源 ID 和授权均属于该绑定对应的数据库，因此资源查询、解锁和凭据读取应保持在同一绑定中。目标工作区不存在或归属不明确时，应询问用户。工作区描述会作为 Agent 可见的路由文字，因此不要写入敏感信息。请在任务或项目规则中指定目标绑定。项目规则可以保持简短。

```text
本项目的服务器和应用使用 infra-ai-manager-company。查询前通过 get_workspace 确认工作区。仅读取桌面授权范围内的凭据，远程操作使用另行授权的工具。
```

同时连接多个台账且归属不清楚时，Agent 应询问用户使用哪个工作区。工具定义说明各自的输入参数。凭据错误会提供适用于当前授权状态的恢复步骤。

### 查询元数据并授权凭据

1. 通过 `get_workspace` 确认工作区。
2. 通过 `list_servers` 或 `list_applications` 查看概览，通过 `search_servers` 或 `search_applications` 查询运维详情。搜索忽略大小写，支持输入记得的部分文字。空格分隔的每个词须在可搜索字段中命中，词序可以不同。这些工具支持忽略大小写的 `environment` 和 `tag` 完整值筛选。已连接客户端可以直接查询元数据。
3. 需要凭据时，在对应工作区打开 **AI 授权**。可按名称、ID、用途、IP 或其他台账字段搜索。服务器匹配还包含关联应用元数据。空格分隔的关键词须全部匹配。可按需切换列表或卡片视图。
4. 选择需要读取凭据的服务器和应用。切换搜索词后保留勾选。核对完整选择范围，设置有效期并生成授权码。服务器与应用的凭据范围分别勾选。
5. 将授权码提供给 Agent。Agent 先调用 `unlock_credentials`，再通过准确的资源标识调用 `get_server_access` 或 `get_application_access`。建议使用台账查询返回的 ID。

先输入少量记得的关键词，例如 `prod finance` 可以分别命中不同字段中的 `Production` 和 `Finance`。由 4–128 个字符组成的单词还允许一处字符插入、删除、替换或相邻字符交换，例如 `prodution` 可以匹配 `production`。包含标点的关键词及短关键词按字面子串匹配。没有结果时，可缩短关键词或移除筛选。结果较多时，通过 ID、名称、环境和标签确认目标资源。应用查询还可以使用 `server_id` 缩小范围。搜索结果继续使用现有 JSON 数组格式。

默认有效期为 15 分钟，也可选择 1、6 或 12 小时，或自定义 10–720 分钟。有效期从生成授权码时开始计算。当前有效授权展示资源范围和到期时间，并支持撤销。

每个 MCP 进程分别保存解锁状态。新 Agent 会话或 MCP 重启后，复用用户已为本次任务提供的有效授权码。遇到 `AUTHORIZATION_REQUIRED` 时，使用该码调用 `unlock_credentials`，并重试一次凭据查询。恢复失败时遵循返回的具体指引。授权已过期、已撤销或范围不足时，需要适用的有效授权。

GUI 将可复制的授权码保存在内存中，直到过期、撤销或退出。SQLite 保存授权码哈希、范围和到期时间。已生成的授权码在 GUI 关闭后仍可使用，直到过期或撤销。重新打开 GUI 后可查看已保存的授权详情。工具参数、返回字段和错误处理见 [MCP 参考](docs/MCP-REFERENCE.md)。

### AI 可以读取哪些信息

| 信息 | 访问方式 |
| --- | --- |
| 工作区身份、服务器与应用概览、允许共享的运维详情 | 已连接 MCP 客户端可以读取 |
| 已启用且未标记私有的服务器连接方式，以及应用管理员凭据 | 需要覆盖对应资源的有效授权码 |
| 私有备注、服务器负责人、序列号、采购与保修信息、备份位置、未共享的资料引用 | 保留在桌面台账中 |
| 标记为私有的服务器连接方式 | 保留在桌面台账中，凭据授权后也适用 |
| 明确允许 MCP 共享的本地资料引用 | 运维搜索结果包含路径元数据 |

MCP 以只读方式打开 SQLite。凭据解锁成功后，MCP 会提醒 Agent 核对远程目标和具体操作是否已获用户授权。任务结束或授权失效时，以先发生者为准，Agent 删除自己为该任务创建的临时凭据副本。再次需要时，凭有效授权通过 MCP 重新获取。远程会话和引用文件读取使用另行授权的工具。当前数据库及其备份以明文保存密码和密钥。请保护这些文件的存储位置，并仅向预期客户端提供授权码。

## 日常使用

### 搜索、筛选和关联跳转

服务器和应用支持文本搜索、环境与标签筛选、排序，以及列表或卡片视图。台账列表、AI 授权页和 MCP 搜索均忽略大小写，支持子串匹配，并在可搜索字段中匹配全部空格分隔的关键词。由 4–128 个字符组成的单词允许一处拼写差异。字面匹配会高亮，匹配字段标签用于解释其他命中。环境与标签筛选按完整值匹配，并忽略大小写。会话期间，各列表独立保留搜索、筛选和排序。**重置**会清空条件，并恢复按名称升序排列。

服务器行显示关联应用数量，并可打开筛选后的应用列表。应用行可以跳转到关联服务器。窄窗口中的列表支持横向滚动。AI 授权拥有独立显示偏好，切换视图时保留资源选择。当前有效授权中的服务器名称在不同界面语言下统一使用英文名称字段。

### 编辑记录与填写本地路径

- 用途、备注、采购与保修信息、依赖、备份方式和运行手册等字段支持多行文本。在这些字段中按 Enter 换行，通过按钮或 Ctrl / Cmd + Enter 保存。
- 打开服务器或应用编辑窗口会取得数据库记录锁。关闭编辑窗口、正常退出或切换工作区时释放当前会话的锁。异常退出后，可以通过**解除锁定并编辑**确认接管。原编辑窗口须重新打开记录后才能保存。
- 每条记录支持可选的环境和可选的逗号分隔标签。环境填写一个值，例如 `production` 或 `staging`。标签可填写多个分类，例如 `finance`、`database` 或 `monitoring`。服务器和应用分别保存自己的值。每个值最多 48 个字符，每条记录最多 32 个标签。记录还可以添加带标签的文件或文件夹引用。每项引用的**向 MCP 共享此路径**开关默认关闭。
- **选择文件夹**用于记录备份位置，**选择路径**用于选择资料引用。文件系统支持时，本地路径使用 EXE 目录作为相对基准。跨磁盘路径保留为绝对路径。移动或备份台账时，请另外保留引用文件。
- Excel 导入支持预览，为新记录生成 ID 并重新建立导入关联。可选元数据包含环境、标签、备份位置和本地资料引用。

### 维护连接方式

连接方式支持 SSH、RDP、VNC、Web Console、WinRM 和 Other。每项连接可以跟随服务器首选 IP，也可使用自定义地址。为跟随首选 IP 的连接生成命令前，请为选定的 IP 类型填写有效地址。

导入密钥会填充编辑字段，保存服务器后写入台账。导出密钥会保存当前字段内容。请将单独存储的口令与凭据记录妥善保管。仅密钥 SSH 命令包含本地私钥路径占位符，使用前请替换为实际密钥文件路径。

## 备份与恢复

**备份/恢复**支持创建手动快照，并列出可下载的 SQLite 备份。程序创建每日快照，保留最近 14 份每日备份，并在删除记录前另建快照。记录中的备份位置字段用于说明该资源的备份目的地。台账快照保存在工作区的 `backups/` 目录。

通过 `-check` 检查数据库完整性。恢复前，关闭所有使用目标工作区的 GUI 和 MCP 进程。请将以下示例路径替换为目标台账和备份文件。

```powershell
.\infra-ai-manager.exe -data-dir 'D:\Infrastructure\Company' -check
.\infra-ai-manager.exe -data-dir 'D:\Infrastructure\Company' -restore 'D:\Backups\inventory.sqlite'
```

恢复通过离线 `-restore` 命令完成。程序校验备份与暂存副本，将当前数据库及日志文件保留为带 `.pre-restore-...` 后缀的文件，再验证恢复后的数据库。替换失败时会尝试还原保留文件。

请单独备份 `config.json`，以保留工作区 ID、目录登记和偏好。工作区描述及资料引用元数据包含在数据库快照中，引用文件需要另行复制。

**备份/恢复**也会显示 WebView2 存储大小与位置。GUI 复用启动工作区的 `webview2/profile/`。超过 500 MiB 时会在启动时提醒，两次提醒至少间隔 30 天。维护该 profile 前，请关闭相关桌面窗口，并等待 WebView2 进程退出。

## 数据布局与架构

| 位置 | 内容 |
| --- | --- |
| `<exe-dir>/config.json` | 语言、显示偏好、默认工作区 ID 和其他登记信息 |
| `<exe-dir>/config.json.lock` | 共享配置写入锁文件 |
| `<exe-dir>/data/` | 固定默认工作区 |
| `<data-dir>/servers.sqlite` | Schema 20 台账、描述、标签、资料引用、记录锁、凭据授权、备份与提醒元数据 |
| `<data-dir>/backups/` | SQLite 快照 |
| `<startup-data-dir>/webview2/profile/` | 持久化 GUI 浏览器 profile |

Go 的 `gui` 构建将前端、共享词条表和回环 HTTP API 嵌入同一个桌面 EXE，同时管理一个可写工作区。工作区切换会校验目标，并拒绝旧页面的写入。`mcp` 构建通过 STDIO 提供 JSON-RPC 和一次性 CLI 查询，每个进程固定使用一套只读台账。

## 跨平台移植

程序使用 Go 实现台账和 MCP 逻辑，并将 HTML、CSS、JavaScript 界面嵌入桌面程序，通过原生 WebView 展示。移植到其他操作系统时，前端和大部分共用程序逻辑可以复用。MCP 服务是独立的 Go 构建入口。

目前 GUI 实现和打包发布仅面向 Windows。桌面窗口通过 `go-webview2` 使用 Microsoft Edge WebView2，文件和文件夹选择使用 Windows API。因此，制作 macOS 或 Linux GUI 版本还需要适配对应平台的 WebView、原生文件与文件夹选择对话框、启动和错误处理方式，以及构建和打包流程。Go 交叉编译本身不会提供这些平台集成。开发者可以在复用现有前端和共用 Go 代码的基础上，完成并测试相应适配。

## 构建与打包

在 Windows 上使用 Go 1.26 或更新版本、PowerShell 和 Node.js 构建。从仓库根目录执行以下命令。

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

构建脚本运行两种构建标签的测试，并将两个 EXE 输出到 `release/`。脚本使用固定版本的 `go-winres` 生成 Windows 图标资源。打包脚本重新编译程序、检查文档对应版本，并生成 `release/Infra-AI-Manager-v3.6.0-windows-amd64.zip` 及 SHA-256 结果。ZIP 包含两个 EXE、中英文 README、更新日志、许可证、MCP 参考和五张截图，涵盖服务器、应用、AI 授权、备份与恢复以及工作区。

```text
cmd/infra-ai-manager/    Go 源码、Go 测试与嵌入的 web/ 资源
scripts/                构建与发布脚本
docs/                   MCP 参考文档与截图
tests/                  前端 JavaScript 测试
release/                本地构建与发布产物
```

脚本根据自身位置解析仓库路径。构建产物和本地运行数据已被 Git 忽略。运行 `.\release\infra-ai-manager-mcp.exe help` 查看 CLI 命令和筛选方式，完整查询约定见 [MCP 参考](docs/MCP-REFERENCE.md)。

## 许可证

采用 GNU General Public License v3.0 发布。参见 [LICENSE](LICENSE)。
