"use strict";

const localeOptions = [
  ["zh-Hans", "中文"],
  ["en", "English"],
  ["ru", "Русский"],
];
const localeCookieName = "infra-ai-manager-locale";
const localeCatalog = {
  en: {
    "主导航": "Main navigation", "本地基础设施台账": "Local infrastructure inventory", "工作空间": "Workspace", "功能页面": "Workspace pages", "服务器": "Servers", "应用": "Applications", "AI 授权": "AI authorization", "备份/恢复": "Backup / restore", "本地工作空间": "Local workspace", "数据保存在此设备": "Data stays on this device", "正在连接": "Connecting", "基础设施工作台": "Infrastructure workspace", "台账概况": "Inventory overview", "服务器总数": "Total servers", "应用总数": "Total applications", "最近备份": "Latest backup", "台账与备份以明文保存。MCP 默认可读取非敏感信息，读取账号和密码需要临时授权。": "Inventory and backups are stored as plain text. MCP can read non-sensitive information by default. Credentials require temporary authorization.", "未保存内容": "Unsaved changes", "放弃未保存的更改？": "Discard unsaved changes?", "已填写的内容将会丢失。你可以继续编辑，或确认放弃这些更改。": "Your changes will be lost. Continue editing or discard them.", "继续编辑": "Continue editing", "放弃更改": "Discard changes",
    "新增服务器": "Add server", "新增应用": "Add application", "生成授权码": "Generate code", "立即备份": "Back up now", "集中管理服务器、连接方式与部署信息。": "Manage servers, access methods, and deployment information.", "关联基础设施，整理应用访问与部署信息。": "Organize application access and deployment information with infrastructure links.", "选择资源，为当前 Agent 开放短时凭据访问。": "Select resources to grant the current agent temporary credential access.", "保存台账快照，管理数据恢复与本地存储。": "Save inventory snapshots and manage recovery and local storage.", "尚无备份": "No backups yet", "本机服务已连接": "Local service connected", "连接失败": "Connection failed", "读取失败": "Read failed", "搜索": "Search", "筛选": "Filter", "排序": "Sort", "全部": "All", "状态": "Status", "类型": "Type", "服务商": "Provider", "地区 / 机房": "Region / facility", "机柜位置": "Rack position", "英文名称": "English name", "中文名称": "Chinese name", "操作系统": "Operating system", "最近更新": "Last updated", "用途": "Purpose", "序列号": "Serial number", "MAC 地址": "MAC address", "采购与保修": "Purchase and warranty", "公网 IPv4": "Public IPv4", "公网 IPv6": "Public IPv6", "内网 IP": "Private IP", "系统": "System", "系统版本": "System version", "负责人": "Owner", "名称、IP、序列号、MAC、位置或用途": "Name, IP, serial number, MAC, location, or purpose", "暂无服务器": "No servers", "导入现有 Excel 台账，或新增第一台服务器。": "Import an existing Excel inventory or add the first server.", "所属服务器": "Server", "部署方式": "Deployment mode", "应用名称": "Application name", "服务器英文名": "Server English name", "服务器中文名": "Server Chinese name", "访问地址": "Access address", "端口": "Port", "所属服务器 ID": "Server ID", "平台 / 镜像版本": "Platform / image version", "名称、用途、地址、端口或服务器": "Name, purpose, address, port, or server", "暂无应用": "No applications", "可以新增应用并关联服务器。": "Add an application and link it to a server.", "未关联服务器": "No linked server", "未填写": "Not specified", "降序": "Descending", "升序": "Ascending", "按": "Sort by", "当前": "Current", "切换为": "Switch to", "清除全部": "Clear all", "访问方式": "Access method", "没有匹配项": "No matches", "请调整搜索词、筛选条件，或点击清除全部。": "Adjust the search or filters, or clear all.", "服务器清单": "Server inventory", "输入即搜索，可组合筛选并调整排序。": "Type to search, combine filters, and change sorting.", "首选连接": "Primary connection", "IP 地址": "IP address", "操作": "Actions", "认证方式未指定": "Authentication method not specified", "未设置首选连接": "No primary connection", "未标记类型": "Type not set", "复制首选连接信息": "Copy primary connection details", "复制连接": "Copy connection", "详情 / 编辑": "Details / edit", "删除": "Delete", "仅密码": "Password only", "仅密钥": "Key only", "密码 + 密钥": "Password + key", "基本信息": "Basic information", "服务器名称（英文）": "Server name (English)", "服务器名称（中文）": "Server name (Chinese)", "维护中": "Maintenance", "已停用": "Disabled", "已销毁": "Decommissioned", "未知": "Unknown", "在用": "Active", "运行中": "Running", "云服务器": "Cloud server", "物理服务器": "Physical server", "虚拟机": "Virtual machine", "网络设备": "Network device", "个人电脑": "Personal computer", "其他": "Other", "主要 IP 类型": "Primary IP type", "地址与位置": "Address and location", "宿主服务器": "Host server", "资产信息": "Asset information", "采购与保修信息": "Purchase and warranty information", "系统与资源": "System and resources", "CPU 型号": "CPU model", "CPU 核心数": "CPU cores", "内存（MB）": "Memory (MB)", "磁盘（GB）": "Disk (GB)", "运维补充": "Operations notes", "备份位置": "Backup location", "最后核验日期": "Last verified", "备注": "Notes", "私密备注": "Private notes", "无": "None", "请选择": "Select", "显示": "Show", "隐藏": "Hide", "复制": "Copy", "编辑服务器": "Edit server", "新增访问方式": "Add access method", "取消": "Cancel", "保存服务器": "Save server", "保存中…": "Saving…", "服务器已保存": "Server saved", "导入": "Import", "导出": "Export", "首选": "Primary", "公钥": "Public key", "私钥": "Private key", "私有 · MCP 不可见": "Private · hidden from MCP", "复制账号": "Copy username", "复制密码": "Copy password", "协议": "Protocol", "SSH 认证方式": "SSH authentication", "地址来源": "Address source", "使用服务器主要 IP": "Use server primary IP", "自定义地址": "Custom address", "自定义地址": "Custom address", "用户名": "Username", "密码": "Password", "域 / 工作组": "Domain / workgroup", "启用": "Enabled", "首选方式": "Primary method", "私有访问方式": "Private access method", "私钥口令": "Key passphrase", "复制失败，请检查桌面应用的剪贴板权限": "Copy failed. Check desktop clipboard permissions.", "应用清单": "Application inventory", "输入即搜索，可按状态、所属服务器和部署方式组合筛选。": "Type to search, then filter by status, server, or deployment mode.", "未关联": "Unlinked", "域名 / 访问地址": "Domain / access URL", "对外端口": "Public port", "管理员凭据": "Administrator credentials", "应用管理员账号": "Application admin username", "应用管理员密码": "Application admin password", "部署信息": "Deployment information", "数据目录": "Data directory", "配置目录": "Configuration directory", "数据库 / 关键依赖": "Database / key dependencies", "备份方式": "Backup method", "自动更新": "Automatic updates", "部署脚本 / 运行手册": "Deployment script / runbook", "编辑应用": "Edit application", "保存应用": "Save application", "应用已保存": "Application saved", "删除应用记录吗？删除前会自动创建备份。": "Delete this application record? A backup is created first.", "应用已删除，删除前备份已创建": "Application deleted. A pre-delete backup was created.", "暂无备份": "No backups", "SQLite 备份": "SQLite backups", "每日保留最近 14 份；删除记录前会另建手动备份。": "Daily backups keep the latest 14 files. A manual backup is created before deleting records.", "文件": "File", "创建时间": "Created", "大小": "Size", "恢复说明": "Recovery notes", "WebView2 存储": "WebView2 storage", "正在统计占用…": "Calculating usage…", "查找资源": "Find resources", "搜索资源名称或 ID": "Search resource name or ID", "全选": "Select all", "反选": "Invert selection", "生成临时授权": "Generate temporary authorization", "当前有效授权": "Current authorizations", "撤销": "Revoke", "确认撤销": "Confirm revoke", "授权已撤销": "Authorization revoked", "每日": "Daily", "手动": "Manual", "下载": "Download", "预览结果": "Preview", "名称": "Name", "来源 ID": "Source ID", "取消预览": "Cancel preview", "确认导入": "Confirm import", "导入完成": "Import complete", "工作簿数据已导入": "Workbook data imported", "未保存": "Unsaved", "展开": "Expand", "关闭": "Close", "还原": "Restore", "隐藏": "Hide",
  },
  ru: {
    "主导航": "Основная навигация", "本地基础设施台账": "Локальный реестр инфраструктуры", "工作空间": "Рабочая область", "功能页面": "Разделы", "服务器": "Серверы", "应用": "Приложения", "AI 授权": "Авторизация AI", "备份/恢复": "Резервное копирование / восстановление", "本地工作空间": "Локальная рабочая область", "数据保存在此设备": "Данные хранятся на этом устройстве", "正在连接": "Подключение", "基础设施工作台": "Рабочая область инфраструктуры", "台账概况": "Обзор реестра", "服务器总数": "Всего серверов", "应用总数": "Всего приложений", "最近备份": "Последняя резервная копия", "台账与备份以明文保存。MCP 默认可读取非敏感信息，读取账号和密码需要临时授权。": "Реестр и резервные копии хранятся в открытом виде. MCP по умолчанию читает несекретные данные. Для учетных данных нужна временная авторизация.", "未保存内容": "Несохраненные изменения", "放弃未保存的更改？": "Отменить несохраненные изменения?", "已填写的内容将会丢失。你可以继续编辑，或确认放弃这些更改。": "Введенные изменения будут потеряны. Продолжить редактирование или отменить изменения?", "继续编辑": "Продолжить редактирование", "放弃更改": "Отменить изменения",
    "新增服务器": "Добавить сервер", "新增应用": "Добавить приложение", "生成授权码": "Создать код", "立即备份": "Создать резервную копию", "集中管理服务器、连接方式与部署信息。": "Управляйте серверами, способами доступа и сведениями о развертывании.", "关联基础设施，整理应用访问与部署信息。": "Связывайте приложения с инфраструктурой и храните сведения о доступе и развертывании.", "选择资源，为当前 Agent 开放短时凭据访问。": "Выберите ресурсы для временного доступа агента к учетным данным.", "保存台账快照，管理数据恢复与本地存储。": "Сохраняйте снимки реестра и управляйте восстановлением и локальным хранилищем.", "尚无备份": "Резервных копий пока нет", "本机服务已连接": "Локальная служба подключена", "连接失败": "Ошибка подключения", "读取失败": "Ошибка чтения", "搜索": "Поиск", "筛选": "Фильтр", "排序": "Сортировка", "全部": "Все", "状态": "Статус", "类型": "Тип", "服务商": "Поставщик", "地区 / 机房": "Регион / площадка", "机柜位置": "Позиция в стойке", "英文名称": "Название на английском", "中文名称": "Название на китайском", "操作系统": "Операционная система", "最近更新": "Последнее изменение", "用途": "Назначение", "序列号": "Серийный номер", "MAC 地址": "MAC-адрес", "采购与保修": "Покупка и гарантия", "公网 IPv4": "Публичный IPv4", "公网 IPv6": "Публичный IPv6", "内网 IP": "Внутренний IP", "系统": "Система", "系统版本": "Версия системы", "负责人": "Ответственный", "暂无服务器": "Нет серверов", "暂无应用": "Нет приложений", "所属服务器": "Сервер", "部署方式": "Способ развертывания", "应用名称": "Название приложения", "访问地址": "Адрес доступа", "端口": "Порт", "操作": "Действия", "首选连接": "Основное подключение", "IP 地址": "IP-адрес", "复制连接": "Копировать подключение", "详情 / 编辑": "Подробности / изменить", "删除": "Удалить", "基本信息": "Основная информация", "维护中": "На обслуживании", "已停用": "Отключен", "已销毁": "Удален", "未知": "Неизвестно", "在用": "Активен", "运行中": "Работает", "云服务器": "Облачный сервер", "物理服务器": "Физический сервер", "虚拟机": "Виртуальная машина", "网络设备": "Сетевое устройство", "个人电脑": "Персональный компьютер", "其他": "Другое", "主要 IP 类型": "Основной тип IP", "地址与位置": "Адрес и расположение", "宿主服务器": "Сервер-хост", "资产信息": "Сведения об активе", "采购与保修信息": "Покупка и гарантия", "系统与资源": "Система и ресурсы", "CPU 型号": "Модель CPU", "CPU 核心数": "Ядра CPU", "内存（MB）": "Память (МБ)", "磁盘（GB）": "Диск (ГБ)", "运维补充": "Дополнительные сведения", "备份位置": "Расположение резервных копий", "最后核验日期": "Дата проверки", "备注": "Примечания", "私密备注": "Приватные примечания", "无": "Нет", "请选择": "Выберите", "显示": "Показать", "隐藏": "Скрыть", "复制": "Копировать", "编辑服务器": "Изменить сервер", "新增访问方式": "Добавить способ доступа", "取消": "Отмена", "保存服务器": "Сохранить сервер", "保存中…": "Сохранение…", "服务器已保存": "Сервер сохранен", "导入": "Импорт", "导出": "Экспорт", "首选": "Основной", "公钥": "Открытый ключ", "私钥": "Закрытый ключ", "私有 · MCP 不可见": "Приватный · скрыт от MCP", "复制账号": "Копировать имя пользователя", "复制密码": "Копировать пароль", "协议": "Протокол", "SSH 认证方式": "Аутентификация SSH", "地址来源": "Источник адреса", "使用服务器主要 IP": "Использовать основной IP сервера", "自定义地址": "Пользовательский адрес", "用户名": "Имя пользователя", "密码": "Пароль", "域 / 工作组": "Домен / рабочая группа", "启用": "Включен", "首选方式": "Основной способ", "私有访问方式": "Приватный способ доступа", "私钥口令": "Пароль закрытого ключа", "应用清单": "Реестр приложений", "未关联": "Не связан", "域名 / 访问地址": "Домен / адрес доступа", "对外端口": "Внешний порт", "管理员凭据": "Учетные данные администратора", "应用管理员账号": "Имя администратора приложения", "应用管理员密码": "Пароль администратора приложения", "部署信息": "Сведения о развертывании", "数据目录": "Каталог данных", "配置目录": "Каталог конфигурации", "数据库 / 关键依赖": "База данных / зависимости", "备份方式": "Способ резервного копирования", "自动更新": "Автоматические обновления", "部署脚本 / 运行手册": "Скрипт развертывания / руководство", "编辑应用": "Изменить приложение", "保存应用": "Сохранить приложение", "应用已保存": "Приложение сохранено", "应用已删除，删除前备份已创建": "Приложение удалено. Резервная копия создана до удаления.", "SQLite 备份": "Резервные копии SQLite", "每日": "Ежедневная", "手动": "Вручную", "下载": "Скачать", "预览结果": "Предпросмотр", "名称": "Название", "来源 ID": "Исходный ID", "取消预览": "Отменить предпросмотр", "确认导入": "Подтвердить импорт", "导入完成": "Импорт завершен", "工作簿数据已导入": "Данные книги импортированы", "未保存": "Не сохранено", "展开": "Развернуть", "关闭": "Закрыть", "还原": "Восстановить",
  },
};

