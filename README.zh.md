<div align="center">

# GitCheckCommits

**原生跨平台 Git 分析、贡献者统计与 GitHub Wrapped 海报生成工具**
*轻量级桌面端 GitHub Insights 替代方案 — 集成多仓库仪表盘、巴士因子（Bus Factor）计算器、代码流失率（Code Churn）、GitHub 年度热力图与 4 页 Wrapped 海报生成器，体积仅 ~16.2 MB（零 Electron）。*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
[![Total Downloads](https://img.shields.io/github/downloads/krl76/GitCheckCommits/total?label=downloads&color=22c55e)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Wails-v2.17-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_5-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[下载](https://github.com/krl76/GitCheckCommits/releases) •
[截图](#截图) •
[核心特性](#核心特性) •
[为什么选择](#为什么选择-gitcheckcommits) •
[安装](#安装) •
[使用指南](#使用指南) •
[常见问题](#常见问题) •
[支持项目](#支持项目) •
[从源码构建](#从源码构建)

**[English](README.md)** • **[Русский](README.ru.md)** • **[Español](README.es.md)** • **中文**

</div>

---

## 简介

**GitCheckCommits** 是一款快速、开源、跨平台的 **Wails 桌面应用**，专注于 **Git 分析** 与 **贡献者统计**。它是 *任意* 仓库的本地优先 **GitHub Insights 替代方案** — 支持本地目录 Git 统计、GitHub/GitLab/Bitbucket/Gitea 私有仓库以及自建服务器，无 API 速率限制，也无需上传源码。

应用基于 **Go + Wails v2** 与原生 WebView（Windows **WebView2**、macOS/Linux **WebKit**）及纯 Go **SQLite** 缓存（`modernc.org/sqlite`）构建，单文件仅约 **16.2 MB**（**无 Electron**），内置离线 **Inter 与 JetBrains Mono** 字体，并对本地仓库严格保持**只读访问**。

---

## 截图

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits 多仓库 Git 分析与贡献者统计仪表盘（暗色与亮色主题）" />
  </picture>
  <br />
  <em>多仓库贡献者仪表盘 — 同步提交时间线、交互式 <code>dataZoom</code> 选区、仓库归属图标与排名卡片（GitHub Dark &amp; Light 主题）</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="GitCheckCommits 本地 Git 统计贡献者详情抽屉：提交记录、文件变动、目录与语言分布" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="GitCheckCommits 作者别名与 .mailmap 管理器：自动重复检测、邮箱标签与拖拽分组" />
  <br />
  <em>贡献者详情（提交、单文件变动、目录与语言） &nbsp;•&nbsp; 作者别名与 <code>.mailmap</code> 管理器</em>
</p>

<p align="center">
  <img src="docs/screenshots/profile-heatmap.png" width="49%" alt="GitCheckCommits GitHub 主页视图：365 天 GraphQL 贡献热力图、年份筛选、连续提交与侧边栏仓库分组" />
  <img src="docs/screenshots/team-insights.png" width="49%" alt="GitCheckCommits 团队洞察面板：7x24 热力图、Bus Factor、代码变动率、热点文件与目录归属矩阵" />
  <br />
  <em>GitHub 主页与 365 天贡献热力图（含仓库分组） &nbsp;•&nbsp; 团队洞察（7×24 热力图、Bus Factor、变动率、热点与代码归属）</em>
</p>

<p align="center">
  <img src="docs/screenshots/wrapped-poster.png" width="760" alt="GitCheckCommits 生成的 GitHub Wrapped 2026 年度回顾海报：提交数、峰值日、最长连续、热门语言与仓库" />
  <br />
  <em>GitHub Wrapped 4 页海报轮播 — 丝滑动画、隐藏私有仓库、导出 2x PNG、长图拼图与一键导出 4 张图片</em>
</p>

---

## 核心特性

- **仓库分组与拖拽排序：** 可折叠文件夹分组、支持部分选中的 **`indeterminate`** 复选框、按所有者自动分组、拖拽排序与移动、实时搜索与 **`All / Local / Remote / Errors`** 筛选、**`Ctrl+K` 快速切换**以及 **`OpenRepoLocation`** 打开本地目录。
- **团队洞察（Team Insights）：** 内置 **`Bus Factor`（巴士因子）计算器**、周期趋势变化、**星期 × 小时（`7×24`）热力图**、作息类型（`owl` / `lark` / `balanced`）、周末与深夜提交占比（`%`）、**代码流失率（Code Churn Ratio）**、平均提交大小、**热点文件（Hotspots）**与按目录划分的**代码归属矩阵（Code Ownership Matrix）**。
- **GitHub 与 GitLab 主页、OAuth Device Flow 与并排对比：** 一键 **Sign in with GitHub** 与 **Sign in with GitLab**（**OAuth Device Flow**，无需 Client Secret，令牌严格存储于**系统密钥链**），支持 **`gitlab.com` 与自托管 GitLab**、私有仓库/项目与事件、标记自己的主页（**`ME`**），点击 **`Track`** 可选择 **`完整统计` / `仅提交`**，支持 **2+ 主页并排对比** 与 **合并主页（`GH+GL`）**（含自定义 **`DateRangePicker`**、语言→仓库下钻及合并 **`Wrapped`**）。
- **365 天 GraphQL 贡献热力图与完整往年数据：** 通过 **`contributionsCollection(from, to)`** 加载完整历年数据（`2026`、`2025`、`2024`…），统计连续提交（`current` / `longest`）、年度提交最多的仓库、交互式 **`Languages`** 筛选条以及可点击的每日提交图表。
- **4 页 GitHub Wrapped 海报轮播生成器：** 总览（Overview）、年度节奏（Year Rhythm：全年热力图 + 12 个月柱状图）、Top 10 项目与语言、里程碑与同比增长（Milestones & YoY Growth）—— 流畅动画过渡、**`Hide private repos`** 隐私开关，支持导出单张幻灯片、**竖版 PNG 长图拼贴（`2480×5600`）**或**导出 4 张独立 PNG 到文件夹**。
- **作者别名与 `.mailmap`：** 内联邮箱标签、**`+ Add email`**、拖拽作者到分组卡片、内联重命名、自动重复检测与 `.mailmap` 一键导入。
- **远程探测预览与仅提交模式：** 克隆前执行 **Remote Probe Preview** 检查权限并预览仓库信息；可选快速 **commits-only** 索引模式。
- **动态噪声过滤（19 个内置规则）：** 实时过滤 lockfile、构建目录与生成/压缩代码，支持自定义 glob 规则和 **`Hide noise-only commits`**。
- **多格式导出与自动更新：** 支持 **CSV**、**JSON**、**Markdown 报告**（复制到剪贴板）、**2x PNG**；内置 **GitHub Releases 自动更新**（**SHA-256** 校验）；可选**后台自动同步**（`15m`/`30m`/`1h`）及快捷键 `Ctrl+K`、`Ctrl+R`、`Ctrl+,`。
- **4 种语言与自定义主题：** 支持 **English / Русский / Español / 中文**，内置 6 套主题（**GitHub Dark/Light、Nord、Dracula、Tokyo Night、Solarized Dark**）与实时预览的**自定义主题编辑器**，内置离线 **Inter 与 JetBrains Mono** 字体。

---

## 为什么选择 GitCheckCommits？

| 对比项 | GitCheckCommits | 网页版 GitHub Insights | Electron Git 客户端 |
| --- | --- | --- | --- |
| **体积与架构** | **~16.2 MB**，原生 Wails（**无 Electron**） | 仅浏览器标签页 | 150–400 MB（内置 Chromium） |
| **多仓库仪表盘** | **支持** — 分组与工作区 | 仅单仓库 | 有限 |
| **团队健康指标** | **Bus Factor、Code Churn、热点、7×24** | 基础提交图 | 较少内置 |
| **GitHub Wrapped 生成器** | **4 页轮播 + `2480×5600` 长图拼贴** | 无 | 无 |
| **本地隐私与只读** | **100% 本地只读、OS 密钥链鉴权** | 依赖云端 | 因工具而异 |
| **跨平台** | **Windows / macOS / Linux** | Web | Windows / macOS / Linux |

---

## 安装

前往 [**Releases**](https://github.com/krl76/GitCheckCommits/releases) 页面下载最新二进制文件：

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| **Windows (x64)** | `GitCheckCommits-windows-amd64.exe` | 便携单文件（~16.2 MB），Windows 10/11 内置 Edge WebView2。 |
| **macOS (Universal)** | `GitCheckCommits-macos-universal.zip` | 解压后将 `GitCheckCommits.app` 拖入 `/Applications`。 |
| **Linux (x64)** | `GitCheckCommits-linux-amd64.tar.gz` | 解压并运行 `./GitCheckCommits`（需要 GTK3 + WebKit2GTK 4.1）。 |

> **环境要求：** `PATH` 中已安装 `git`（或在**设置**中指定自定义路径）。

---

## 使用指南

1. **添加仓库：** 选择 **Local**（只读）或 **Remote**（支持 **Probe Preview**、托管 `--bare` 缓存及快速 **commits-only** 模式）。
2. **整理多仓库仪表盘：** 创建分组、按所有者自动分组、拖拽排序、使用 **`All / Local / Remote / Errors`** 筛选或按 **`Ctrl+K`** 快速跳转。
3. **查看团队洞察：** 在 **Team Insights** 中分析 **`Bus Factor`**、**Code Churn**、**`7×24` 热力图**、**热点文件**及代码归属矩阵。
4. **连接 GitHub 与生成 Wrapped：** 通过 **Device Flow** 登录查看私有仓库与历年热力图，并排对比 **2+ 主页**，或打开 **Wrapped** 导出单张海报、**`2480×5600` 拼贴图**或 **4 张独立 PNG**（支持 **`Hide private repos`**）。
5. **整理别名与噪声：** 使用内联邮箱标签、拖拽分组和 `.mailmap` 导入，开启 **19 项内置噪声过滤规则**。
6. **导出与同步：** 导出 **CSV**、**JSON**、**Markdown** 或 **2x PNG**，并在设置中配置后台自动同步（`15m`/`30m`/`1h`）与 **SHA-256** 校验自动更新。

---

## 常见问题

<details>
<summary><b>GitCheckCommits 会修改我的本地 Git 仓库吗？</b></summary>

不会。本地仓库严格以**只读模式**打开，永远不会执行 `stage`、`commit`、`fetch` 或删除任何文件。
</details>

<details>
<summary><b>GitHub Device Flow 令牌和私有仓库 PAT 如何存储？</b></summary>

全部仅存储在**操作系统原生密钥链**（Windows Credential Manager / macOS Keychain / Linux Secret Service）中，绝不写入 SQLite 或 `.git/config`。
</details>

<details>
<summary><b>生成 GitHub Wrapped 时可以隐藏私有仓库吗？</b></summary>

可以。在 Wrapped 轮播界面开启 **`Hide private repos`** 开关后再导出单页、**`2480×5600` 拼贴图**或 **4 张 PNG** 即可。
</details>

<details>
<summary><b>可以完全离线使用吗？</b></summary>

可以。本地 Git 统计、SQLite 缓存以及内置 **Inter 与 JetBrains Mono** 字体均可 100% 离线工作，你也可以在**设置**中关闭在线头像查询。
</details>

---

## 支持项目

**GitCheckCommits** 100% 免费开源。如果它为你节省了时间，欢迎在 **GitHub 点一颗 Star**！也欢迎自愿赞助支持持续开发与跨平台构建：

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

# 生成前端构建所需的 Wails 绑定
wails generate module

go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

wails dev
wails build
# Linux (WebKit2GTK 4.1):
wails build -tags webkit2_41
```
