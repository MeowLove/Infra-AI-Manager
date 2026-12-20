# Release notes · 发布说明

## v1.3.0

### English

- **AI Authorization.** Server cards show the primary IP and support selecting all servers or inverting the selection. Authorization codes generated in the current desktop session can be viewed and copied during their five-minute lifetime.
- **Key files.** Each connection method has Import and Export actions for both key fields. Imported keys are stored when you save the server.
- **Key-only SSH.** Displayed and copied commands include `-i "<私钥路径>"`. Replace the placeholder with your local private key path.
- **Windows icon.** The desktop app uses the project logo in its sidebar and native window. Both Windows executables embed the icon for Explorer and shortcuts.
- **Upgrade from v1.1.0.** Both versions use SQLite schema 18. Replace the executables and keep the existing data directory. See the [upgrade instructions](README.md#install-or-upgrade).

### 简体中文

- **AI 授权。** 服务器卡片显示主要 IP，并提供「全选」和「反选」。本次桌面程序运行期间生成的授权码，可在五分钟有效期内再次查看和复制。
- **密钥文件。** 每条访问方式的公钥和私钥字段均提供「导入」和「导出」。点击「保存服务器」后，导入的密钥才会写入台账。
- **仅密钥 SSH。** 显示和复制的命令包含 `-i "<私钥路径>"`。运行前请将占位符替换为本机私钥文件的路径。
- **Windows 图标。** 桌面程序的侧栏和原生窗口使用项目 Logo。两个 Windows EXE 都嵌入了图标，供资源管理器和快捷方式显示。
- **从 v1.1.0 升级。** 两版使用相同的 SQLite 数据库结构（版本 18）。替换 EXE 并保留原数据目录。详见[升级说明](README_CN.md#安装与升级)。
