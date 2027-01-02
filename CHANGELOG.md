# Release notes · 发布说明

## v3.6.0

### English

- Expanded collapsed server access methods to show the account, connection target, and status on the first line. SSH authentication and the first line of the notes appear below.
- Restored the last edited field and its text selection when continuing after the unsaved-changes prompt.
- Condensed MCP initialization guidance and made its authorization boundary explicit. Tool-specific instructions remain with their tool definitions.
- Clarified workspace ID and binding checks for multi-workspace MCP use. Resource lookup and credential authorization stay on the selected binding.
- Condensed MCP CLI help while retaining binding verification, authorization steps and privacy boundaries.

### 简体中文

- 服务器访问方式折叠条的主行显示账号、连接目标和状态，次行显示 SSH 认证方式和备注首行。
- 在未保存更改提示中选择继续编辑时，恢复上次编辑的字段及其光标位置或文字选区。
- 精简 MCP 初始化指引并明确用户授权边界。工具专属说明保留在对应工具定义中。
- 明确多工作区 MCP 使用时的工作区 ID 与绑定核对流程。资源查询和凭据授权均保持在选定绑定中。
- 精简 MCP CLI 帮助，同时保留绑定核对、授权步骤和隐私边界。

## v3.5.0

### English

- Aligned GUI list, AI authorization, local API and MCP/CLI text queries with case-insensitive substring matching and all-term matching across fields. Word terms support bounded single-character typo tolerance. Environment and tag filters use case-insensitive complete values.
- Expanded MCP initialization instructions, tool descriptions and CLI help to cover workspace selection, discovery, result identification, scoped credential access and recovery. Application credential discovery uses permitted metadata.
- Documented optional environments and tags, matching rules, information tiers and Agent workflows in both READMEs and the MCP reference. Added shared Go/JavaScript matching fixtures and privacy regression coverage.
- Replaced the workspace banner's ambiguous down arrow with a clear two-way workspace-switch icon. The complete header control remains clickable and opens workspace management.
- Changed the workspace registration form to a clearly labeled operation selector with one submit button. The button label follows the selected registration, creation or edit operation.
- Added the v3 product introduction and linked it from both README versions. The introduction describes the local inventory model, workspace isolation, scoped AI access and the GUI/MCP workflow.

### 简体中文

- GUI 列表、AI 授权、本地 API 和 MCP/CLI 文本查询统一支持忽略大小写的子串匹配，以及跨字段匹配全部关键词。单词支持有限的一处字符拼写容错。环境和标签筛选按完整值匹配，并忽略大小写。
- 完善 MCP 初始化指令、工具描述和 CLI 帮助，涵盖工作区选择、资源检索、结果识别、限定范围的凭据访问及恢复流程。应用凭据定位使用允许共享的元数据。
- 在中英文 README 和 MCP 参考中说明可选环境与标签、匹配规则、信息层级及 Agent 工作流。增加 Go/JavaScript 共用匹配用例和隐私回归覆盖。
- 将工作区横幅中容易误解的向下箭头改为明确的双向工作区切换图标。整个页头控件仍可点击并进入工作区管理。
- 将工作区登记表单改为语义明确的操作模式选择，并保留一个提交按钮。按钮文字会根据登记、创建或编辑操作变化。
- 新增 v3 产品介绍，并在中英文 README 中建立链接。文章说明本地台账模型、工作区隔离、限定范围的 AI 访问以及 GUI/MCP 工作流。

## v3.3.0

### English

- Replaced the full-width workspace banner with a compact persistent header control. Full context is available on hover and through workspace management. Successful workspace switches show a four-second confirmation.
- Made English the source-message and fallback language for browser and native GUI localization. Chinese and Russian translations use English keys. The language selector lists English, Chinese and Russian.
- Grouped Go source, tests and embedded frontend under cmd/infra-ai-manager/, build scripts under scripts/, and the MCP reference and screenshots under docs/. Release packages include the documentation images and preserve their relative links.
- Added database-backed server/application editing locks, `writer_active` status, explicit unlock confirmation and owner tokens that invalidate stale editors after takeover. Editor close, normal exit and workspace switching release session locks.
- Added environments, tags and combined GUI/MCP/CLI filters, plus local file/folder references with per-reference MCP sharing disabled by default.
- Added application backup locations and native folder selection for server/application backup paths. Selected local paths use the executable directory as their relative base where supported.
- Added multiline purpose, dependencies, backup method and runbook fields. Enter inserts new lines in multiline controls. Saving uses a button or Ctrl / Cmd + Enter. Input-method composition is preserved.
- SQLite schema 20 adds inventory metadata tables and application backup locations. New databases initialize directly at schema 20. GUI, MCP and restore validation require schema 20.
- Updated Excel metadata import, English/Chinese/Russian translations, architecture, upgrade guidance and regression checks.
- Made workspace descriptions prominent in the top workspace control, native window title and workspace list. Combined authorization search and segmented view controls, aligned optional resource details and corrected responsive spacing.