Object.assign(localeCatalog.en, {
  "界面语言": "Interface language",
  "跳到主内容": "Skip to main content",
  "WebView2 存储已占用 {0} MiB，超过 500 MiB，建议检查并按需清理。相同提醒至少间隔 30 天。": "WebView2 storage uses {0} MiB, exceeds 500 MiB, and should be reviewed and cleaned when needed. The same reminder appears at most every 30 days.",
  "查看存储与清理指引": "View storage and cleanup guidance",
  "暂时忽略": "Dismiss for now",
  "服务器资料格式无效": "Invalid server data",
  "访问方式资料格式无效": "Invalid access method data",
  "应用资料格式无效": "Invalid application data",
  "删除前备份失败，未删除服务器": "The pre-delete backup failed. The server was not deleted.",
  "删除前备份失败，未删除访问方式": "The pre-delete backup failed. The access method was not deleted.",
  "删除前备份失败，未删除应用": "The pre-delete backup failed. The application was not deleted.",
  "请至少选择一台服务器或一个应用": "Select at least one server or application.",
  "授权时长须为 10–720 的整数分钟": "Authorization duration must be an integer from 10 to 720 minutes.",
  "生成授权码失败": "Failed to generate authorization code",
  "读取备份清单失败": "Failed to read the backup list",
  "请将 <私钥路径> 替换为本机私钥文件的路径。": "Replace <private-key-path> with the path to your local private key file.",
  "一台服务器可以保存多个 SSH、RDP、VNC、WinRM 或 Web Console 连接。凭据会保存到本机 SQLite。": "A server can store multiple SSH, RDP, VNC, WinRM, or Web Console connections. Credentials are stored in local SQLite.",
  "服务器 ID 和关联记录 ID 由程序生成且不可修改。凭据保存在本机 SQLite 中，读取账号和密码需要桌面程序生成的临时授权码。": "Server and linked-record IDs are generated by the program and cannot be changed. Credentials are stored in local SQLite and require a temporary code generated by the desktop app.",
  "请填写与主要 IP 类型对应的有效地址，访问方式可自动使用此地址。": "Enter a valid address for the selected primary IP type. Access methods can use this address automatically.",
  "整条访问方式永不提供给 Agent，包括地址、账号、密码、密钥和备注。临时授权也不会放行。": "This access method is never provided to the agent, including its address, username, password, keys, and notes. Temporary authorization cannot expose it.",
  "仅在本地 GUI 保存和查看，永不通过 MCP 或 CLI 提供给 Agent。": "Saved and visible only in the local GUI. It is never provided to the agent through MCP or CLI.",
  "请在所选主要 IP 字段填写有效的单个 IP 地址。": "Enter one valid IP address in the selected primary IP field.",
  "请填写自定义地址。": "Enter a custom address.",
  "请先补全有效的连接地址": "Complete a valid connection address first",
  "当前没有可复制的内容": "There is nothing to copy",
  "所选文件没有可导入的内容": "The selected file has no importable content",
  "无法读取密钥文件": "Unable to read the key file",
  "密钥文件已导出": "Key file exported",
  "无法保存密钥文件": "Unable to save the key file",
  "已复制到剪贴板": "Copied to clipboard",
  "已复制。": "Copied.",
  "删除服务器前会自动创建备份。确认删除这台服务器吗？": "A backup is created before deletion. Delete this server?",
  "服务器已删除，删除前备份已创建": "Server deleted. A pre-delete backup was created.",
  "启动本机台账后会创建每日备份。": "A daily backup is created after the local inventory starts.",
  "备份包含台账中的密码，并以明文保存。请将下载的备份复制到另一块磁盘或受控存储位置。": "Backups contain inventory passwords and are stored as plain text. Copy downloaded backups to another disk or a controlled storage location.",
  "每次启动复用": "Reused on every launch",
  "没有匹配的资源，请尝试其他名称或 ID。": "No matching resources. Try another name or ID.",
  "勾选允许读取凭据的资源，再将生成的授权码提供给当前 Agent。": "Select resources whose credentials may be read, then provide the generated code to the current agent.",
  "普通列表和搜索默认可用，凭据按所选资源授权。": "Normal lists and search are available by default. Credentials are authorized per selected resource.",
  "Agent 可使用授权码读取所选资源的账号、密码及密钥等凭据。私有访问方式和私密备注始终不会提供给 Agent。": "The agent can use the code to read usernames, passwords, keys, and other credentials for selected resources. Private access methods and notes are never provided.",
  "尚未选择资源": "No resources selected",
  "随时可以撤销": "Can be revoked at any time",
  "授权有效期（从生成时开始）": "Authorization duration, starting when generated",
  "授权用途（选填）": "Authorization purpose (optional)",
  "例如，排查应用连接问题": "For example, troubleshoot an application connection",
  "生成后可在当前有效授权列表中查看和复制。授权码仅保存在本机程序内存中，直到到期或撤销。": "After generation, view and copy the code in the active authorization list. The code stays only in local program memory until expiry or revocation.",
  "当前有效授权": "Current active authorizations",
  "撤销后，Agent 将无法继续使用对应授权码读取凭据。": "After revocation, the agent cannot use that code to read credentials.",
  "授权已生成，可在 AI 授权的有效授权列表中查看和复制。": "Authorization generated. View and copy it in the active AI authorization list.",
  "授权码已生成": "Authorization code generated",
  "范围已删除": "Scope deleted",
  "未命名授权": "Unnamed authorization",
  "授权码已过期。可重新选择资源并生成授权。": "The authorization code expired. Select resources and generate a new authorization.",
  "此授权已撤销。可重新选择资源并生成授权。": "This authorization was revoked. Select resources and generate a new authorization.",
  "备份已创建并通过完整性检查": "Backup created and passed the integrity check",
  "下表显示工作簿中的来源 ID。确认导入后，新记录会由程序生成 ID，并自动重映射服务器层级和应用关联。": "The table shows source IDs from the workbook. After confirmation, the program generates IDs and remaps server hierarchy and application links.",
  "确认导入": "Confirm import",
  "新增": "Added",
});
Object.assign(localeCatalog.ru, {
  "界面语言": "Язык интерфейса",
  "跳到主内容": "Перейти к основному содержимому",
  "WebView2 存储已占用 {0} MiB，超过 500 MiB，建议检查并按需清理。相同提醒至少间隔 30 天。": "Хранилище WebView2 использует {0} МиБ и превышает 500 МиБ. Проверьте его и очистите при необходимости. Повторное напоминание появляется не чаще одного раза в 30 дней.",
  "查看存储与清理指引": "Открыть инструкции по хранилищу и очистке",
  "暂时忽略": "Скрыть на время",
  "服务器资料格式无效": "Недопустимые данные сервера",
  "访问方式资料格式无效": "Недопустимые данные способа доступа",
  "应用资料格式无效": "Недопустимые данные приложения",
  "删除前备份失败，未删除服务器": "Не удалось создать резервную копию. Сервер не удален.",
  "删除前备份失败，未删除访问方式": "Не удалось создать резервную копию. Способ доступа не удален.",
  "删除前备份失败，未删除应用": "Не удалось создать резервную копию. Приложение не удалено.",
  "请至少选择一台服务器或一个应用": "Выберите хотя бы один сервер или приложение.",
  "授权时长须为 10–720 的整数分钟": "Срок авторизации должен быть целым числом от 10 до 720 минут.",
  "生成授权码失败": "Не удалось создать код авторизации",
  "读取备份清单失败": "Не удалось прочитать список резервных копий",
  "请将 <私钥路径> 替换为本机私钥文件的路径。": "Замените <путь-к-закрытому-ключу> путем к локальному файлу закрытого ключа.",
  "一台服务器可以保存多个 SSH、RDP、VNC、WinRM 或 Web Console 连接。凭据会保存到本机 SQLite。": "Для сервера можно сохранить несколько подключений SSH, RDP, VNC, WinRM или Web Console. Учетные данные хранятся в локальной SQLite.",
  "服务器 ID 和关联记录 ID 由程序生成且不可修改。凭据保存在本机 SQLite 中，读取账号和密码需要桌面程序生成的临时授权码。": "Идентификаторы сервера и связанных записей создаются программой и не изменяются. Учетные данные хранятся в локальной SQLite и требуют временного кода из настольного приложения.",
  "请填写与主要 IP 类型对应的有效地址，访问方式可自动使用此地址。": "Введите действительный адрес выбранного основного типа IP. Способы доступа могут использовать этот адрес автоматически.",
  "整条访问方式永不提供给 Agent，包括地址、账号、密码、密钥和备注。临时授权也不会放行。": "Этот способ доступа никогда не передается агенту, включая адрес, имя, пароль, ключи и примечания. Временная авторизация его не открывает.",
  "仅在本地 GUI 保存和查看，永不通过 MCP 或 CLI 提供给 Agent。": "Сохраняется и отображается только в локальном GUI. Через MCP или CLI агент его не получает.",
  "请在所选主要 IP 字段填写有效的单个 IP 地址。": "Введите один действительный IP-адрес в выбранное поле основного IP.",
  "请填写自定义地址。": "Введите пользовательский адрес.",
  "请先补全有效的连接地址": "Сначала укажите действительный адрес подключения",
  "当前没有可复制的内容": "Нет данных для копирования",
  "所选文件没有可导入的内容": "В выбранном файле нет данных для импорта",
  "无法读取密钥文件": "Не удалось прочитать файл ключа",
  "密钥文件已导出": "Файл ключа экспортирован",
  "无法保存密钥文件": "Не удалось сохранить файл ключа",
  "已复制到剪贴板": "Скопировано в буфер обмена",
  "已复制。": "Скопировано.",
  "删除服务器前会自动创建备份。确认删除这台服务器吗？": "Перед удалением создается резервная копия. Удалить этот сервер?",
  "服务器已删除，删除前备份已创建": "Сервер удален. Резервная копия создана до удаления.",
  "启动本机台账后会创建每日备份。": "Ежедневная резервная копия создается после запуска локального реестра.",
  "备份包含台账中的密码，并以明文保存。请将下载的备份复制到另一块磁盘或受控存储位置。": "Резервные копии содержат пароли реестра и хранятся в открытом виде. Скопируйте скачанные файлы на другой диск или в контролируемое хранилище.",
  "没有匹配的资源，请尝试其他名称或 ID。": "Нет подходящих ресурсов. Попробуйте другое имя или ID.",
  "勾选允许读取凭据的资源，再将生成的授权码提供给当前 Agent。": "Выберите ресурсы, учетные данные которых можно читать, и передайте созданный код текущему агенту.",
  "普通列表和搜索默认可用，凭据按所选资源授权。": "Обычные списки и поиск доступны по умолчанию. Учетные данные разрешаются для выбранных ресурсов.",
  "Agent 可使用授权码读取所选资源的账号、密码及密钥等凭据。私有访问方式和私密备注始终不会提供给 Agent。": "Агент может использовать код для чтения имен, паролей, ключей и других учетных данных выбранных ресурсов. Приватные способы доступа и заметки никогда не передаются.",
  "尚未选择资源": "Ресурсы не выбраны",
  "随时可以撤销": "Можно отозвать в любое время",
  "授权有效期（从生成时开始）": "Срок авторизации с момента создания",
  "授权用途（选填）": "Назначение авторизации (необязательно)",
  "例如，排查应用连接问题": "Например, диагностика подключения приложения",
  "当前有效授权": "Текущие действующие авторизации",
  "撤销后，Agent 将无法继续使用对应授权码读取凭据。": "После отзыва агент не сможет использовать этот код для чтения учетных данных.",
  "授权已生成，可在 AI 授权的有效授权列表中查看和复制。": "Авторизация создана. Просмотрите и скопируйте ее в списке действующих авторизаций AI.",
  "授权码已生成": "Код авторизации создан",
  "范围已删除": "Область удалена",
  "未命名授权": "Авторизация без названия",
  "授权码已过期。可重新选择资源并生成授权。": "Срок действия кода истек. Выберите ресурсы и создайте новую авторизацию.",
  "此授权已撤销。可重新选择资源并生成授权。": "Эта авторизация отозвана. Выберите ресурсы и создайте новую авторизацию.",
  "备份已创建并通过完整性检查": "Резервная копия создана и прошла проверку целостности",
  "下表显示工作簿中的来源 ID。确认导入后，新记录会由程序生成 ID，并自动重映射服务器层级和应用关联。": "В таблице показаны исходные ID книги. После подтверждения программа создаст ID и сопоставит иерархию серверов и связи приложений.",
  "确认导入": "Подтвердить импорт",
  "新增": "Добавлено",
});

