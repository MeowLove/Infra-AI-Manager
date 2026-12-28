---
title: "Infra AI Manager v3 — 本地基础设施台账与 AI 协作"
slug: "infra-ai-manager-v3"
date: "2026-12-28T19:26:23+08:00"
excerpt: "Infra AI Manager v3 是一款 Windows 桌面工具，用于在本地管理服务器、应用和连接资料，并让 AI 助手通过只读 MCP 查询指定工作区。需要读取凭据时，可临时授权指定资源。"
tags:
  - Infra AI Manager
  - 基础设施管理
  - 服务器台账
  - 应用台账
  - Windows
  - SQLite
  - MCP
  - Codex
  - Claude Desktop
  - AI 运维
  - 工作区
  - 凭据授权
---

## 在桌面维护台账，让 AI 查询指定工作区

Infra AI Manager v3 是一款 Windows 桌面工具，用来集中管理服务器、应用及其部署和连接资料。你可以为个人、公司或项目建立独立的本地工作区。接入 Codex 或 Claude Desktop 后，AI 助手可以通过只读 MCP 查询指定工作区。任务需要连接凭据时，你可以在桌面端选择资源并设置授权期限。

本文以 **v3.5.0** 为例介绍 v3 系列。项目采用 GPLv3 许可证。

[查看 Windows 发布包](https://github.com/MeowLove/Infra-AI-Manager/releases) · [浏览项目源码](https://github.com/MeowLove/Infra-AI-Manager) · [阅读中文使用说明](https://github.com/MeowLove/Infra-AI-Manager/blob/main/README_CN.md)

## 桌面程序截图

点击缩略图可查看原图。

<table>
  <tr>
    <td><a href="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Servers.jpg"><img src="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Servers.jpg" alt="服务器台账界面" width="360"></a><br><strong>服务器台账</strong></td>
    <td><a href="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Application.jpg"><img src="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Application.jpg" alt="应用台账界面" width="360"></a><br><strong>应用台账</strong></td>
  </tr>
  <tr>
    <td><a href="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-AI-Authorization.jpg"><img src="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-AI-Authorization.jpg" alt="AI 授权界面" width="360"></a><br><strong>AI 授权</strong></td>
    <td><a href="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Backup-Recovery.jpg"><img src="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Backup-Recovery.jpg" alt="备份与恢复界面" width="360"></a><br><strong>备份与恢复</strong></td>
  </tr>
  <tr>
    <td><a href="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Workspaces.jpg"><img src="https://raw.githubusercontent.com/MeowLove/Infra-AI-Manager/24594d05434d6396f14d485f89ea46ee38becbfb/docs/img/Demo-Workspaces.jpg" alt="工作区登记与切换界面" width="360"></a><br><strong>工作区</strong></td>
    <td></td>
  </tr>
</table>

## 从应用找到服务器、部署资料和运行手册

服务器和应用分别登记，也可以相互关联。排查问题时，可以从应用记录跳到宿主服务器，也可以从服务器查看它托管的应用。地址、用途、部署方式、依赖、运行手册和备份位置可以随记录维护。已有 Excel 台账可以预览后导入。

当多个桌面窗口打开同一工作区时，数据库记录锁会保护正在编辑的条目。程序异常退出留下的锁，可以在确认后接管。**备份/恢复**页面可以创建台账快照并查看每日备份。快照保存在工作区的 `backups/` 目录，恢复前会校验备份。

### 环境和标签按需填写

**环境**用于记录资源所处的运行环境。每条记录可填一个值，例如 `production` 或 `staging`。**标签**可以填多个，用来表示业务归属、用途或技术类别，例如 `finance`、`database` 和 `monitoring`。服务器与应用各自保存环境和标签，两项都可以留空。

即使只记得部分文字，也能在桌面程序和 MCP 中搜索。v3.5.0 的文本查询忽略大小写，支持子串匹配。多个关键词可以分别命中不同字段，每个词都需要命中。例如，`prod finance` 可以找到环境为 `Production`、标签为 `Finance` 的记录。由 4–128 个字母或数字组成的关键词支持一处拼写差异，输入 `prodution` 也可以匹配 `production`。明确知道环境或标签时，可以使用忽略大小写的完整值筛选。

## 为个人、公司和项目保留各自的工作区

每个工作区有独立的 SQLite 台账、备份和凭据授权。首次启动使用程序旁的 `data/`。点击桌面页头的工作区控件，可以创建工作区、登记已有目录或切换台账。在登记表单中，先选择“登记已有工作区”或“创建新工作区”，再使用对应的提交按钮。

工作区 ID 用于区分 MCP 绑定，描述可以写明台账用途，例如「公司生产基础设施」。每个 MCP 进程固定读取启动时指定的工作区。桌面程序切换工作区后，正在运行的 MCP 进程继续读取原先绑定的台账。

## 让 Agent 先查台账，再按需读取凭据

在桌面程序的**工作区**页面切换到目标台账，复制生成的 Codex 配置。Claude Desktop 等支持本地 STDIO MCP 的客户端，可以将 `infra-ai-manager-mcp.exe` 配置为启动命令，并用 `-data-dir` 指定目标工作区。只在客户端启用该项目需要查询的工作区。 [查看 Codex 和 Claude Desktop 配置示例](https://github.com/MeowLove/Infra-AI-Manager/blob/main/README_CN.md#通过-mcp-接入-ai)

1. **确认台账。** Agent 调用 `get_workspace`，核对工作区名称和描述。
2. **找到资源。** Agent 使用 `list_servers` 或 `list_applications` 浏览记录，用 `search_servers` 或 `search_applications` 查找运维详情。出现多条结果时，根据 ID、环境和关联关系确认目标。
3. **在需要时授权。** 你在桌面端的 **AI 授权** 页面勾选目标服务器或应用，设置有效期并生成授权码。Agent 使用 `unlock_credentials` 解锁，再按资源 ID 查询允许读取的凭据。授权可提前撤销。

接入后，可以交给 Agent 一个只需查台账的任务：

> 请先确认当前连接的是公司工作区，再查找生产环境里带有 `finance` 标签的应用。列出应用名称、ID、关联服务器和已登记的运行手册。

### 已连接的 Agent 能看到什么

| 信息 | 访问方式 |
| --- | --- |
| 工作区身份、服务器和应用概览、允许共享的运维详情 | 已连接的 MCP 客户端可直接查询 |
| 已启用且允许共享的服务器连接方式、应用管理员凭据 | 需要覆盖对应资源的有效授权码 |
| 私有备注、标记为私有的连接方式、备份位置 | 保留在桌面台账 |
| 显式开启 MCP 共享的文件或文件夹引用 | 运维查询可返回路径元数据 |

MCP 以只读方式打开 SQLite。远程连接和读取引用文件由另行授权的工具执行。台账数据库及其备份以明文保存密码和密钥，请按敏感文件保管。 [查看 MCP 工具、字段和授权恢复说明](https://github.com/MeowLove/Infra-AI-Manager/blob/main/docs/MCP-REFERENCE.md)

## 在 Windows 上开始使用

1. 在发布页下载所需版本的 Windows amd64 ZIP，解压到有写入权限的本地目录。如果发布页尚未提供 v3.5.0 ZIP，可按该版本的源码说明自行构建。 [GitHub Releases](https://github.com/MeowLove/Infra-AI-Manager/releases) · [v3.5.0 源码构建说明](https://github.com/MeowLove/Infra-AI-Manager/blob/24594d05434d6396f14d485f89ea46ee38becbfb/README_CN.md#构建与打包)
2. 将 `infra-ai-manager.exe` 和 `infra-ai-manager-mcp.exe` 放在同一目录，启动 `infra-ai-manager.exe`。桌面程序需要 Microsoft Edge WebView2 Runtime，界面支持英文、简体中文和俄文。
3. 在默认工作区新增一台服务器和一个关联应用，或从 Excel 导入已有台账。使用已有 SQLite 数据库或备份前，请核对版本。v3.5.0 要求 **SQLite schema 20**。
4. 需要接入 AI 时，从目标工作区复制 MCP 配置。连接后先执行一次工作区查询，再尝试按应用名或环境查找记录。
