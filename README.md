# SSHPad

> 免费开源的 Windows SSH 管理与运维面板
>
> Free, open-source SSH manager and server operations panel for Windows.

[![Download](https://img.shields.io/badge/Download-SSHPad%2026.12.13-3FDD8F?style=for-the-badge)](https://github.com/HacknetApex/SSHPad/releases/latest)

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4)
![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8)
![Wails](https://img.shields.io/badge/Wails-v3-DF0000)
![Vue](https://img.shields.io/badge/Vue-3-42B883)
![Version](https://img.shields.io/badge/version-26.12.13-4F8CFF)
![License](https://img.shields.io/badge/license-MIT-3FDD8F)

---

## 简体中文

### 项目介绍

SSHPad 是一款面向 Windows 桌面端的免费开源 SSH 管理与运维面板，使用 Go + Wails v3 + Vue 3 + TypeScript 构建。

所有连接均由本机直接建立到目标服务器，不经过任何中转服务器；无需注册账号、无需登录、连接数量不设上限。连接信息加密保存在本地 SQLite 数据库中。

> SSHPad 是独立开源项目，与极目、GMSSH、宝塔面板、1Panel 及其所属公司无任何关联。

### 功能特性

**连接与终端**

- 启动即首页：左侧功能栏、顶部工具栏、机器卡片列表，点击机器开始连接
- 真实连接日志：SSH 握手、桌面初始化、代理状态、监听端口均执行远端真实命令并记录真实时间
- 多终端窗口：基于 xterm.js，自适应尺寸、复制粘贴、断线后保留窗口占位
- 密码 / 私钥认证，本地加密存储，连接数量无上限

**桌面化多会话**

- 顶部固定「SSHPad 首页」标签，每台服务器一个独立桌面标签，来回切换保留状态
- 可拖拽、缩放、最小化、最大化、层叠的窗口管理器
- 桌面 Dock、开始菜单、桌面右键菜单
- 六套主题：深空蓝、石墨黑、深海青、极光、晨曦白、暖纸白

**服务器运维**

- 服务器监控：CPU、内存、磁盘、实时网速、负载，后端定时采集并推送
- 此电脑与文件管理器：快速访问、磁盘分区、上传下载、新建、重命名、回收站
- 文本编辑器：直接编辑远端文件，支持新建文档与 `Ctrl+S` 保存
- 任务管理器：进程排行与结束、性能指标、常见服务启停
- 设置中心：系统信息、系统授权、系统日志、DNS、时区、个性化
- 数据库管理：MySQL / MariaDB 列表、创建与删除
- 实用工具：磁盘、内存、目录占用、进程、网络、系统更新与缓存清理

**网站与容器**

- 网站管理：Nginx 站点创建、域名绑定、PHP-FPM、Let's Encrypt SSL、MySQL、reload、配置查看
- Docker 平台：一键安装、镜像加速、容器启停删与实时日志、镜像拉取、网络与卷管理、Compose 部署
- 应用中心：Nginx、Docker、MySQL、Redis、PHP-FPM、Node.js、Python3、宝塔、1Panel、aaPanel 的远端检测、安装与卸载
- 所有安装、建站、数据库、DNS、时区操作均在远端服务器执行

**批量与更新**

- 批量添加机器、连接导入导出、多机批量执行命令并逐台展示结果
- 启动自动检查更新，首页侧边栏可手动检查；支持下载进度、静默覆盖安装并自动重启

### 下载与安装

- GitHub 下载：<https://github.com/HacknetApex/SSHPad/releases/latest>
- 安装包直链：<https://github.com/HacknetApex/SSHPad/releases/latest/download/SSHPad-x64-installer.exe>
- 项目主页：<https://github.com/HacknetApex/SSHPad>
- 系统要求：Windows 10 / 11（x64），需要 WebView2 运行时（Windows 11 默认自带）

安装包为 NSIS 安装程序，安装到本机后从桌面或开始菜单启动即可。

> 首次运行如出现 SmartScreen 提示，请选择「更多信息 → 仍要运行」。

### 使用方式

1. 打开 SSHPad，进入首页机器列表。
2. 点击「添加机器」，填写名称、主机、端口、用户名与密码或私钥。
3. 点击机器卡片，等待真实连接日志完成。
4. 进入服务器桌面后，双击图标打开终端、文件、监控、网站、Docker 等功能。
5. 顶部「SSHPad 首页」可随时返回连接列表，主机标签会保留桌面状态。

### 自动更新

- 启动 3 秒后自动检查新版本，首页侧边栏同时提供「检查更新」入口。
- 检测到新版本会弹出提示，可选择稍后处理或立即下载安装。
- 更新包下载完成后自动启动安装程序，覆盖安装到原路径，保留本地数据。

### 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 | Go、Wails v3 |
| 前端 | Vue 3、TypeScript、Element Plus、Vite |
| 终端 | xterm.js |
| 图表 | ECharts |
| 本地存储 | SQLite（连接信息加密） |
| 远程能力 | golang.org/x/crypto/ssh、SFTP |

### 从源码构建

环境要求：Go 1.26+、Node.js 18+、Wails v3 CLI、NSIS 3.x。

```bash
# 安装前端依赖
cd frontend
npm install
cd ..

# 开发模式
wails3 dev

# 生产构建
wails3 build

# 打包 Windows 安装包
wails3 package GOOS=windows
```

构建产物：`bin/SSHPad-x64-installer.exe`

### 安全与隐私

- 不依赖云端账号，不上传连接信息与服务器数据。
- 所有 SSH 会话由本机直连目标服务器，无中转、无代理。
- 连接密码与私钥仅保存在本地数据库，并使用本地密钥加密。
- 涉及系统级操作时统一使用 `sudo -n` 提权，并在无权限时锁定相关功能。

### 版本号规则

版本号格式为 `YY.M.D`（年.月.日），例如 `26.12.13` 表示 2026 年 12 月 13 日。版本号集中定义于 `internal/version/version.go`。

### 参与贡献

欢迎提交 Issue 与 Pull Request。提交前请确保：

- `go build .` 与 `go test ./internal/...` 通过
- `cd frontend && npm run build` 通过
- 不引入账号体系、中转服务或与免费开源定位冲突的功能

### 开源声明

SSHPad 是独立开源项目，与极目、GMSSH、宝塔面板、1Panel 及其所属公司无任何关联，也未获得其授权或背书。

---

## English

### Overview

SSHPad is a free, open-source SSH manager and server operations panel for Windows, built with Go, Wails v3, Vue 3, and TypeScript.

Every SSH connection is established directly from your machine to the target server. There is no relay server, no account system, and no connection limit. Credentials are encrypted and stored locally in SQLite.

> SSHPad is an independent open-source project. It is not affiliated with, endorsed by, or connected to GMSSH, Baota (BT Panel), 1Panel, or their parent companies.

### Features

**Connections and terminal**

- Home screen with machine cards, toolbar, and a sidebar for management, batch tasks, settings, and help
- Real connection log: SSH handshake, desktop initialization, proxy status, and listening ports are collected with real remote commands and timestamps
- Multi-session desktop: a fixed home tab plus one desktop tab per server, preserving window state when switching
- Draggable, resizable, minimizable, maximizable, and stackable windows
- Desktop dock, start menu, and desktop context menu
- Six built-in themes: Deep Space Blue, Graphite Black, Deep Sea Cyan, Aurora, Morning White, Warm Paper

**Server operations**

- Live monitoring: CPU, memory, disk, network throughput, and load average pushed from the backend
- This PC and file manager: quick access, disk partitions, upload/download, create, rename, and recycle bin
- Text editor for remote files, with new-document creation and `Ctrl+S` saving
- Task manager: process list, performance metrics, and service control
- Server settings: system information, privileges, logs, DNS, timezone, and appearance
- Database management for MySQL / MariaDB
- Utilities: disk, memory, directory usage, processes, network, system updates, and package cache cleanup

**Websites and containers**

- Website management: Nginx sites, domains, PHP-FPM, Let's Encrypt SSL, MySQL databases, reload, and config viewer
- Docker platform: installation, registry mirrors, container lifecycle and live logs, image pull, networks, volumes, and Compose
- App center: remote detection, installation, and removal for Nginx, Docker, MySQL, Redis, PHP-FPM, Node.js, Python3, Baota, 1Panel, and aaPanel
- All install, website, database, DNS, and timezone operations run on the remote server

**Batch and updates**

- Batch machine creation, connection import/export, and multi-server command execution with per-server results
- Automatic update check on startup and a manual check entry in the sidebar, with download progress, in-place silent upgrade, and automatic restart

### Download and installation

- GitHub Releases: <https://github.com/HacknetApex/SSHPad/releases/latest>
- Installer: <https://github.com/HacknetApex/SSHPad/releases/latest/download/SSHPad-x64-installer.exe>
- Project homepage: <https://github.com/HacknetApex/SSHPad>
- Requirements: Windows 10 / 11 (x64) with the WebView2 runtime (included in Windows 11)

The installer is built with NSIS. After installation, launch SSHPad from the desktop shortcut or the Start menu.

> If SmartScreen appears on first launch, choose "More info" and then "Run anyway".

### Getting started

1. Open SSHPad. The home screen shows your machine list.
2. Click "Add machine" and enter the name, host, port, username, and password or private key.
3. Click a machine card and wait for the real connection log to finish.
4. On the server desktop, double-click icons to open the terminal, files, monitoring, websites, Docker, and more.
5. Use the "SSHPad Home" tab at any time to return to the machine list; server tabs keep their window state.

### Automatic updates

- The app checks for updates three seconds after startup, and the sidebar provides a manual check entry.
- When a new version is available, a dialog offers to postpone or download and install immediately.
- After download, the installer runs automatically, upgrades in place, and restarts SSHPad while keeping local data.

### Tech stack

| Layer | Technology |
| --- | --- |
| Backend | Go, Wails v3 |
| Frontend | Vue 3, TypeScript, Element Plus, Vite |
| Terminal | xterm.js |
| Charts | ECharts |
| Local storage | SQLite with encrypted credentials |
| Remote access | golang.org/x/crypto/ssh, SFTP |

### Build from source

Requirements: Go 1.26+, Node.js 18+, Wails v3 CLI, NSIS 3.x.

```bash
# Install frontend dependencies
cd frontend
npm install
cd ..

# Development
wails3 dev

# Production build
wails3 build

# Build the Windows installer
wails3 package GOOS=windows
```

Output: `bin/SSHPad-x64-installer.exe`

### Security and privacy

- No cloud account, no upload of credentials or server data.
- Every SSH session is a direct connection from your machine; no relay or proxy.
- Passwords and private keys stay in the local database and are encrypted with a local key.
- System-level operations use `sudo -n`; features are locked when the current account has no privilege.

### Versioning

Versions use the `YY.M.D` format. For example, `26.12.13` means December 13, 2026. The version is defined in `internal/version/version.go`.

### Contributing

Issues and pull requests are welcome. Before submitting, make sure that:

- `go build .` and `go test ./internal/...` pass
- `cd frontend && npm run build` passes
- The change does not introduce an account system, relay service, or anything that conflicts with the free and open-source scope

### License

MIT License. See [LICENSE](LICENSE) for details.