function readLocaleCookie() {
  const value = String(document.cookie || "").split(";").map((part) => part.trim()).find((part) => part.startsWith(`${localeCookieName}=`))?.slice(localeCookieName.length + 1);
  return localeOptions.some(([code]) => code === value) ? value : "zh-Hans";
}

function intlLocale() {
  return state.locale === "en" ? "en-US" : state.locale === "ru" ? "ru-RU" : "zh-CN";
}

function translateMessage(message) {
  const source = String(message ?? "");
  let canonical = source;
  if (!localeCatalog[state.locale]?.[canonical]) {
    for (const catalog of Object.values(localeCatalog)) {
      const entry = Object.entries(catalog).find(([, translated]) => translated === source);
      if (entry) {
        canonical = entry[0];
        break;
      }
    }
  }
  if (state.locale === "zh-Hans") return canonical;
  const direct = localeCatalog[state.locale][canonical];
  if (direct) return direct;
  let match = canonical.match(/^显示 (\d+) \/ (\d+) 条$/);
  if (match) return state.locale === "en" ? `Showing ${match[1]} / ${match[2]}` : `Показано ${match[1]} из ${match[2]}`;
  match = canonical.match(/^应用 \((\d+)\)$/);
  if (match) return state.locale === "en" ? `Applications (${match[1]})` : `Приложения (${match[1]})`;
  match = canonical.match(/^访问方式 (\d+) · (.*)$/);
  if (match) return state.locale === "en" ? `Access method ${match[1]} · ${translateMessage(match[2])}` : `Способ доступа ${match[1]} · ${translateMessage(match[2])}`;
  match = canonical.match(/^当前连接地址 (.*)$/);
  if (match) return state.locale === "en" ? `Current connection address ${match[1]}` : `Текущий адрес подключения ${match[1]}`;
  match = canonical.match(/^主要 IP (.*)$/);
  if (match) return state.locale === "en" ? `Primary IP ${match[1]}` : `Основной IP ${match[1]}`;
  match = canonical.match(/^请求失败（(\d+)）$/);
  if (match) return state.locale === "en" ? `Request failed (${match[1]})` : `Ошибка запроса (${match[1]})`;
  match = canonical.match(/^按(.+?)(排序)?(，当前(升序|降序))?$/);
  if (match) {
    const field = translateMessage(match[1]);
    const current = match[4] ? (state.locale === "en" ? `, current ${translateMessage(match[4]).toLowerCase()}` : `, сейчас ${translateMessage(match[4]).toLowerCase()}`) : "";
    return state.locale === "en" ? `Sort by ${field}${current}` : `Сортировка по полю ${field}${current}`;
  }
  match = canonical.match(/^切换为(.+)$/);
  if (match) return state.locale === "en" ? `Switch to ${translateMessage(match[1])}` : `Переключить на «${translateMessage(match[1])}»`;
  match = canonical.match(/^移除(.+?)筛选：(.+)$/);
  if (match) return state.locale === "en" ? `Remove ${translateMessage(match[1])} filter: ${translateMessage(match[2])}` : `Удалить фильтр ${translateMessage(match[1])}: ${translateMessage(match[2])}`;
  return canonical;
}

function translateDOM(root = document) {
  if (typeof document.createTreeWalker !== "function") return;
  const walker = document.createTreeWalker(root, globalThis.NodeFilter?.SHOW_TEXT || 4);
  const nodes = [];
  while (walker.nextNode()) nodes.push(walker.currentNode);
  for (const node of nodes) {
    const trimmed = node.nodeValue.trim();
    if (!trimmed) continue;
    const translated = translateMessage(trimmed);
    if (translated !== trimmed) node.nodeValue = node.nodeValue.replace(trimmed, translated);
  }
  root.querySelectorAll?.("[aria-label], [title], [placeholder], [data-label]").forEach((element) => {
    for (const attribute of ["aria-label", "title", "placeholder", "data-label"]) {
      if (element.hasAttribute(attribute)) element.setAttribute(attribute, translateMessage(element.getAttribute(attribute)));
    }
  });
}

function setupLocaleSelector() {
  const selector = document.querySelector("#language-selector");
  if (!selector || typeof document.createElement !== "function" || typeof selector.addEventListener !== "function") return;
  selector.replaceChildren(...localeOptions.map(([code, label]) => {
    const option = document.createElement("option");
    option.value = code;
    option.textContent = label;
    return option;
  }));
  selector.value = state.locale;
  selector.addEventListener("change", () => {
    const locale = localeOptions.some(([code]) => code === selector.value) ? selector.value : "zh-Hans";
    state.locale = locale;
    if ("cookie" in document) document.cookie = `${localeCookieName}=${locale}; Max-Age=31536000; Path=/; SameSite=Lax`;
    document.documentElement?.setAttribute("lang", locale);
    translateDOM();
    if (state.summary) refreshSummary();
    renderSection().then(() => translateDOM());
  });
  document.documentElement?.setAttribute("lang", state.locale);
}

const state = {
  section: "servers",
  locale: readLocaleCookie(),
  summary: null,
  pendingImportToken: "",
  authorizationPending: false,
  authorizationTimer: null,
  listOptions: {},
  inventoryRequest: 0,
};

const modalState = {
  form: null,
  initialSnapshot: "",
  isDirty: false,
  opener: null,
};

const view = document.querySelector("#view");
const modal = document.querySelector("#modal");
const modalContent = document.querySelector("#modal-content");
const discardDialog = document.querySelector("#discard-dialog");
const toast = document.querySelector("#toast");

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, (character) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  })[character]);
}

function formatDate(value) {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.valueOf()) ? value : date.toLocaleString(intlLocale(), { hour12: false });
}

