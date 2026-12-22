<div align="center">

# GitCheckCommits

**快速、原生的本地与远程 Git 仓库贡献者分析工具**
*将 GitHub Insights → Contributors 带到你的桌面 — 在仅 ~16.2 MB 的原生应用（零 Electron）中分析提交、代码变动、多仓库工作区与作者详情。*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Wails-v2.17-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_5-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[下载](https://github.com/krl76/GitCheckCommits/releases) •
[截图](#截图) •
[核心特性](#核心特性) •
[安装](#安装) •
[使用指南](#使用指南) •
[常见问题](#常见问题) •
[支持项目](#支持项目) •
[从源码构建](#从源码构建)

**[English](README.md)** • **[Русский](README.ru.md)** • **[Español](README.es.md)** • **中文**

</div>

---

## 简介

**GitCheckCommits** 是一款轻量级跨平台桌面应用，将 GitHub 的 **Insights → Contributors** 体验带到你能访问的*任意* Git 仓库 — 本地目录、GitHub/GitLab/Bitbucket/Gitea 私有仓库或自建服务器 — 无 API 速率限制，也无需上传任何代码。

应用基于 **Go + Wails v2** 与系统原生 WebView（Windows **WebView2**、macOS/Linux **WebKit**）及纯 Go **SQLite** 缓存（`modernc.org/sqlite`）构建，单个可执行文件仅约 **16.2 MB**，支持毫秒级动态筛选，并对本地仓库严格保持**只读访问**。

---

## 截图

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits — Git 贡献者分析仪表盘" />
  </picture>
  <br />
  <em>贡献者仪表盘 — 同步周提交时间线、交互式 <code>dataZoom</code> 选区、仓库归属图标与排名卡片</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="贡献者详情抽屉：提交记录、文件变动与语言分布" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="作者别名与 .mailmap 管理器" />
  <br />
  <em>贡献者详情（提交、单文件变动、目录与语言） &nbsp;•&nbsp; 作者别名与 <code>.mailmap</code> 管理器</em>
</p>

---

## 核心特性

- **仓库分组与拖拽排序：** 在侧边栏创建可折叠分组、一键勾选整组、拖拽移动或排序仓库与分组，并支持按 `ownerName` 自动分组。
- **GitHub 主页与多主页对比：** 输入用户名或 URL 添加 GitHub 主页，标记“我的主页”（`ME`），直接在主界面查看统计 KPI、提交活动图、语言与仓库列表（一键 **`Track`**），勾选 **2 个及以上主页**即可并排对比。
- **更直观的作者别名与 `.mailmap` 管理：** 自动重复建议、邮箱标签删除按钮、分组内 **`+ Add email`** 手动添加、拖拽未分组作者到分组卡片以及一键导入 `.mailmap`。
- **动态噪声过滤（19 个内置规则）：** 实时过滤 lockfile（`package-lock.json`、`go.sum`、`Cargo.lock` 等）、`vendor/**`、`dist/**`、`node_modules/**` 与生成代码，无需重新索引。
- **真实头像与仓库所有者图标：** 自动解析 GitHub / Gravatar 头像，并可在**设置**中切换为 100% 离线模式。
- **多语言与自定义主题：** 支持 **English / Русский / Español / 中文**，内置 6 套主题（**GitHub Dark/Light、Nord、Dracula、Tokyo Night、Solarized Dark**）及带实时预览的**自定义主题编辑器**。
- **自动更新（GitHub Releases）：** 启动时静默检查更新，使用 `SHA256SUMS.txt` 校验 **SHA-256**，支持 Windows 原位更新重启。
- **报告导出：** 导出 **CSV**（汇总或完整提交日志）、**JSON** 与 **2x PNG** 快照。

---

## 安装

前往 [**Releases**](https://github.com/krl76/GitCheckCommits/releases) 页面下载最新二进制文件：

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| **Windows (x64)** | `GitCheckCommits-windows-amd64.exe` | 便携单文件（~16.2 MB），Windows 10/11 内置 Edge WebView2。 |
| **macOS (Universal)** | `GitCheckCommits-macos-universal.zip` | 解压后将 `GitCheckCommits.app` 拖入 `/Applications`。 |
| **Linux (x64)** | `GitCheckCommits-linux-amd64.tar.gz` | 解压并运行 `./GitCheckCommits`（需要 GTK3 + WebKit2GTK 4.1）。 |

> **环境要求：** `PATH` 中已安装 `git`（或在**设置**中指定自定义 `git` 路径）。

---

## 使用指南

1. **添加仓库：** 点击 **Local**（只读）或 **Remote**（托管 `--bare` 缓存，增量 `fetch`）。
2. **分组与拖拽：** 在 `REPOSITORIES` 中新建分组，拖拽仓库归类或调整顺序。
3. **GitHub 主页：** 在 `PROFILES` 中添加用户，点击查看仓库与提交活动，勾选多个主页即可并排对比。
4. **作者别名：** 在 **Author Aliases** 中添加/移除任意邮箱、拖拽未分组作者到已有分组，或导入 `.mailmap`。
5. **语言与主题：** 在 **Settings** 中切换 4 种语言、6 套内置主题，或选择 **Custom** 自定义配色。
6. **导出报告：** 支持 **CSV**、**JSON** 和 **2x PNG**。

---

## 常见问题

<details>
<summary><b>GitCheckCommits 会修改我的本地 Git 仓库吗？</b></summary>

不会。本地仓库严格以**只读模式**打开，永远不会执行 `stage`、`commit`、`fetch` 或删除任何文件。
</details>

<details>
<summary><b>私有仓库的 PAT 令牌如何存储？</b></summary>

可选的 PAT 仅存储在**操作系统原生密钥链**（Windows Credential Manager / macOS Keychain / Linux Secret Service）中，绝不写入 SQLite 或 `.git/config`。
</details>

<details>
<summary><b>可以完全离线使用吗？</b></summary>

可以。本地仓库和已同步缓存完全基于 SQLite 离线运行，你也可以在**设置**中关闭在线头像查询。
</details>

---

## 支持项目

**GitCheckCommits** 100% 免费开源。如果它为你节省了时间，欢迎在 GitHub 点一颗 Star 或自愿赞助：

| 网络 / 资产 | 钱包地址 |
| --- | --- |
| **USDT (TRC-20) / TRX** | `TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2` |
| **TON / USDT (TON)** | `UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde` |

---

## 从源码构建

```bash
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits
cd frontend && npm ci && cd ..

go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

wails build
```