### 简体中文

- 将全宽工作区横幅改为常驻页头的紧凑控件，悬停或进入工作区管理可查看完整信息。成功切换工作区后显示四秒确认提示。
- 浏览器与原生 GUI 的本地化统一使用英文源文案和英文回退，中文与俄语翻译使用英文键名。语言选择器依次列出英文、中文和俄语。
- 将 Go 源码、测试及嵌入前端归拢到 cmd/infra-ai-manager/，构建脚本集中到 scripts/，MCP 参考文档及截图集中到 docs/。发布包包含文档图片并保持相对链接有效。
- 增加服务器及应用数据库编辑锁、`writer_active` 状态、解除锁定确认，以及接管后使旧窗口失效的归属令牌。关闭编辑窗口、正常退出和切换工作区时释放当前会话的锁。
- 增加环境、标签及 GUI/MCP/CLI 组合筛选，以及本地文件或文件夹引用。每项引用默认关闭 MCP 共享。
- 增加应用备份位置，为服务器和应用备份路径提供原生文件夹选择。文件系统支持时，选择的本地路径以程序所在目录为相对基准。
- 用途、依赖、备份方式和运行手册支持多行文本。多行控件中按 Enter 换行，通过按钮或 Ctrl / Cmd + Enter 保存，并保留输入法组词行为。
- SQLite schema 20 增加台账元数据表及应用备份位置。新数据库直接初始化为 schema 20，GUI、MCP 及恢复校验统一要求 schema 20。
- 同步 Excel 元数据导入、英文/中文/俄文词条、架构、升级说明和回归检查。
- 在顶部工作区控制条、原生窗口标题及工作区清单突出显示描述。合并授权搜索与分段式视图切换控件，对齐可选资源信息并修正响应式间距。

## v3.1.0

### English

- **Workspace persistence.** SQLite schema 19 adds a singleton workspace description. IDs and directory registrations stay in executable-adjacent configuration. GUI migration from schema 18 creates a verified backup and uses a transaction. MCP requires schema 19 and remains read-only.
- **Workspace lifecycle.** The default entry stays at executable-adjacent `data/`. GUI `-data-dir` selects the initial workspace. Unregistered directories can be registered with an ID. Separate actions register existing inventories or create new ones in empty/new directories. Editors start collapsed.
- **Display preferences.** Servers, applications and AI authorization support independent list/card modes saved in `config.json`. Switching authorization views preserves selection and search.
- **Authorization presentation.** Active grants show scope counts, expiry, countdown, expandable resource details, copy and revoke controls. Server names use the English field in every GUI language.
- **Documentation and localization.** Updated architecture, schema migration, creation, startup selection, backup/restore and configuration guidance. Added English, Simplified Chinese and Russian translations and regression checks.

### 简体中文

- **工作区持久化。** SQLite schema 19 增加单行工作区描述。ID 和目录登记继续保存在 EXE 旁的配置文件。GUI 从 schema 18 升级前创建校验通过的备份，并在事务中迁移。MCP 使用 schema 19，保持只读。
- **工作区生命周期。** 默认入口固定在 EXE 旁的 `data/`。GUI `-data-dir` 选择启动时打开的工作区。未登记目录可设置 ID 后登记。分别支持登记已有台账及在空目录或新目录创建台账。编辑区默认折叠。
- **展示偏好。** 服务器、应用和 AI 授权分别支持列表/卡片展示，并保存到 `config.json`。切换授权展示保留勾选和搜索。
- **授权展示。** 有效授权显示范围数量、到期时间、倒计时、可展开资源明细及复制、撤销操作。所有 GUI 语言均使用服务器英文名字段。
- **文档和本地化。** 同步架构、数据库迁移、创建工作区、启动选择、备份恢复及配置说明，补充英文、简体中文、俄文词条和回归检查。

## v3.0.0