function formatBytes(value) {
  if (value < 1024) return `${value} B`;
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`;
  return `${(value / (1024 * 1024)).toFixed(1)} MB`;
}

async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  if (options.body && !(options.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }
  const response = await fetch(path, { ...options, headers });
  if (response.status === 204) return null;
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(translateMessage(payload.error || `请求失败（${response.status}）`));
  return payload;
}

function notify(message, isError = false) {
  toast.textContent = translateMessage(message);
  toast.classList.toggle("is-error", isError);
  toast.classList.add("is-visible");
  window.clearTimeout(notify.timer);
  notify.timer = window.setTimeout(() => toast.classList.remove("is-visible"), 3600);
}

async function refreshSummary() {
  try {
    const summary = await request("/api/summary");
    state.summary = summary;
    document.querySelector("#app-version").textContent = summary.version || "";
    document.querySelector("#server-count").textContent = summary.servers;
    document.querySelector("#application-count").textContent = summary.applications;
    document.querySelector("#backup-summary").textContent = summary.latest_backup
      ? `${formatDate(summary.latest_backup.created_at)} · ${formatBytes(summary.latest_backup.size)}`
      : "尚无备份";
    document.querySelector("#connection-state").textContent = "本机服务已连接";
    document.querySelector("#connection-dot").classList.add("is-online");
  } catch (error) {
    document.querySelector("#connection-state").textContent = translateMessage("连接失败");
    document.querySelector("#connection-dot").classList.remove("is-online");
    notify(error.message, true);
  }
}

function setSection(section) {
  if (state.authorizationTimer) {
    window.clearTimeout(state.authorizationTimer);
    state.authorizationTimer = null;
  }
  state.section = section;
  view.innerHTML = "";
  document.querySelectorAll(".nav-item").forEach((button) => {
    button.classList.toggle("is-active", button.dataset.section === section);
    button.ariaCurrent = button.dataset.section === section ? "page" : "false";
  });
  const titles = {
    servers: ["服务器", "新增服务器"],
    applications: ["应用", "新增应用"],
    "ai-authorization": ["AI 授权", "生成授权码"],
    backups: ["备份/恢复", "立即备份"],
  };
  document.querySelector("#page-title").textContent = titles[section][0];
  const primaryAction = document.querySelector("#primary-action");
  primaryAction.textContent = titles[section][1];
  primaryAction.hidden = section === "ai-authorization";
  document.querySelector("#summary-strip").hidden = section === "ai-authorization";
  const descriptions = {
    servers: "集中管理服务器、连接方式与部署信息。",
    applications: "关联基础设施，整理应用访问与部署信息。",
    "ai-authorization": "选择资源，为当前 Agent 开放短时凭据访问。",
    backups: "保存台账快照，管理数据恢复与本地存储。",
  };
  document.querySelector("#page-description").textContent = descriptions[section];
  renderSection().then(() => translateDOM());
}

async function checkWebView2StorageReminder() {
  try {
    const storage = await request("/api/webview2/storage-reminder", { method: "POST" });
    if (!storage.reminder_due) return;
    const reminder = document.querySelector("#storage-reminder");
    reminder.innerHTML = `<p>${translateMessage("WebView2 存储已占用 {0} MiB，超过 500 MiB，建议检查并按需清理。相同提醒至少间隔 30 天。").replace("{0}", (storage.bytes / (1024 * 1024)).toFixed(1))}</p>
      <div class="storage-reminder-actions"><button class="button button-secondary" type="button" data-storage-details>${translateMessage("查看存储与清理指引")}</button><button class="text-button" type="button" data-dismiss-storage>${translateMessage("暂时忽略")}</button></div>`;
    reminder.hidden = false;
    reminder.querySelector("[data-storage-details]").addEventListener("click", () => {
      setSection("backups");
      reminder.hidden = true;
    });
    reminder.querySelector("[data-dismiss-storage]").addEventListener("click", () => { reminder.hidden = true; });
    translateDOM(reminder);
  } catch (error) {
    console.warn("WebView2 存储提醒检查失败", error.message);
  }
}

async function renderSection() {
  try {
    if (state.section === "servers") await renderServers();
    if (state.section === "applications") await renderApplications();
    if (state.section === "ai-authorization") await renderAIAuthorization();
    if (state.section === "backups") await renderBackups();
  } catch (error) {
    view.innerHTML = `<div class="empty-state"><strong>读取失败</strong><p>${escapeHTML(error.message)}</p></div>`;
  }
}

const inventoryListConfig = {
  servers: {
    filters: [["status", "状态"], ["type", "类型"], ["provider", "服务商"], ["region", "地区 / 机房"], ["rack_position", "机柜位置"]],
    sorts: [["name_en", "英文名称"], ["name_zh", "中文名称"], ["status", "状态"], ["type", "类型"], ["provider", "服务商"], ["region", "地区 / 机房"], ["rack_position", "机柜位置"], ["operating_system", "操作系统"], ["updated_at", "最近更新"]],
    searchFields: { name_en: "英文名称", name_zh: "中文名称", id: "ID", purpose: "用途", provider: "服务商", region: "地区 / 机房", rack_position: "机柜位置", serial_number: "序列号", mac_address: "MAC 地址", purchase_warranty_info: "采购与保修", public_ipv4: "公网 IPv4", public_ipv6: "公网 IPv6", private_ip: "内网 IP", status: "状态", type: "类型", operating_system: "系统", os_version: "系统版本", owner: "负责人" },
    placeholder: "名称、IP、序列号、MAC、位置或用途",
    emptyTitle: "暂无服务器",
    emptyHint: "导入现有 Excel 台账，或新增第一台服务器。",
  },
  applications: {
    filters: [["status", "状态"], ["server_id", "所属服务器"], ["deployment_mode", "部署方式"]],
    sorts: [["name", "应用名称"], ["status", "状态"], ["server_name_en", "服务器英文名"], ["server_name_zh", "服务器中文名"], ["deployment_mode", "部署方式"], ["updated_at", "最近更新"]],
    searchFields: { name: "应用名称", id: "ID", purpose: "用途", url: "访问地址", port: "端口", server_id: "所属服务器 ID", server_name_en: "服务器英文名", server_name_zh: "服务器中文名", status: "状态", deployment_mode: "部署方式", platform: "平台 / 镜像版本" },
    placeholder: "名称、用途、地址、端口或服务器",
    emptyTitle: "暂无应用",
    emptyHint: "可以新增应用并关联服务器。",
  },
};

const inventoryCollator = new Intl.Collator("zh-CN", { numeric: true, sensitivity: "base" });

function defaultInventoryOptions(section) {
  return {
    q: "",
    sort: inventoryListConfig[section].sorts[0][0],
    direction: "asc",
    ...Object.fromEntries(inventoryListConfig[section].filters.map(([field]) => [field, null])),
  };
}

function inventoryFilterChoices(records, field) {
  const choices = new Map();
  for (const record of records) {
    const value = String(record[field] ?? "");
    const label = field === "server_id"
      ? (value ? `${record.server_name_en} / ${record.server_name_zh} (${value})` : "未关联服务器")
      : (value || "未填写");
    choices.set(value, label);
  }
  return [...choices].sort(([left, leftLabel], [right, rightLabel]) => {
    if (!left || !right) return Boolean(right) - Boolean(left);
    return inventoryCollator.compare(leftLabel, rightLabel);
  });
}

function inventorySortHeader(section, field, label, sortLabel = label) {
  const options = state.listOptions[section] ||= defaultInventoryOptions(section);
  const active = options.sort === field;
  const directionLabel = options.direction === "desc" ? "降序" : "升序";
  const indicator = active ? (options.direction === "desc" ? "↓" : "↑") : "↕";
  return `<th aria-sort="${active ? (options.direction === "desc" ? "descending" : "ascending") : "none"}"><button class="inventory-sort-header" type="button" data-sort-field="${field}" data-sort-label="按${sortLabel}" aria-label="按${sortLabel}排序${active ? `，当前${directionLabel}` : ""}"><span>${label}</span><span class="sort-indicator" data-sort-indicator aria-hidden="true">${indicator}</span></button></th>`;
}

function renderInventoryControls(section, records) {
  const config = inventoryListConfig[section];
  const options = state.listOptions[section] ||= defaultInventoryOptions(section);
  const filters = config.filters.map(([field, label]) => {
    const choices = inventoryFilterChoices(records, field);
    // Retain an active filter after its last matching record is edited or deleted.
    if (options[field] !== null && !choices.some(([value]) => value === options[field])) {
      choices.push([options[field], options[field] || (field === "server_id" ? "未关联服务器" : "未填写")]);
    }
    return `<label class="filter-field"><span>${label}</span><select name="${field}">
      <option value="">全部</option>${choices.map(([value, text]) => `<option value="${escapeHTML(JSON.stringify(value))}"${options[field] === value ? " selected" : ""}>${escapeHTML(text)}</option>`).join("")}
    </select></label>`;
  }).join("");
  const activeFilterCount = config.filters.filter(([field]) => options[field] !== null).length;
  const hasActiveOptions = Boolean(options.q || activeFilterCount || options.sort !== config.sorts[0][0] || options.direction !== "asc");
  return `<form class="filter-bar inventory-controls" id="inventory-filter" aria-label="${section === "servers" ? "服务器" : "应用"}筛选与排序">
    <div class="inventory-toolbar">
      <label class="search-field"><span>搜索</span><input name="q" type="search" value="${escapeHTML(options.q)}" placeholder="${config.placeholder}" autocomplete="off"></label>
      <button class="button button-secondary inventory-filter-toggle" type="button" data-toggle-filters aria-expanded="false" aria-controls="inventory-filters"><span>筛选</span><span class="filter-count" data-inventory-filter-count${activeFilterCount ? "" : " hidden"}>${activeFilterCount || ""}</span></button>
      <label class="filter-field inventory-sort-field"><span>排序</span><select name="sort">${config.sorts.map(([field, label]) => `<option value="${field}"${options.sort === field ? " selected" : ""}>${label}</option>`).join("")}</select></label>
      <input type="hidden" name="direction" value="${options.direction}">
      <button class="button button-secondary inventory-sort-direction" type="button" data-toggle-direction aria-label="切换为${options.direction === "desc" ? "升序" : "降序"}" title="当前${options.direction === "desc" ? "降序" : "升序"}">${options.direction === "desc" ? "↓" : "↑"}</button>
      <output id="inventory-count" role="status" aria-live="polite" aria-atomic="true"></output>
    </div>
    <div class="inventory-filter-panel" id="inventory-filters" data-inventory-filter-panel hidden>
      <div class="inventory-filters">${filters}</div>
    </div>
    <div class="inventory-active-filters" data-inventory-chips${hasActiveOptions ? "" : " hidden"}></div>
  </form>`;
}

function inventoryHasActiveOptions(section, options) {
  const config = inventoryListConfig[section];
  return Boolean(options.q || config.filters.some(([field]) => options[field] !== null) || options.sort !== config.sorts[0][0] || options.direction !== "asc");
}

function renderInventoryActiveFilters(section, records, options) {
  const config = inventoryListConfig[section];
  const chips = config.filters.filter(([field]) => options[field] !== null).map(([field, label]) => {
    const choice = inventoryFilterChoices(records, field).find(([value]) => value === options[field]);
    const value = choice?.[1] || options[field];
    return `<button class="filter-chip" type="button" data-remove-filter="${field}" aria-label="移除${label}筛选：${escapeHTML(value)}"><span>${label}：${escapeHTML(value)}</span><span aria-hidden="true">×</span></button>`;
  });
  if (!inventoryHasActiveOptions(section, options)) return "";
  return `${chips.join("")}<button class="clear-inventory-filters" type="reset">清除全部</button>`;
}

function selectInventoryRecords(section, records, options) {
  const config = inventoryListConfig[section];
  const terms = searchTerms(options.q);
  const selected = records.filter((record) => {
    if (!config.filters.every(([field]) => options[field] === null || String(record[field] ?? "") === options[field])) return false;
    if (!terms.length) return true;
    const values = inventorySearchValues(section, record);
    return terms.every((term) => values.some(([, value]) => value.toLowerCase().includes(term)));
  });
  const direction = options.direction === "desc" ? -1 : 1;
  return selected.sort((left, right) => {
    const leftValue = String(left[options.sort] ?? "").trim();
    const rightValue = String(right[options.sort] ?? "").trim();
    // Missing values stay at the end in either direction.
    if (!leftValue || !rightValue) return Boolean(rightValue) - Boolean(leftValue) || inventoryCollator.compare(left.id, right.id);
    const comparison = options.sort === "updated_at"
      ? Date.parse(leftValue) - Date.parse(rightValue)
      : inventoryCollator.compare(leftValue, rightValue);
    return comparison * direction || inventoryCollator.compare(left.id, right.id);
  });
}

function searchTerms(query) {
  return [...new Set(query.trim().toLowerCase().split(/\s+/).filter(Boolean))];
}

function inventorySearchValues(section, record) {
  const values = Object.entries(inventoryListConfig[section].searchFields).map(([field, label]) => [label, String(record[field] ?? "")]);
  if (section === "servers") {
    for (const method of record.access_methods || []) {
      values.push(["访问方式", [method.protocol, method.auth_mode, method.host, method.port].join(" ")]);
    }
  }
  return values;
}

function inventoryHighlight(value, terms) {
  const text = String(value ?? "");
  if (!terms.length) return escapeHTML(text);
  const literalTerms = [...terms].sort((left, right) => right.length - left.length)
    .map((term) => term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  const matches = new RegExp(literalTerms.join("|"), "gi");
  let result = "";
  let offset = 0;
  for (const match of text.matchAll(matches)) {
    result += `${escapeHTML(text.slice(offset, match.index))}<mark>${escapeHTML(match[0])}</mark>`;
    offset = match.index + match[0].length;
  }
  return result + escapeHTML(text.slice(offset));
}

function inventoryMatchHint(section, record, terms, displayed) {
  const hiddenTerms = terms.filter((term) => !displayed.some((value) => String(value ?? "").toLowerCase().includes(term)));
  if (!hiddenTerms.length) return "";
  const labels = new Set(inventorySearchValues(section, record)
    .filter(([, value]) => hiddenTerms.some((term) => value.toLowerCase().includes(term))).map(([label]) => label));
  return labels.size ? `<small class="inventory-match">匹配字段：${escapeHTML([...labels].join("、"))}</small>` : "";
}

function bindInventoryControls(section, records, rowRenderer) {
  const form = view.querySelector("#inventory-filter");
  const table = view.querySelector(".table-frame");
  const options = state.listOptions[section];
  const config = inventoryListConfig[section];
  const update = () => {
    const values = new FormData(form);
    options.q = values.get("q");
    options.sort = values.get("sort");
    options.direction = values.get("direction");
    for (const [field] of config.filters) {
      options[field] = values.get(field) === "" ? null : JSON.parse(values.get(field));
    }
    const selected = selectInventoryRecords(section, records, options);
    const terms = searchTerms(options.q);
    view.querySelector("[data-inventory-rows]").innerHTML = selected.map((record) => rowRenderer(record, terms)).join("");
    const empty = view.querySelector("[data-inventory-empty]");
    empty.hidden = selected.length > 0;
    empty.innerHTML = records.length
      ? "<strong>没有匹配项</strong><p>请调整搜索词、筛选条件，或点击清除全部。</p>"
      : `<strong>${config.emptyTitle}</strong><p>${config.emptyHint}</p>`;
    view.querySelector("#inventory-count").textContent = `显示 ${selected.length} / ${records.length} 条`;
    const filterCount = config.filters.filter(([field]) => options[field] !== null).length;
    const filterCountElement = form.querySelector("[data-inventory-filter-count]");
    filterCountElement.textContent = filterCount || "";
    filterCountElement.hidden = filterCount === 0;
    const chips = form.querySelector("[data-inventory-chips]");
    chips.innerHTML = renderInventoryActiveFilters(section, records, options);
    chips.hidden = !chips.innerHTML;
    const directionButton = form.querySelector("[data-toggle-direction]");
    const directionLabel = options.direction === "desc" ? "降序" : "升序";
    directionButton.textContent = options.direction === "desc" ? "↓" : "↑";
    directionButton.setAttribute("aria-label", `切换为${options.direction === "desc" ? "升序" : "降序"}`);
    directionButton.title = `当前${directionLabel}`;
    table.querySelectorAll("[data-sort-field]").forEach((button) => {
      const active = button.dataset.sortField === options.sort;
      const header = button.closest("th");
      const indicator = button.querySelector("[data-sort-indicator]");
      header.setAttribute("aria-sort", active ? (options.direction === "desc" ? "descending" : "ascending") : "none");
      indicator.textContent = active ? (options.direction === "desc" ? "↓" : "↑") : "↕";
      button.setAttribute("aria-label", `${button.dataset.sortLabel}排序${active ? `，当前${directionLabel}` : ""}`);
    });
    if (section === "applications") bindApplicationActions();
  };
  form.addEventListener("input", (event) => {
    if (event.target.name === "q" && !event.isComposing) update();
  });
  form.addEventListener("compositionend", update);
  form.addEventListener("change", (event) => {
    if (event.target.name === "sort") {
      form.elements.namedItem("direction").value = form.elements.namedItem("sort").value === "updated_at" ? "desc" : "asc";
    }
    update();
  });
  form.addEventListener("submit", (event) => { event.preventDefault(); update(); });
  form.addEventListener("click", (event) => {
    const toggleFilters = event.target.closest("[data-toggle-filters]");
    if (toggleFilters) {
      const panel = form.querySelector("[data-inventory-filter-panel]");
      panel.hidden = !panel.hidden;
      toggleFilters.setAttribute("aria-expanded", String(!panel.hidden));
      return;
    }
    const removeFilter = event.target.closest("[data-remove-filter]");
    if (removeFilter) {
      const field = removeFilter.dataset.removeFilter;
      options[field] = null;
      form.elements.namedItem(field).value = "";
      update();
      return;
    }
    const toggleDirection = event.target.closest("[data-toggle-direction]");
    if (toggleDirection) {
      options.direction = options.direction === "desc" ? "asc" : "desc";
      form.elements.namedItem("direction").value = options.direction;
      update();
    }
  });
  table.addEventListener("click", (event) => {
    const sortButton = event.target.closest("[data-sort-field]");
    if (!sortButton) return;
    const field = sortButton.dataset.sortField;
    if (!config.sorts.some(([candidate]) => candidate === field)) return;
    options.direction = options.sort === field && options.direction === "asc" ? "desc" : "asc";
    options.sort = field;
    form.elements.namedItem("sort").value = field;
    form.elements.namedItem("direction").value = options.direction;
    update();
  });
  form.addEventListener("reset", (event) => {
    event.preventDefault();
    Object.assign(options, defaultInventoryOptions(section));
    for (const [name, value] of Object.entries(options)) {
      form.elements.namedItem(name).value = config.filters.some(([field]) => field === name)
        ? "" : value;
    }
    form.querySelector("[data-inventory-filter-panel]").hidden = true;
    form.querySelector("[data-toggle-filters]").setAttribute("aria-expanded", "false");
    update();
  });
  update();
}

async function renderServers() {
  const requestID = ++state.inventoryRequest;
  const [records, applications] = await Promise.all([request("/api/servers"), request("/api/applications")]);
  const applicationCounts = new Map();
  for (const application of applications) {
    if (application.server_id) applicationCounts.set(application.server_id, (applicationCounts.get(application.server_id) || 0) + 1);
  }
  for (const server of records) server.application_count = applicationCounts.get(server.id) || 0;
  if (state.section !== "servers" || requestID !== state.inventoryRequest) return;
  view.innerHTML = `
    <div class="view-heading">
      <div><h2>服务器清单</h2><p>输入即搜索，可组合筛选并调整排序。</p></div>
    </div>
    ${renderInventoryControls("servers", records)}
    <div class="table-frame">
      <table>
        <thead><tr>${inventorySortHeader("servers", "name_en", "服务器", "服务器英文名称")}${inventorySortHeader("servers", "status", "状态")}<th>首选连接</th><th>IP 地址</th><th>用途</th>${inventorySortHeader("servers", "type", "类型")}${inventorySortHeader("servers", "operating_system", "系统")}<th><span class="sr-only">操作</span></th></tr></thead>
        <tbody id="server-rows" data-inventory-rows></tbody>
      </table>
      <div class="empty-state" data-inventory-empty hidden></div>
    </div>`;
  bindInventoryControls("servers", records, serverRow);
  if (!view.dataset.serverActionsBound) {
    view.dataset.serverActionsBound = "true";
    view.addEventListener("click", (event) => {
      const editButton = event.target.closest("[data-edit-server]");
      if (editButton) editServer(editButton.dataset.editServer);
      const deleteButton = event.target.closest("[data-delete-server]");
      if (deleteButton) deleteServer(deleteButton.dataset.deleteServer);
      const copyButton = event.target.closest("[data-copy-text]");
      if (copyButton) copyText(copyButton.dataset.copyText);
      const applicationsButton = event.target.closest("[data-server-applications]");
      if (applicationsButton) {
        const options = state.listOptions.applications ||= defaultInventoryOptions("applications");
        options.server_id = applicationsButton.dataset.serverApplications;
        setSection("applications");
      }
    });
  }
}

function serverRow(server, terms = []) {
  const address = primaryServerAddress(server) || "—";
  const methods = (server.access_methods || []).filter((method) => method.enabled !== false).map((method) => `${method.protocol}${method.port ? `:${method.port}` : ""}`).join(" · ");
  const primary = (server.access_methods || []).find((method) => method.enabled !== false && method.primary);
  const primaryCommand = primary ? connectionCommand(primary, server) : "";
  const primaryAuthMode = primary?.protocol === "SSH" ? sshAuthModeLabels[primary.auth_mode] || "认证方式未指定" : "";
  return `<tr>
    <td data-label="服务器"><strong>${inventoryHighlight(server.name_en, terms)}</strong>${server.name_zh ? `<small>${inventoryHighlight(server.name_zh, terms)}</small>` : ""}<small class="mono">${inventoryHighlight(server.id, terms)}</small>${inventoryMatchHint("servers", server, terms, [server.name_en, server.name_zh, server.id])}</td>
    <td data-label="状态">${statusChip(server.status)}</td>
    <td data-label="首选连接" class="connection-cell"><span class="mono connection-summary">${inventoryHighlight(primaryCommand || "未设置首选连接", terms)}</span>${primary ? `<small>${escapeHTML(primary.protocol)}${primaryAuthMode ? ` · ${escapeHTML(primaryAuthMode)}` : ""}${methods ? ` · ${escapeHTML(methods)}` : ""}</small>` : ""}${primaryCommand && isSSHKeyOnly(primary) ? `<small>${escapeHTML(sshKeyPathHint)}</small>` : ""}</td>
    <td data-label="IP 地址" class="mono">${inventoryHighlight(address, terms)}</td>
    <td data-label="用途">${inventoryHighlight(server.purpose || "—", terms)}</td>
    <td data-label="类型">${inventoryHighlight(server.type || "未标记类型", terms)}</td>
    <td data-label="系统">${inventoryHighlight(server.operating_system || "—", terms)}<small>${inventoryHighlight(server.os_version || "", terms)}</small></td>
    <td data-label="操作" class="table-actions"><button class="text-button" type="button" data-server-applications="${escapeHTML(server.id)}">应用 (${server.application_count || 0})</button>${primaryCommand ? `<button class="text-button" type="button" data-copy-text="${escapeHTML(primaryCommand)}" aria-label="复制首选连接信息">复制连接</button>` : ""}<button class="text-button" type="button" data-edit-server="${escapeHTML(server.id)}">详情 / 编辑</button><button class="text-button text-danger" type="button" data-delete-server="${escapeHTML(server.id)}">删除</button></td>
  </tr>`;
}

const sshAuthModeLabels = {
  password: "仅密码",
  key: "仅密钥",
  password_and_key: "密码 + 密钥",
};

const sshKeyPathHint = "请将 <私钥路径> 替换为本机私钥文件的路径。";

function isSSHKeyOnly(method) {
  return method?.protocol === "SSH" && method.auth_mode === "key";
}

function statusChip(status) {
  const active = status === "在用" || status === "运行中";
  return `<span class="status-chip${active ? " status-active" : ""}">${escapeHTML(status || "未标记")}</span>`;
}

const serverFieldGroups = [
  { title: "基本信息", fields: [
    ["name_en", "服务器名称（英文）", "required"], ["name_zh", "服务器名称（中文）", "required"],
    ["status", "状态", "select", ["在用", "维护中", "已停用", "已销毁", "未知"]],
    ["type", "类型", "select", ["云服务器", "物理服务器", "虚拟机", "网络设备", "个人电脑", "其他"]],
    ["purpose", "用途", "wide"], ["primary_ip_type", "主要 IP 类型", "select", [["ipv4", "公网 IPv4"], ["ipv6", "公网 IPv6"], ["private", "内网 IP"]]],
  ] },
  { title: "地址与位置", fields: [
    ["public_ipv4", "公网 IPv4"], ["public_ipv6", "公网 IPv6"], ["private_ip", "内网 IP"],
    ["provider", "服务商"], ["region", "地区 / 机房"], ["rack_position", "机柜位置"],
    ["owner", "负责人"], ["host_server_id", "宿主服务器", "server-select"],
  ] },
  { title: "资产信息", fields: [
    ["serial_number", "序列号"], ["mac_address", "MAC 地址"],
    ["purchase_warranty_info", "采购与保修信息", "textarea"],
  ] },
  { title: "系统与资源", fields: [
    ["operating_system", "操作系统"], ["os_version", "系统版本"],
    ["cpu_model", "CPU 型号"], ["cpu", "CPU 核心数"],
    ["memory_mb", "内存（MB）"], ["disk_gb", "磁盘（GB）"],
  ] },
  { title: "运维补充", fields: [
    ["backup_location", "备份位置", "wide"], ["last_verified", "最后核验日期", "date"],
    ["notes", "备注", "textarea"],
    ["private_notes", "私密备注", "textarea"],
  ] },
];

function renderFieldGroup(title, fields) {
  return `<section class="form-section"><h3>${escapeHTML(title)}</h3><div class="form-grid">${fields}</div></section>`;
}

function fieldControl(field, record = {}, servers = []) {
  const [name, label, type = "text", choices = [], visibility = ""] = field;
  const value = normalizeFieldValue(name, record[name] || "");
  const required = type === "required" || name === "primary_ip_type" ? "required" : "";
  if (type === "server-select") {
    const options = [`<option value="">无</option>`, ...servers.filter((server) => server.id !== record.id).map((server) => {
      const displayName = [server.name_en, server.name_zh].filter(Boolean).join(" · ");
      return `<option value="${escapeHTML(server.id)}" ${server.id === value ? "selected" : ""}>${escapeHTML(displayName)} · ${escapeHTML(server.id)}</option>`;
    })].join("");
    return `<label class="form-field"><span>${escapeHTML(label)}</span><select name="${name}">${options}</select></label>`;
  }
  const inputType = type === "password" || type === "date" ? type : "text";
  const options = new Map(choices.map((option) => Array.isArray(option) ? option : [option, option]));
  if (value && !options.has(value)) options.set(value, value);
  const control = type === "select"
      ? `<select name="${name}" ${required}>${options.has("") ? "" : `<option value="" hidden ${value ? "" : "selected"}>请选择</option>`}${[...options].map(([option, label]) => `<option value="${escapeHTML(option)}" ${value === option ? "selected" : ""}>${escapeHTML(label)}</option>`).join("")}</select>`
    : type === "textarea"
    ? `<textarea name="${name}" rows="3">${escapeHTML(value)}</textarea>`
    : type === "password"
    ? `<div class="secret-control"><input name="${name}" type="password" value="${escapeHTML(value)}" ${required} autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="${name}">显示</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="${name}">复制</button></div>`
    : `<input name="${name}" type="${inputType}" value="${escapeHTML(type === "date" ? value.slice(0, 10) : value)}" ${required} autocomplete="off">`;
  const visibilityAttribute = visibility ? ` data-field-visibility="${visibility}"` : "";
  const privacyHint = name === "private_notes" ? '<small class="form-note">仅在本地 GUI 保存和查看，永不通过 MCP 或 CLI 提供给 Agent。</small>' : "";
  return `<label class="form-field ${type === "wide" || type === "textarea" ? "field-wide" : ""}"${visibilityAttribute}><span>${escapeHTML(label)}</span>${control}${privacyHint}</label>`;
}

function normalizeFieldValue(name, value) {
  if (value === "请选择") return "";
  return value;
}

async function editServer(id = "") {
  let record = {};
  const [savedRecord, servers] = await Promise.all([
    id ? request(`/api/servers/${encodeURIComponent(id)}`) : Promise.resolve(null),
    request("/api/servers"),
  ]);
  if (savedRecord) record = savedRecord;
  const [basicFields, networkFields, assetFields, systemFields, operationsFields] = serverFieldGroups.map((group) =>
    renderFieldGroup(group.title, group.fields.map((field) => fieldControl(field, record, servers)).join("")));
  openModal(id ? "编辑服务器" : "新增服务器", "server-form", `
    ${basicFields}${networkFields}<p class="form-note primary-address-preview" data-primary-address-preview></p>
    <section class="access-method-editor" aria-labelledby="access-method-heading">
      <div class="section-heading"><div><h3 id="access-method-heading">访问方式</h3><p>一台服务器可以保存多个 SSH、RDP、VNC、WinRM 或 Web Console 连接。凭据会保存到本机 SQLite。</p></div><button class="button button-secondary" id="add-access-method" type="button">新增访问方式</button></div>
      <div id="access-method-list">${(record.access_methods || []).map((method, index) => accessMethodCard(method, index)).join("")}</div>
    </section>
    ${systemFields}${assetFields}${operationsFields}
    <p class="form-note">服务器 ID 和关联记录 ID 由程序生成且不可修改。凭据保存在本机 SQLite 中，读取账号和密码需要桌面程序生成的临时授权码。</p>
    <p class="form-error" role="alert" hidden></p>
    <div class="modal-actions"><button class="button button-secondary" type="button" data-close>取消</button><button class="button button-primary" type="submit">保存服务器</button></div>`);
  const form = document.querySelector("#server-form");
  const updatePrimaryAddressPreview = () => {
    const address = primaryServerAddress(serverAddressFields(form));
    form.querySelector("[data-primary-address-preview]").textContent = address
      ? `主要连接地址：${address}` : "请填写与主要 IP 类型对应的有效地址，访问方式可自动使用此地址。";
  };
  form.addEventListener("input", updatePrimaryAddressPreview);
  form.addEventListener("change", updatePrimaryAddressPreview);
  updatePrimaryAddressPreview();
  bindAccessMethodEditor(form);
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const saveButton = form.querySelector('[type="submit"]');
    if (saveButton.disabled) return;
    const errorMessage = form.querySelector('[role="alert"]');
    errorMessage.hidden = true;
    saveButton.disabled = true;
    saveButton.textContent = "保存中…";
    try {
      const values = new FormData(form);
      const payload = Object.fromEntries(serverFieldGroups.flatMap((group) =>
        group.fields.map(([name]) => [name, values.get(name)])));
      payload.access_methods = collectAccessMethods(form);
      await request(id ? `/api/servers/${encodeURIComponent(id)}` : "/api/servers", {
        method: id ? "PUT" : "POST", body: JSON.stringify(payload),
      });
      closeModal();
      notify("服务器已保存");
      await refreshSummary();
      await renderSection();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.scrollIntoView({ block: "nearest" });
    } finally {
      saveButton.disabled = false;
      saveButton.textContent = "保存服务器";
    }
  });
}

const accessProtocols = ["SSH", "RDP", "VNC", "WinRM", "Web Console", "Other"];

function keyField(name, label, content = "", rows, filename) {
  return `<div class="form-field field-wide" data-key-field>
    <div class="key-field-header">
      <label for="${name}">${label}</label>
      <div class="key-field-actions">
        <button class="text-button" type="button" data-import-key aria-label="导入${label}">导入</button>
        <button class="text-button" type="button" data-export-key="${filename}" aria-label="导出${label}" ${content.trim() ? "" : "disabled"}>导出</button>
        <input type="file" hidden>
      </div>
    </div>
    <textarea id="${name}" name="${name}" rows="${rows}" spellcheck="false">\n${escapeHTML(content)}</textarea>
  </div>`;
}

function accessMethodCard(method = {}, index) {
  const value = (name) => escapeHTML(method[name] ?? "");
  const selectedProtocol = method.protocol || "SSH";
  const selectedAuthMode = method.auth_mode || "password";
  const selectedAddressMode = method.address_mode || (method.host ? "custom" : "primary");
  const summary = `${selectedProtocol}${selectedProtocol === "SSH" ? ` · ${sshAuthModeLabels[selectedAuthMode] || "认证方式未指定"}` : ""}${method.primary ? " · 首选" : ""}`;
  return `<article class="access-method-card" data-access-method data-id="${value("id")}">
    <div class="access-method-bar"><button class="access-method-summary" type="button" data-toggle-access aria-expanded="false">${escapeHTML(`访问方式 ${index + 1} · ${summary}`)}<span class="private-badge" data-private-badge ${method.is_private ? "" : "hidden"}>私有 · MCP 不可见</span></button>
      <div class="access-method-actions"><button class="text-button" type="button" data-copy-connection>复制连接</button><button class="text-button" type="button" data-copy-input="access_${index}_username">复制账号</button><button class="text-button" type="button" data-copy-input="access_${index}_password">复制密码</button><button class="text-button text-danger" type="button" data-remove-access>删除</button></div>
    </div>
    <div class="access-method-content" hidden>
    <div class="form-grid">
      <label class="form-field"><span>协议</span><select name="access_${index}_protocol">${accessProtocols.map((protocol) => `<option value="${escapeHTML(protocol)}" ${selectedProtocol === protocol ? "selected" : ""}>${escapeHTML(protocol)}</option>`).join("")}</select></label>
      <label class="form-field ${selectedProtocol === "SSH" ? "" : "is-hidden"}" data-ssh-auth-field><span>SSH 认证方式</span><select name="access_${index}_auth_mode"><option value="password" ${selectedAuthMode === "password" ? "selected" : ""}>仅密码</option><option value="key" ${selectedAuthMode === "key" ? "selected" : ""}>仅密钥</option><option value="password_and_key" ${selectedAuthMode === "password_and_key" ? "selected" : ""}>密码 + 密钥</option></select></label>
      <label class="form-field"><span>地址来源</span><select name="access_${index}_address_mode"><option value="primary" ${selectedAddressMode === "primary" ? "selected" : ""}>使用服务器主要 IP</option><option value="custom" ${selectedAddressMode === "custom" ? "selected" : ""}>自定义地址</option></select></label>
      <label class="form-field" data-custom-address><span>自定义地址</span><input name="access_${index}_host" value="${value("host")}" autocomplete="off"></label>
      <label class="form-field"><span>端口</span><input name="access_${index}_port" value="${value("port")}" autocomplete="off"></label>
      <label class="form-field"><span>用户名</span><input name="access_${index}_username" value="${value("username")}" autocomplete="off"></label>
      <label class="form-field"><span>密码</span><div class="secret-control"><input name="access_${index}_password" type="password" value="${value("password")}" autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="access_${index}_password">显示</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="access_${index}_password">复制</button></div></label>
      <label class="form-field"><span>域 / 工作组</span><input name="access_${index}_domain" value="${value("domain")}" autocomplete="off"></label>
      <label class="form-field"><span>启用</span><input name="access_${index}_enabled" type="checkbox" ${method.enabled !== false ? "checked" : ""}></label>
      <label class="form-field"><span>首选方式</span><input name="access_${index}_primary" type="checkbox" ${method.primary ? "checked" : ""}></label>
      <label class="form-field field-wide private-access-option"><span><input name="access_${index}_is_private" type="checkbox" ${method.is_private ? "checked" : ""}> 私有访问方式</span><small class="form-note">整条访问方式永不提供给 Agent，包括地址、账号、密码、密钥和备注。临时授权也不会放行。</small></label>
      ${keyField(`access_${index}_public_key`, "公钥", method.public_key ?? "", 2, "public_key.pub")}
      ${keyField(`access_${index}_private_key`, "私钥", method.private_key ?? "", 3, "private_key")}
      <label class="form-field"><span>私钥口令</span><div class="secret-control"><input name="access_${index}_key_passphrase" type="password" value="${value("key_passphrase")}" autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="access_${index}_key_passphrase">显示</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="access_${index}_key_passphrase">复制</button></div></label>
      <label class="form-field field-wide"><span>备注</span><textarea name="access_${index}_notes" rows="2">${value("notes")}</textarea></label>
      <p class="form-note field-wide" data-address-preview></p>
    </div>
    </div>
  </article>`;
}

function primaryServerAddress(server = {}) {
  for (const [type, field] of [["ipv4", "public_ipv4"], ["ipv6", "public_ipv6"], ["private", "private_ip"]]) {
    if (server.primary_ip_type !== type) continue;
    const address = String(server[field] || "").trim();
    const ipv4 = /^(\d{1,3}\.){3}\d{1,3}$/.test(address) && address.split(".").every((part) => Number(part) <= 255 && String(Number(part)) === part);
    const zoneIndex = address.indexOf("%");
    const ipv6Address = zoneIndex < 0 ? address : address.slice(0, zoneIndex);
    let ipv6 = false;
    if (/^[0-9a-f:.]+$/i.test(ipv6Address) && (zoneIndex < 0 || zoneIndex < address.length - 1)) {
      try { ipv6 = ipv6Address.includes(":") && new URL(`http://[${ipv6Address}]/`).hostname.startsWith("["); } catch {}
    }
    if ((type !== "ipv6" && ipv4) || (type !== "ipv4" && ipv6)) return address;
  }
  return "";
}

function connectionCommand(method = {}, server = {}) {
  const host = String(method.address_mode === "primary" ? primaryServerAddress(server) : method.host || "").trim();
  const port = String(method.port || "").trim();
  const username = String(method.username || "").trim();
  if (!host) return "";
  const bareHost = host.replace(/^\[(.*)\]$/, "$1");
  const endpointHost = bareHost.includes(":") ? `[${bareHost}]` : bareHost;
  switch (method.protocol) {
    case "SSH": return `ssh${isSSHKeyOnly(method) ? ' -i "<私钥路径>"' : ""}${port ? ` -p ${port}` : ""} ${username ? `${username}@` : ""}${bareHost}`;
    case "RDP": return `mstsc /v:${endpointHost}${port ? `:${port}` : ""}`;
    case "VNC": return `vnc://${endpointHost}${port ? `:${port}` : ""}`;
    case "WinRM": return `Enter-PSSession -ComputerName ${bareHost}${port ? ` -Port ${port}` : ""}`;
    case "Web Console": return /^https?:\/\//i.test(host) ? host : `https://${endpointHost}${port ? `:${port}` : ""}`;
    default: return `${endpointHost}${port ? `:${port}` : ""}`;
  }
}

function defaultAccessProtocol(operatingSystem = "") {
  return /windows/i.test(String(operatingSystem)) ? "RDP" : "SSH";
}