### English

- **MCP template descriptions.** Description comments now use `# Infra AI Manager Workspace description: <description>`. Workspace IDs and binding names retain their configured values.
- **Shared GUI localization.** Browser and native desktop messages now use one embedded English, Simplified Chinese and Russian catalog. Added native startup, command-line validation and inventory storage error translations, localized native workspace titles and home accessibility labels, and initialized startup reminders after loading the configured language. User-authored descriptions preserve their original text.
- **Localization verification.** Added checks for catalog key and placeholder parity, frontend translation calls, static accessibility labels, application-owned GUI errors, native message rendering and validation feedback.
- **Architecture documentation.** Both READMEs document executable roles, state ownership, configuration, workspace switching, startup directory overrides and localization boundaries. Workspace identities remain in `config.json` and SQLite remains schema 18.

### 简体中文

- **MCP 模板描述。** 描述注释改为 `# Infra AI Manager Workspace description: <描述>`。工作区 ID 与绑定名称继续使用配置值。
- **GUI 共用本地化。** 浏览器与原生桌面提示共用一份嵌入的英文、简体中文和俄文词条表。补充原生启动、命令行校验及台账存储错误翻译，并本地化原生工作区标题和主页无障碍标签。启动提醒在配置语言加载后初始化。用户填写的描述保留原文。
- **本地化验证。** 增加词条键名与占位符一致性、前端翻译调用、静态无障碍标签、程序自身 GUI 错误、原生提示渲染及表单校验反馈检查。
- **架构文档。** 两份 README 补充 EXE 职责、状态归属、配置、工作区切换、启动目录参数及本地化边界。工作区身份继续保存在 `config.json`，SQLite 保持结构版本 18。

## v2.5.0

### English

- **Unified local configuration.** The GUI creates `config.json` beside the executable. English is the initial default, and the language selector saves the preference in that file. Configuration writes use cross-process file locking and atomic replacement.
- **Same-window workspaces.** The implicit default workspace has an optional ID, editable description and a fixed startup directory. Additional workspaces support ID, description and directory registration, editing, removal and switching in the current window. Removing a registration preserves inventory files. Stale writes are rejected after a workspace switch.
- **Shared identity and MCP templates.** GUI and MCP share workspace descriptions. Templates use `infra-ai-manager` with an optional `-<id>` suffix and include a description comment. Initialization instructions and `get_workspace` report the description. MCP processes keep their fixed inventory across GUI switches.
- **Data format.** SQLite remains schema 18. All workspace settings are stored outside the database. Preserve `config.json` along with the installation, replace both executables and restart the MCP client.

### 简体中文

- **统一本地配置。** GUI 在 EXE 旁自动生成 `config.json`。首次默认使用英文，语言选择器将偏好保存到该文件。配置写入使用跨进程文件锁和原子替换。
- **同窗口工作区。** 隐式默认工作区支持可选 ID、可编辑描述和固定启动目录。额外工作区支持 ID、描述、目录登记、修改、移除及当前窗口切换。移除登记保留台账文件，切换后拒绝旧页面的保存请求。
- **共享身份与 MCP 模板。** GUI 和 MCP 共用工作区描述。模板使用 `infra-ai-manager` 及可选 `-<id>` 后缀，并包含描述注释。初始化指引和 `get_workspace` 返回描述。GUI 切换时 MCP 继续连接各自固定的台账。
- **数据格式。** SQLite 保持结构版本 18，工作区设置保存在数据库之外。请随安装目录保留 `config.json`，替换两个 EXE 并重启 MCP 客户端。

## v2.4.0

### English

- **Authorization search.** Search inventory fields including purpose and all public/private IPs, plus linked application metadata for servers. Results show matching fields and counts. Server bulk actions affect visible matches. Selected resources remain checked across searches and can be reviewed together. Application cards display their names.
- **File-based workspaces.** Register existing data directories and edit display names from the sidebar workspace entry. Open another workspace in a separate GUI window. Each window and MCP process stays bound to one inventory. Local JSON files store names and directory references.
- **MCP workspace identity.** `get_workspace` and initialization instructions identify the fixed workspace. The GUI generates a distinct Codex binding with an explicit data directory. Project rules can specify the binding, and Agents are guided to clarify ambiguous workspace ownership.
- **Compatibility.** SQLite schema 18 is unchanged. Existing data directories work directly. Replace both executables and restart the MCP client. Preserve workspace JSON configuration separately from SQLite backups when moving the installation.