const accessDefaultPorts = { SSH: "22", RDP: "3389", VNC: "5900", WinRM: "5985", "Web Console": "443" };

function serverAddressFields(form) {
  return Object.fromEntries(["primary_ip_type", "public_ipv4", "public_ipv6", "private_ip", "operating_system"].map((name) => [name, form.querySelector(`[name="${name}"]`)?.value || ""]));
}

function bindAccessMethodEditor(form) {
  const list = form.querySelector("#access-method-list");
  let nextIndex = list.querySelectorAll("[data-access-method]").length;
  const add = () => {
    const index = nextIndex++;
    const protocol = defaultAccessProtocol(serverAddressFields(form).operating_system);
    list.insertAdjacentHTML("beforeend", accessMethodCard({ protocol, port: accessDefaultPorts[protocol], address_mode: "primary", enabled: true, primary: !list.children.length }, index));
    const card = list.lastElementChild;
    card.querySelector("[data-remove-access]").addEventListener("click", () => {
      card.remove();
      updateModalDirtyState();
    });
    bindSecretControls(card);
    bindAccessMethodActions(card);
    bindSSHAuthVisibility(card);
    updateModalDirtyState();
  };
  form.querySelector("#add-access-method").addEventListener("click", add);
  list.querySelectorAll("[data-remove-access]").forEach((button) => button.addEventListener("click", () => {
    button.closest("[data-access-method]").remove();
    updateModalDirtyState();
  }));
  list.querySelectorAll("[data-access-method]").forEach((card) => {
    bindAccessMethodActions(card);
    bindSSHAuthVisibility(card);
  });
  form.addEventListener("input", () => list.querySelectorAll("[data-access-method]").forEach(updateAccessAddressPreview));
  form.addEventListener("change", () => list.querySelectorAll("[data-access-method]").forEach(updateAccessAddressPreview));
}

function updateAccessAddressPreview(card) {
  const primary = card.querySelector('[name$="_address_mode"]').value === "primary";
  card.querySelector("[data-custom-address]").classList.toggle("is-hidden", primary);
  const host = primary ? primaryServerAddress(serverAddressFields(card.closest("form"))) : card.querySelector('[name$="_host"]').value.trim();
  card.querySelector("[data-address-preview]").textContent = host ? `当前连接地址 ${host}` : primary ? "请在所选主要 IP 字段填写有效的单个 IP 地址。" : "请填写自定义地址。";
}

function collectAccessMethods(form) {
  return [...form.querySelectorAll("[data-access-method]")].map((card) => {
    const value = (suffix) => card.querySelector(`[name$="_${suffix}"]`)?.value || "";
    return {
      id: card.dataset.id || "",
      protocol: value("protocol"), address_mode: value("address_mode"), host: value("host"), port: value("port"), username: value("username"),
      auth_mode: value("auth_mode"),
      password: value("password"), domain: value("domain"), public_key: value("public_key"),
      private_key: value("private_key"), key_passphrase: value("key_passphrase"), notes: value("notes"),
      enabled: Boolean(card.querySelector('[name$="_enabled"]')?.checked),
      primary: Boolean(card.querySelector('[name$="_primary"]')?.checked),
      is_private: Boolean(card.querySelector('[name$="_is_private"]')?.checked),
    };
  });
}

function bindAccessMethodActions(card) {
  updateAccessAddressPreview(card);
  card.querySelectorAll("[data-key-field]").forEach(bindKeyField);
  const privacy = card.querySelector('[name$="_is_private"]');
  privacy?.addEventListener?.("change", () => {
    card.querySelector("[data-private-badge]").hidden = !privacy.checked;
  });
  card.querySelector("[data-toggle-access]")?.addEventListener("click", () => {
    const content = card.querySelector(".access-method-content");
    if (content) {
      content.hidden = !content.hidden;
      card.querySelector("[data-toggle-access]")?.setAttribute("aria-expanded", String(!content.hidden));
    }
  });
  card.querySelector("[data-copy-connection]")?.addEventListener("click", () => {
    const value = (suffix) => card.querySelector(`[name$="_${suffix}"]`)?.value || "";
    const server = serverAddressFields(card.closest("form"));
    const method = Object.fromEntries(["protocol", "auth_mode", "address_mode", "host", "port", "username"].map((field) => [field, value(field)]));
    const command = connectionCommand(method, server);
    if (command) copyText(command, isSSHKeyOnly(method) ? `已复制。${sshKeyPathHint}` : undefined);
    else notify("请先补全有效的连接地址", true);
  });
  card.querySelectorAll("[data-copy-input]").forEach((button) => button.addEventListener("click", () => {
    const input = card.querySelector(`[name="${CSS.escape(button.dataset.copyInput)}"]`);
    if (input?.value) copyText(input.value);
    else notify("当前没有可复制的内容", true);
  }));
}

function bindKeyField(field) {
  const key = field.querySelector("textarea");
  const fileInput = field.querySelector('input[type="file"]');
  const importButton = field.querySelector("[data-import-key]");
  const exportButton = field.querySelector("[data-export-key]");
  key.addEventListener("input", () => { exportButton.disabled = !key.value.trim(); });
  importButton.addEventListener("click", () => fileInput.click());
  fileInput.addEventListener("change", async () => {
    const file = fileInput.files[0];
    fileInput.value = "";
    if (!file) return;
    const previousValue = key.value;
    importButton.disabled = true;
    try {
      const content = await file.text();
      if (!content.trim()) {
        notify("所选文件没有可导入的内容", true);
        return;
      }
      if (!field.isConnected || !modal.open || key.value !== previousValue) return;
      key.value = content;
      key.dispatchEvent(new Event("input", { bubbles: true }));
    } catch {
      notify("无法读取密钥文件", true);
    } finally {
      importButton.disabled = false;
    }
  });
  exportButton.addEventListener("click", () => exportKey(key.value, exportButton.dataset.exportKey));
}

async function exportKey(content, filename) {
  if (!content.trim()) return;
  try {
    if (typeof window.showSaveFilePicker === "function") {
      const file = await window.showSaveFilePicker({ suggestedName: filename });
      const writer = await file.createWritable();
      await writer.write(content);
      await writer.close();
      notify("密钥文件已导出");
      return;
    }
    const url = URL.createObjectURL(new Blob([content], { type: "application/octet-stream" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch (error) {
    if (error.name !== "AbortError") notify("无法保存密钥文件", true);
  }
}

function bindSSHAuthVisibility(card) {
  const protocol = card.querySelector('[name$="_protocol"]');
  const authField = card.querySelector("[data-ssh-auth-field]");
  let previousProtocol = protocol?.value;
  protocol?.addEventListener("change", () => {
    authField?.classList.toggle("is-hidden", protocol.value !== "SSH");
    const port = card.querySelector('[name$="_port"]');
    if (!port.value || port.value === accessDefaultPorts[previousProtocol]) port.value = accessDefaultPorts[protocol.value] || "";
    previousProtocol = protocol.value;
  });
}

async function copyText(value, successMessage = "已复制到剪贴板") {
  if (!value) {
    notify("当前没有可复制的内容", true);
    return;
  }
  try {
    await navigator.clipboard.writeText(value);
    notify(successMessage);
  } catch {
    notify("复制失败，请检查桌面应用的剪贴板权限", true);
  }
}

async function deleteServer(id) {
  if (!window.confirm("删除服务器前会自动创建备份。确认删除这台服务器吗？")) return;
  await request(`/api/servers/${encodeURIComponent(id)}`, { method: "DELETE" });
  notify("服务器已删除，删除前备份已创建");
  await refreshSummary();
  await renderSection();
}

async function renderApplications() {
  const requestID = ++state.inventoryRequest;
  const applications = await request("/api/applications");
  if (state.section !== "applications" || requestID !== state.inventoryRequest) return;
  view.innerHTML = `
    <div class="view-heading"><div><h2>应用清单</h2><p>输入即搜索，可按状态、所属服务器和部署方式组合筛选。</p></div></div>
    ${renderInventoryControls("applications", applications)}
    <div class="table-frame">
      <table><thead><tr>${inventorySortHeader("applications", "name", "应用")}${inventorySortHeader("applications", "status", "状态")}<th>访问地址</th>${inventorySortHeader("applications", "server_name_en", "所属服务器", "服务器英文名称")}<th>用途</th>${inventorySortHeader("applications", "deployment_mode", "部署方式")}<th><span class="sr-only">操作</span></th></tr></thead>
      <tbody id="application-rows" data-inventory-rows></tbody></table>
      <div class="empty-state" data-inventory-empty hidden></div>
    </div>`;
  bindInventoryControls("applications", applications, applicationRow);
}

function applicationRow(application, terms = []) {
  return `<tr>
    <td data-label="应用"><strong>${inventoryHighlight(application.name, terms)}</strong><small class="mono">${inventoryHighlight(application.id, terms)}</small>${inventoryMatchHint("applications", application, terms, [application.name, application.id])}</td>
    <td data-label="状态">${statusChip(application.status)}</td>
    <td data-label="访问地址" class="mono">${inventoryHighlight(application.url || application.port || "—", terms)}</td>
    <td data-label="所属服务器">${application.server_id ? `<button class="text-button row-link" type="button" data-open-server="${escapeHTML(application.server_id)}"><strong>${inventoryHighlight(application.server_name_en, terms)}</strong>${application.server_name_zh ? `<small>${inventoryHighlight(application.server_name_zh, terms)}</small>` : ""}</button>` : "未关联"}</td>
    <td data-label="用途">${inventoryHighlight(application.purpose || "—", terms)}</td>
    <td data-label="部署方式">${inventoryHighlight(application.deployment_mode || "—", terms)}</td>
    <td data-label="操作" class="table-actions"><button class="text-button" type="button" data-edit-application="${escapeHTML(application.id)}">详情 / 编辑</button><button class="text-button text-danger" type="button" data-delete-application="${escapeHTML(application.id)}">删除</button></td>
  </tr>`;
}

function bindApplicationActions() {
  view.querySelectorAll("[data-edit-application]").forEach((button) => button.addEventListener("click", () => editApplication(button.dataset.editApplication)));
  view.querySelectorAll("[data-delete-application]").forEach((button) => button.addEventListener("click", () => deleteApplication(button.dataset.deleteApplication)));
  view.querySelectorAll("[data-open-server]").forEach((button) => button.addEventListener("click", () => editServer(button.dataset.openServer)));
}

const applicationFieldGroups = [
  { title: "基本信息", fields: [
    ["name", "应用名称", "required"], ["status", "状态"], ["server_id", "所属服务器", "server-select"], ["url", "域名 / 访问地址"], ["port", "对外端口"], ["purpose", "用途", "wide"],
  ] },
  { title: "管理员凭据", fields: [
    ["admin_username", "应用管理员账号"], ["admin_secret", "应用管理员密码", "password"],
  ] },
  { title: "部署信息", fields: [
    ["deployment_mode", "部署方式"], ["platform", "平台 / 镜像版本"], ["data_directory", "数据目录"],
    ["config_directory", "配置目录"], ["dependencies", "数据库 / 关键依赖", "wide"],
  ] },
  { title: "运维补充", fields: [
    ["backup_method", "备份方式"], ["auto_update", "自动更新"], ["runbook", "部署脚本 / 运行手册", "wide"],
    ["last_verified", "最后核验日期", "date"], ["notes", "备注", "textarea"],
    ["private_notes", "私密备注", "textarea"],
  ] },
];

async function applicationFieldControl(field, record, servers) {
  const [name, label, type = "text"] = field;
  if (type === "server-select") {
    const options = [`<option value="">未关联</option>`, ...servers.map((server) => {
      const displayName = [server.name_en, server.name_zh].filter(Boolean).join(" · ");
      const address = primaryServerAddress(server);
      return `<option value="${escapeHTML(server.id)}" ${server.id === record.server_id ? "selected" : ""}>${escapeHTML(displayName)}${address ? ` · ${escapeHTML(address)}` : ""} · ${escapeHTML(server.id)}</option>`;
    })].join("");
    return `<label class="form-field"><span>${escapeHTML(label)}</span><select name="server_id">${options}</select></label>`;
  }
  return fieldControl(field, record);
}

async function editApplication(id = "") {
  const [record, servers] = await Promise.all([
    id ? request(`/api/applications/${encodeURIComponent(id)}`) : Promise.resolve({}),
    request("/api/servers"),
  ]);
  const controls = await Promise.all(applicationFieldGroups.map(async (group) => {
    const fields = await Promise.all(group.fields.map((field) => applicationFieldControl(field, record, servers)));
    return renderFieldGroup(group.title, fields.join(""));
  }));
  openModal(id ? "编辑应用" : "新增应用", "application-form", `
    ${controls.join("")}
    <p class="form-note">应用账号信息会保存在本机 SQLite 中。MCP 的普通搜索只返回应用元数据，读取账号和密码需要桌面程序生成的临时授权码。</p>
    <p class="form-error" role="alert" tabindex="-1" hidden></p>
    <div class="modal-actions"><button class="button button-secondary" type="button" data-close>取消</button><button class="button button-primary" type="submit">保存应用</button></div>`);
  const form = document.querySelector("#application-form");
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const saveButton = form.querySelector('[type="submit"]');
    if (saveButton.disabled) return;
    const errorMessage = form.querySelector('[role="alert"]');
    errorMessage.hidden = true;
    saveButton.disabled = true;
    saveButton.textContent = "保存中…";
    try {
      const payload = Object.fromEntries(new FormData(form));
      await request(id ? `/api/applications/${encodeURIComponent(id)}` : "/api/applications", {
        method: id ? "PUT" : "POST", body: JSON.stringify(payload),
      });
      closeModal();
      notify("应用已保存");
      await refreshSummary();
      await renderSection();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.focus();
    } finally {
      saveButton.disabled = false;
      saveButton.textContent = "保存应用";
    }
  });
}

async function deleteApplication(id) {
  if (!window.confirm("删除应用记录吗？删除前会自动创建备份。")) return;
  await request(`/api/applications/${encodeURIComponent(id)}`, { method: "DELETE" });
  notify("应用已删除，删除前备份已创建");
  await refreshSummary();
  await renderSection();
}

async function renderBackups() {
  const backups = await request("/api/backups");
  if (state.section !== "backups") return;
  view.innerHTML = `
    <div class="view-heading"><div><h2>SQLite 备份</h2><p>每日保留最近 14 份；删除记录前会另建手动备份。</p></div></div>
    <div class="table-frame"><table><thead><tr><th>文件</th><th>类型</th><th>创建时间</th><th>大小</th><th><span class="sr-only">操作</span></th></tr></thead>
      <tbody>${backups.map(backupRow).join("")}</tbody></table>
      ${backups.length ? "" : "<div class=\"empty-state\"><strong>暂无备份</strong><p>启动本机台账后会创建每日备份。</p></div>"}
    </div>
    <div class="recovery-note"><h3>恢复说明</h3><p>备份包含台账中的密码，并以明文保存。请将下载的备份复制到另一块磁盘或受控存储位置。</p><p>恢复时先关闭台账程序，再运行项目 README 中的 <code>-restore</code> 命令。恢复前会校验数据库，当前文件会保留为 <code>.pre-restore</code>。</p></div>
    <div class="recovery-note"><h3>WebView2 存储</h3><div id="webview2-storage"><p>正在统计占用…</p></div></div>`;
  const storagePanel = document.querySelector("#webview2-storage");
  try {
    const storage = await request("/api/webview2/storage");
    storagePanel.innerHTML = `<p>当前占用 ${(storage.bytes / (1024 * 1024)).toFixed(1)} MiB，包含固定用户数据目录和历史遗留目录。</p>
      <p class="mono">${escapeHTML(storage.directory)}</p>
      <p>每次启动复用 <code>profile/</code>。总占用超过 500 MiB 时提示，提醒至少间隔 30 天。</p>
      <p>清理前请关闭所有使用此数据目录的桌面窗口，等待相关 WebView2 进程退出。可先将历史的“进程 ID-随机数”子目录移至受控备份位置，再重新打开程序验证。</p>
      <p>重建 <code>profile/</code> 会重置浏览器缓存、配置和本地存储。操作范围应限定为上方 WebView2 目录。</p>`;
  } catch (error) {
    storagePanel.innerHTML = `<p class="form-error">${escapeHTML(error.message)}</p>`;
  }
}

async function renderAIAuthorization() {
  const [servers, applications, authorizations] = await Promise.all([
    request("/api/servers?q=&status="),
    request("/api/applications?q=&server_id="),
    request("/api/mcp/authorizations"),
  ]);
  if (state.section !== "ai-authorization") return;
  view.innerHTML = `
    <div class="view-heading"><div><h2>MCP 凭据临时授权</h2><p>勾选允许读取凭据的资源，再将生成的授权码提供给当前 Agent。</p></div></div>
    <form id="mcp-authorization-form" class="authorization-form">
      <div class="authorization-layout">
        <section class="authorization-picker" aria-labelledby="scope-title">
          <div class="panel-heading"><div><h3 id="scope-title">选择授权资源</h3><p>普通列表和搜索默认可用，凭据按所选资源授权。</p></div><span class="selection-count" id="authorization-selection-count" role="status">已选 0 项</span></div>
          <label class="authorization-search"><span>查找资源</span><input type="search" id="authorization-search" placeholder="搜索资源名称或 ID" autocomplete="off"></label>
          <fieldset><legend>服务器 <span>${servers.length} 台</span><span class="authorization-selection-actions"><button class="text-button" type="button" data-select-servers="all">全选</button><button class="text-button" type="button" data-select-servers="invert">反选</button></span></legend><div class="authorization-options">${servers.length ? servers.map((server) => authorizationOption(server, "server_ids")).join("") : '<p class="scope-empty">暂无服务器，可在服务器页面新增。</p>'}</div></fieldset>
          <fieldset><legend>应用 <span>${applications.length} 个</span></legend><div class="authorization-options">${applications.length ? applications.map((application) => authorizationOption(application, "application_ids")).join("") : '<p class="scope-empty">暂无应用，可在应用页面新增。</p>'}</div></fieldset>
          <p class="authorization-no-match" id="authorization-no-match" hidden>没有匹配的资源，请尝试其他名称或 ID。</p>
        </section>
        <section class="authorization-review" aria-labelledby="authorization-review-title">
          <span class="review-icon" aria-hidden="true"><svg class="icon"><use href="#icon-key"/></svg></span>
          <h3 id="authorization-review-title">生成临时授权</h3>
          <p>Agent 可使用授权码读取所选资源的账号、密码及密钥等凭据。私有访问方式和私密备注始终不会提供给 Agent。</p>
          <dl class="authorization-facts"><dt>已选范围</dt><dd id="authorization-scope-summary">尚未选择资源</dd><dt>访问控制</dt><dd>随时可以撤销</dd></dl>
          <label class="form-field"><span>授权有效期（从生成时开始）</span><select name="duration" id="authorization-duration"><option value="15" selected>15 分钟</option><option value="60">1 小时</option><option value="360">6 小时</option><option value="720">12 小时</option><option value="custom">自定义分钟</option></select></label>
          <label class="form-field" id="authorization-custom-duration" hidden><span>自定义分钟（10–720 的整数）</span><input type="number" name="duration_minutes" min="10" max="720" step="1" value="15" disabled></label>
          <label class="form-field"><span>授权用途（选填）</span><input name="label" placeholder="例如，排查应用连接问题" maxlength="80" autocomplete="off"></label>
          <p id="mcp-authorization-error" class="form-error" role="alert" tabindex="-1" hidden></p>
          <button class="button button-primary" id="generate-authorization" type="submit" ${state.authorizationPending ? "disabled" : ""}>${state.authorizationPending ? "正在生成…" : "生成授权码"}</button>
          <div id="mcp-authorization-result" class="authorization-result" role="status"><p>生成后可在当前有效授权列表中查看和复制。授权码仅保存在本机程序内存中，直到到期或撤销。</p></div>
        </section>
      </div>
    </form>
    <section class="authorization-history" aria-labelledby="authorization-history-title"><div class="panel-heading"><div><h3 id="authorization-history-title">当前有效授权</h3><p>撤销后，Agent 将无法继续使用对应授权码读取凭据。</p></div></div><div id="mcp-authorization-list">${authorizations.length ? authorizations.map(authorizationRow).join("") : '<p class="scope-empty">暂无有效授权。生成后可在这里查看范围与到期时间。</p>'}</div></section>`;
  const form = document.querySelector("#mcp-authorization-form");
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    createMCPAuthorization();
  });
  form.addEventListener("change", updateAuthorizationSelection);
  document.querySelector("#authorization-duration").addEventListener("change", (event) => {
    const custom = event.target.value === "custom";
    const field = document.querySelector("#authorization-custom-duration");
    const input = field.querySelector("input");
    field.hidden = !custom;
    input.disabled = !custom;
    input.required = custom;
    if (custom) input.focus();
  });
  document.querySelector("#authorization-search").addEventListener("input", filterAuthorizationOptions);
  document.querySelectorAll("[data-select-servers]").forEach((button) => button.addEventListener("click", () => {
    document.querySelectorAll('.authorization-option input[name="server_ids"]').forEach((checkbox) => {
      checkbox.checked = button.dataset.selectServers === "all" || !checkbox.checked;
    });
    updateAuthorizationSelection();
  }));
  document.querySelector("#mcp-authorization-list").addEventListener("click", (event) => {
    const button = event.target.closest("[data-revoke-authorization]");
    const confirm = event.target.closest("[data-confirm-revoke]");
    const cancel = event.target.closest("[data-cancel-revoke]");
    const copy = event.target.closest("[data-copy-authorization]");
    if (copy) copyText(copy.dataset.copyAuthorization);
    if (button) {
      button.hidden = true;
      const actions = button.nextElementSibling;
      actions.hidden = false;
      actions.querySelector("[data-cancel-revoke]").focus();
    }
    if (cancel) {
      const actions = cancel.parentElement;
      actions.hidden = true;
      actions.previousElementSibling.hidden = false;
      actions.previousElementSibling.focus();
    }
    if (confirm) revokeMCPAuthorization(confirm);
  });
  scheduleAuthorizationExpiry(authorizations);
}

function authorizationOption(resource, name) {
  const displayName = [resource.name_en, resource.name_zh].filter(Boolean).join(" · ");
  const address = name === "server_ids" ? primaryServerAddress(resource) : "";
  return `<label class="authorization-option"><input type="checkbox" name="${name}" value="${escapeHTML(resource.id)}"><span><strong>${escapeHTML(displayName)}</strong>${address ? `<small>主要 IP ${escapeHTML(address)}</small>` : ""}<small class="mono">ID ${escapeHTML(resource.id)}</small></span></label>`;
}

function updateAuthorizationSelection() {
  const form = document.querySelector("#mcp-authorization-form");
  const servers = form.querySelectorAll('[name="server_ids"]:checked').length;
  const applications = form.querySelectorAll('[name="application_ids"]:checked').length;
  document.querySelector("#authorization-selection-count").textContent = `已选 ${servers + applications} 项`;
  document.querySelector("#authorization-scope-summary").textContent = servers + applications ? `${servers} 台服务器 · ${applications} 个应用` : "尚未选择资源";
  document.querySelector("#mcp-authorization-error").hidden = true;
}

function filterAuthorizationOptions(event) {
  const query = event.target.value.trim().toLocaleLowerCase();
  let matches = 0;
  document.querySelectorAll(".authorization-option").forEach((option) => {
    option.hidden = !option.textContent.toLocaleLowerCase().includes(query);
    if (!option.hidden) matches += 1;
  });
  document.querySelector("#authorization-no-match").hidden = !query || matches > 0;
}