### 简体中文

- **授权搜索。** 支持用途、全部公网及内网 IP 等台账字段，服务器同时搜索关联应用元数据。结果显示匹配字段和数量。服务器批量操作作用于可见匹配项。切换搜索保留已选资源，并可统一核对。应用卡片正确显示名称。
- **文件式工作区。** 从侧边栏工作区入口登记已有数据目录、修改显示名称，并在独立 GUI 窗口打开其他工作区。每个窗口和 MCP 进程固定连接一套台账。名称和目录引用保存在本地 JSON 文件。
- **MCP 工作区身份。** `get_workspace` 和初始化指引说明固定连接的工作区。GUI 生成含明确数据目录的独立 Codex 绑定。项目规则可以指定绑定，归属不明确时引导 Agent 先确认。
- **兼容性。** SQLite 结构保持版本 18，现有数据目录可直接使用。替换两个 EXE 并重启 MCP 客户端。移动安装目录时，需在 SQLite 备份之外单独保留工作区 JSON 配置。

## v2.3.0

### English

- **Linked applications in server queries.** `list_servers` and `search_servers` now include minimal summaries of applications linked to each server. Each summary contains the application ID, name, status, and purpose.
- **Compatibility.** SQLite schema 18 is unchanged. Inventory data and existing MCP tools remain compatible. Replace both executables and restart the MCP client after upgrading.

### 简体中文

- **服务器查询显示关联应用。** `list_servers` 和 `search_servers` 现在会为每台服务器返回关联应用的最小摘要。每个摘要包含应用 ID、名称、状态和用途。
- **兼容性。** SQLite 数据库结构仍为版本 18。现有台账数据和 MCP 工具保持兼容。升级时请替换两个 EXE 并重启 MCP 客户端。

## v2.1.0

### English