async function createMCPAuthorization() {
  const form = document.querySelector("#mcp-authorization-form");
  if (!form || state.authorizationPending) return;
  const formData = new FormData(form);
  const serverIDs = formData.getAll("server_ids");
  const applicationIDs = formData.getAll("application_ids");
  const errorMessage = document.querySelector("#mcp-authorization-error");
  const duration = formData.get("duration");
  const durationMinutes = Number(duration === "custom" ? formData.get("duration_minutes") : duration);
  if (!Number.isInteger(durationMinutes) || durationMinutes < 10 || durationMinutes > 720) {
    errorMessage.textContent = "授权时长须为 10–720 的整数分钟";
    errorMessage.hidden = false;
    errorMessage.focus();
    return;
  }
  if (!serverIDs.length && !applicationIDs.length) {
    errorMessage.textContent = "请至少选择一台服务器或一个应用";
    errorMessage.hidden = false;
    errorMessage.focus();
    return;
  }
  errorMessage.hidden = true;
  state.authorizationPending = true;
  const submitButton = form.querySelector('[type="submit"]');
  submitButton.disabled = true;
  submitButton.textContent = "正在生成…";
  try {
    const result = await request("/api/mcp/authorization", { method: "POST", body: JSON.stringify({ label: formData.get("label"), server_ids: serverIDs, application_ids: applicationIDs, duration_minutes: durationMinutes }) });
    if (!form.isConnected) {
      notify("授权已生成，可在 AI 授权的有效授权列表中查看和复制。");
      return;
    }
    const resultPanel = document.querySelector("#mcp-authorization-result");
    resultPanel.dataset.authorizationId = result.id;
    resultPanel.dataset.expiresAt = result.expires_at;
    resultPanel.innerHTML = `<h3>授权码已生成</h3><p>本次授权包含 ${serverIDs.length} 台服务器、${applicationIDs.length} 个应用。</p><code class="mono authorization-code">${escapeHTML(result.code)}</code><p>到期时间 ${escapeHTML(formatDate(result.expires_at))}。请将此码提供给当前 Agent。</p><button type="button" class="button button-secondary" id="copy-authorization"><svg class="icon" aria-hidden="true"><use href="#icon-copy"/></svg>复制授权码</button>`;
    resultPanel.querySelector("#copy-authorization").addEventListener("click", () => copyText(result.code));
    scheduleAuthorizationExpiry([{ expires_at: result.expires_at }]);
    await refreshAuthorizationList(form);
  } catch (error) {
    if (!form.isConnected) return;
    errorMessage.textContent = error.message;
    errorMessage.hidden = false;
  } finally {
    state.authorizationPending = false;
    submitButton.disabled = false;
    submitButton.textContent = "生成授权码";
    if (state.section === "ai-authorization") {
      const currentButton = document.querySelector("#generate-authorization");
      if (currentButton) {
        currentButton.disabled = false;
        currentButton.textContent = "生成授权码";
      }
    }
  }
}

async function refreshAuthorizationList(form) {
  try {
    const current = await request("/api/mcp/authorizations");
    if (!form?.isConnected) return;
    document.querySelector("#mcp-authorization-list").innerHTML = current.length ? current.map(authorizationRow).join("") : '<p class="scope-empty">暂无有效授权。</p>';
    scheduleAuthorizationExpiry(current);
  } catch (error) {
    if (form?.isConnected) notify(`授权列表刷新失败，${error.message}`, true);
  }
}

function scheduleAuthorizationExpiry(authorizations) {
  if (state.authorizationTimer) window.clearTimeout(state.authorizationTimer);
  if (!authorizations.length) return;
  const expires = Math.min(...authorizations.map((authorization) => new Date(authorization.expires_at).valueOf()));
  state.authorizationTimer = window.setTimeout(() => {
    if (state.section !== "ai-authorization") return;
    const result = document.querySelector("#mcp-authorization-result");
    if (result.dataset.expiresAt && new Date(result.dataset.expiresAt).valueOf() <= Date.now()) {
      result.innerHTML = "<p>授权码已过期。可重新选择资源并生成授权。</p>";
      delete result.dataset.expiresAt;
    }
    refreshAuthorizationList(document.querySelector("#mcp-authorization-form"));
  }, Math.max(0, expires - Date.now()) + 100);
}

function authorizationRow(authorization) {
  const scopes = (authorization.scopes || []).map((scope) => `${scope.kind === "server" ? "服务器" : "应用"}：${scope.name}`).join("、");
  return `<div class="authorization-row">
    <div><strong>${escapeHTML(authorization.label || "未命名授权")}</strong><p>${escapeHTML(scopes || "范围已删除")} · 到期 ${escapeHTML(formatDate(authorization.expires_at))}</p>${authorization.code ? `<code class="mono authorization-code">${escapeHTML(authorization.code)}</code><button class="text-button" type="button" data-copy-authorization="${escapeHTML(authorization.code)}">复制授权码</button>` : ""}</div>
    <button class="text-button text-danger" type="button" data-revoke-authorization>撤销</button>
    <div class="authorization-revoke-actions" hidden>
      <button class="text-button" type="button" data-cancel-revoke>取消</button>
      <button class="text-button text-danger" type="button" data-confirm-revoke="${escapeHTML(authorization.id)}">确认撤销</button>
    </div>
  </div>`;
}

async function revokeMCPAuthorization(button) {
  const id = button.dataset.confirmRevoke;
  button.disabled = true;
  try {
    await request(`/api/mcp/authorizations/${encodeURIComponent(id)}`, { method: "DELETE" });
    notify("授权已撤销");
    const form = document.querySelector("#mcp-authorization-form");
    const result = document.querySelector("#mcp-authorization-result");
    if (result?.dataset.authorizationId === id) {
      result.innerHTML = "<p>此授权已撤销。可重新选择资源并生成授权。</p>";
      delete result.dataset.expiresAt;
      delete result.dataset.authorizationId;
    }
    if (form) await refreshAuthorizationList(form);
  } catch (error) {
    notify(error.message, true);
  } finally {
    button.disabled = false;
  }
}

function backupRow(backup) {
  return `<tr><td><strong class="mono">${escapeHTML(backup.name)}</strong></td><td>${backup.kind === "daily" ? "每日" : "手动"}</td><td>${escapeHTML(formatDate(backup.created_at))}</td><td>${formatBytes(backup.size)}</td><td><a class="text-button" href="/api/backups/${encodeURIComponent(backup.name)}" download>下载</a></td></tr>`;
}

async function createBackup() {
  await request("/api/backups", { method: "POST" });
  notify("备份已创建并通过完整性检查");
  await refreshSummary();
  await renderBackups();
}

async function previewImport(event) {
  event.preventDefault();
  const formData = new FormData(event.currentTarget);
  const preview = await request("/api/import/preview", { method: "POST", body: formData });
  state.pendingImportToken = preview.token;
  const warnings = preview.warnings.map((warning) => `<li>${escapeHTML(warning)}</li>`).join("");
  const servers = preview.servers.map((server) => `<tr><td><strong>${escapeHTML(server.name_en)}</strong>${server.name_zh ? `<small>${escapeHTML(server.name_zh)}</small>` : ""}</td><td class="mono">${escapeHTML(server.id)}</td><td>${escapeHTML(server.status)}</td><td>${escapeHTML(server.public_ipv4 || "—")}</td></tr>`).join("");
  const applications = preview.applications.map((application) => `<tr><td>${escapeHTML(application.name)}</td><td class="mono">${escapeHTML(application.id)}</td><td>${escapeHTML(application.server_id || "未关联")}</td><td>${escapeHTML(application.url || "—")}</td></tr>`).join("");
  document.querySelector("#import-result").innerHTML = `
    <div class="import-preview">
      <div class="preview-heading"><strong>预览结果</strong><span>${preview.server_count} 台服务器 · ${preview.application_count} 个应用</span></div>
      <p class="form-note">下表显示工作簿中的来源 ID。确认导入后，新记录会由程序生成 ID，并自动重映射服务器层级和应用关联。</p>
      ${warnings ? `<ul class="warning-list">${warnings}</ul>` : ""}
      <details><summary>服务器（${preview.server_count}）</summary><div class="preview-table"><table><thead><tr><th>名称</th><th>来源 ID</th><th>状态</th><th>公网 IPv4</th></tr></thead><tbody>${servers}</tbody></table></div></details>
      <details><summary>应用（${preview.application_count}）</summary><div class="preview-table"><table><thead><tr><th>名称</th><th>来源 ID</th><th>来源服务器 ID</th><th>访问地址</th></tr></thead><tbody>${applications}</tbody></table></div></details>
      <div class="modal-actions"><button class="button button-secondary" id="cancel-import" type="button">取消预览</button><button class="button button-primary" id="commit-import" type="button">确认导入</button></div>
    </div>`;
  document.querySelector("#cancel-import").addEventListener("click", () => {
    state.pendingImportToken = "";
    document.querySelector("#import-result").replaceChildren();
  });
  document.querySelector("#commit-import").addEventListener("click", commitImport);
}

async function commitImport() {
  if (!state.pendingImportToken) return;
  const result = await request("/api/import/commit", {
    method: "POST", body: JSON.stringify({ token: state.pendingImportToken }),
  });
  state.pendingImportToken = "";
  document.querySelector("#import-result").innerHTML = `<div class="success-panel"><strong>导入完成</strong><p>新增 ${result.servers_added} 台服务器、${result.applications_added} 个应用，跳过 ${result.skipped} 条记录。</p></div>`;
  notify("工作簿数据已导入");
  await refreshSummary();
}

function openModal(title, formID, body) {
  modalState.opener = document.activeElement;
  modalContent.innerHTML = `<form id="${formID}" class="record-form"><div class="modal-heading"><div><p class="eyebrow">INFRASTRUCTURE INVENTORY</p><h2 id="modal-title">${escapeHTML(title)}</h2><p class="modal-unsaved" data-modal-unsaved hidden>未保存</p></div><div class="modal-heading-actions"><button class="button button-secondary modal-expand" type="button" data-expand-modal aria-pressed="false">展开</button><button class="icon-button" type="button" data-close aria-label="关闭">×</button></div></div>${body}</form>`;
  bindModalForm(modalContent.querySelector("form"));
  modal.showModal();
  modalContent.querySelectorAll("[data-close]").forEach((button) => button.addEventListener("click", requestModalClose));
  modalContent.querySelector("[data-expand-modal]").addEventListener("click", toggleModalSize);
  bindSecretControls(modalContent);
}

function formSnapshot(form) {
  if (!form?.elements) return "";
  return JSON.stringify(Array.from(form.elements)
    .filter((control) => control.name)
    .map((control) => ({
      name: control.name,
      type: control.type || "",
      value: control.type === "checkbox" || control.type === "radio"
        ? Boolean(control.checked)
        : String(control.value ?? ""),
    })));
}

function updateModalDirtyState() {
  if (!modalState.form) return;
  modalState.isDirty = formSnapshot(modalState.form) !== modalState.initialSnapshot;
  const indicator = modal.querySelector("[data-modal-unsaved]");
  if (indicator) indicator.hidden = !modalState.isDirty;
}

function bindModalForm(form) {
  modalState.form = form;
  modalState.initialSnapshot = formSnapshot(form);
  modalState.isDirty = false;
  form.addEventListener("input", updateModalDirtyState);
  form.addEventListener("change", updateModalDirtyState);
}

function toggleModalSize(event) {
  const expanded = modal.classList.toggle("is-expanded");
  event.currentTarget.ariaPressed = String(expanded);
  event.currentTarget.textContent = expanded ? "还原" : "展开";
  event.currentTarget.title = expanded ? "还原编辑窗口大小" : "展开编辑窗口";
}

function closeDiscardDialog() {
  if (discardDialog?.open) discardDialog.close();
}

function keepEditing() {
  closeDiscardDialog();
  modalState.form?.querySelector("input, select, textarea")?.focus();
}

function discardChanges() {
  closeDiscardDialog();
  modalState.isDirty = false;
  closeModal();
}

function requestModalClose() {
  if (!modal.open) return;
  if (!modalState.isDirty) {
    closeModal();
    return;
  }
  if (discardDialog?.showModal) {
    if (!discardDialog.open) discardDialog.showModal();
    discardDialog.querySelector("[data-keep-editing]")?.focus();
    return;
  }
  if (window.confirm("放弃未保存的更改吗？已填写的内容将会丢失。")) discardChanges();
}

function bindSecretControls(container) {
  container.querySelectorAll("[data-secret-action]").forEach((button) => {
    button.addEventListener("click", async () => {
      const input = container.querySelector(`[name="${CSS.escape(button.dataset.secretName)}"]`);
      if (!input) return;
      if (button.dataset.secretAction === "toggle") {
        const visible = input.type === "text";
        input.type = visible ? "password" : "text";
        button.textContent = visible ? "显示" : "隐藏";
        return;
      }
      if (!input.value) {
        notify("当前没有可复制的内容", true);
        return;
      }
      try {
        await navigator.clipboard.writeText(input.value);
      } catch {
        const temporary = document.createElement("textarea");
        temporary.value = input.value;
        temporary.style.position = "fixed";
        temporary.style.opacity = "0";
        container.appendChild(temporary);
        temporary.select();
        const copied = document.execCommand("copy");
        temporary.remove();
        if (!copied) {
          notify("复制失败，请手动选择并复制", true);
          return;
        }
      }
      const originalText = button.textContent;
      button.textContent = "已复制";
      window.setTimeout(() => { button.textContent = originalText; }, 1400);
    });
  });
}

function closeModal() {
  if (modal.open) modal.close();
}

document.querySelectorAll(".nav-item").forEach((button) => button.addEventListener("click", () => setSection(button.dataset.section)));
document.querySelector("#primary-action").addEventListener("click", () => {
  if (state.section === "servers") editServer();
  if (state.section === "applications") editApplication();
  if (state.section === "backups") createBackup();
});
modal.addEventListener("click", (event) => {
  if (event.target === modal) requestModalClose();
});
modal.addEventListener("cancel", (event) => {
  event.preventDefault();
  requestModalClose();
});
modal.addEventListener("close", () => {
  closeDiscardDialog();
  modal.classList.remove("is-expanded");
  modalContent.replaceChildren();
  const opener = modalState.opener;
  modalState.form = null;
  modalState.initialSnapshot = "";
  modalState.isDirty = false;
  modalState.opener = null;
  opener?.focus?.();
});

discardDialog?.addEventListener("click", (event) => {
  if (event.target === discardDialog) keepEditing();
});
discardDialog?.addEventListener("cancel", (event) => {
  event.preventDefault();
  keepEditing();
});
discardDialog?.querySelector?.("[data-keep-editing]")?.addEventListener("click", keepEditing);
discardDialog?.querySelector?.("[data-discard-changes]")?.addEventListener("click", discardChanges);

setupLocaleSelector();
translateDOM();
refreshSummary().then(() => setSection("servers"));
checkWebView2StorageReminder();