- **Complete GUI localization.** The GUI now supports Simplified Chinese, English, and Russian across main pages, dialogs, forms, authorization, backup and recovery, import previews, confirmations, validation messages, and error messages.
- **Persistent language preference.** The language selector stores the selected locale in the WebView2 profile with the `infra-ai-manager-locale` cookie and restores it on the next launch.
- **Database compatibility.** SQLite schema 18 is unchanged. Existing inventory data, backups, and MCP contracts remain compatible. Follow the [upgrade instructions](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README.md#install-or-upgrade) when replacing both executables.

### 简体中文

- **GUI 全面国际化。** 主页面、弹窗、表单、AI 授权、备份与恢复、导入预览、确认框、校验提示和错误提示均支持简体中文、英文和俄文。
- **语言偏好持久化。** 语言选择器使用 WebView2 profile 中的 `infra-ai-manager-locale` Cookie 保存选择，程序下次启动时自动恢复。
- **数据库兼容性。** SQLite 结构仍为版本 18。现有台账数据、备份和 MCP 契约保持兼容。替换两个 EXE 时请按[升级说明](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README_CN.md#安装与升级)操作。

## v2.0.0

### English

- **Inventory navigation.** Server rows show linked application counts and open the matching application list. Application rows open their linked server.
- **Search and sorting.** Visible matches are highlighted. Results matched through fields hidden from the list identify those fields. Recent-update sorting defaults to newest first.
- **Forms and narrow layouts.** Server address and connection fields appear earlier in the form. Application saving reports progress and retains form values after errors. Narrow inventory lists use labeled cards, and form actions stay available while scrolling.
- **Upgrade.** SQLite schema 18 is unchanged. Follow the [upgrade instructions](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README.md#install-or-upgrade). Back up the inventory, close the GUI and MCP processes, replace both executables, and retain the data directory.

### 简体中文

- **台账导航。** 服务器行显示关联应用数量，并可打开对应的应用筛选结果。应用行可打开所属服务器。
- **搜索与排序。** 可见命中内容会高亮显示。若命中列表未显示的字段，结果会标出字段名称。「最近更新」默认按最新记录优先排序。
- **表单与窄屏布局。** 服务器地址和访问方式字段前置。应用保存时显示进度，出错后保留已填内容。窄窗口清单使用带字段名的卡片，滚动表单时保存操作保持可用。
- **升级。** SQLite 数据库结构仍为版本 18。请按[升级说明](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README_CN.md#安装与升级)操作。先备份台账，关闭 GUI 和 MCP 程序，再替换两个 EXE 并保留现有数据目录。

## v1.5.1

### English

- **Agent authorization recovery.** MCP initialization, tool descriptions, unlock responses, and CLI help guide Agents to reuse an existing active user-provided code in each new or restarted MCP process. Recovery retries the credential request once.
- **Authorization errors.** Distinguish a process awaiting unlock, an expired authorization, a revoked or removed grant, a scope mismatch, and an unverifiable code. Unlock responses include the absolute expiry time and remaining lifetime.
- **Upgrade.** Uses SQLite schema 18. Replace both executables and restart the MCP client to load the updated Agent guidance. Follow the [upgrade instructions](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README.md#install-or-upgrade).

### 简体中文

- **Agent 授权恢复。** MCP 初始化说明、工具描述、解锁返回信息和 CLI 帮助会指导 Agent 在新进程或重启后复用用户已提供且仍有效的授权码。恢复解锁后重试一次凭据请求。
- **授权错误。** 区分当前进程待解锁、授权到期、授权已撤销或删除、资源范围不符以及授权码无法验证。解锁结果包含绝对到期时间和剩余有效期。
- **升级。** 使用 SQLite 数据库结构版本 18。替换两个 EXE 并重启 MCP 客户端，以加载更新后的 Agent 指导。详见[升级说明](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README_CN.md#安装与升级)。

## v1.5.0

### English

- **Authorization duration.** Choose 15 minutes (the default), 1 hour, 6 hours, 12 hours, or a custom integer from 10 to 720 minutes. The validity period starts at generation. Each credential read checks the authorization's expiry time and scope.
- **Expired authorization cleanup.** The GUI deletes expired database authorizations and their resource scopes at startup, every minute while running, and when generating a new authorization. Codes expire while the GUI is closed. Remaining expired records are cleaned at the next GUI startup.
- **Upgrade.** v1.5.0 uses SQLite schema 18, shared with v1.1.0 and v1.3.0. Follow the [upgrade instructions](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README.md#install-or-upgrade).

### 简体中文

- **授权时长。** 可选择默认的 15 分钟、1 小时、6 小时、12 小时，或输入 10–720 的整数分钟。有效期从生成时开始计算。每次读取凭据都会检查授权到期时间和资源范围。
- **过期授权清理。** GUI 在启动时、运行期间每分钟以及生成新授权时，删除数据库中的过期授权及其资源范围。GUI 关闭期间授权仍会按时到期，遗留的过期记录在下次启动 GUI 时清理。
- **升级。** v1.5.0 使用 SQLite 数据库结构版本 18，与 v1.1.0、v1.3.0 一致。详见[升级说明](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README_CN.md#安装与升级)。

## v1.3.0

### English

- **AI Authorization.** Server cards show the primary IP and support selecting all servers or inverting the selection. Authorization codes generated in the current desktop session can be viewed and copied during their five-minute lifetime.
- **Key files.** Each connection method has Import and Export actions for both key fields. Imported keys are stored when you save the server.
- **Key-only SSH.** Displayed and copied commands include `-i "<私钥路径>"`. Replace the placeholder with your local private key path.
- **Windows icon.** The desktop app uses the project logo in its sidebar and native window. Both Windows executables embed the icon for Explorer and shortcuts.
- **Upgrade from v1.1.0.** Both versions use SQLite schema 18. Replace the executables and keep the existing data directory. See the [upgrade instructions](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README.md#install-or-upgrade).

### 简体中文

- **AI 授权。** 服务器卡片显示主要 IP，并提供「全选」和「反选」。本次桌面程序运行期间生成的授权码，可在五分钟有效期内再次查看和复制。
- **密钥文件。** 每条访问方式的公钥和私钥字段均提供「导入」和「导出」。点击「保存服务器」后，导入的密钥才会写入台账。
- **仅密钥 SSH。** 显示和复制的命令包含 `-i "<私钥路径>"`。运行前请将占位符替换为本机私钥文件的路径。
- **Windows 图标。** 桌面程序的侧栏和原生窗口使用项目 Logo。两个 Windows EXE 都嵌入了图标，供资源管理器和快捷方式显示。
- **从 v1.1.0 升级。** 两版使用相同的 SQLite 数据库结构（版本 18）。替换 EXE 并保留原数据目录。详见[升级说明](https://github.com/MeowLove/Infra-AI-Manager/blob/cd9a9ac5f480e13d8472165767e36578e400b439/README_CN.md#安装与升级)。
