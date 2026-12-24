<div align="center">

# GitCheckCommits

**Native Git Analytics, Contributor Statistics & GitHub Wrapped Generator for Local and Remote Repositories**
*A fast, cross-platform GitHub Insights alternative on your desktop — multi-repo dashboard, bus factor calculator, code churn metrics, GitHub profile heatmaps, and Wrapped poster generator in ~16.2 MB (no Electron).*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
[![Total Downloads](https://img.shields.io/github/downloads/krl76/GitCheckCommits/total?label=downloads&color=22c55e)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v3](https://img.shields.io/badge/Wails-v3.2-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_6-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[Download](https://github.com/krl76/GitCheckCommits/releases) •
[Screenshots](#screenshots) •
[Features](#features) •
[Why GitCheckCommits](#why-gitcheckcommits) •
[Installation](#installation) •
[Usage Guide](#usage-guide) •
[FAQ](#faq) •
[Support the Project](#support-the-project) •
[Architecture](#architecture) •
[Build from Source](#building-from-source)

**English** • **[Русский](README.ru.md)** • **[Español](README.es.md)** • **[中文](README.zh.md)**

</div>

---

## Overview

**GitCheckCommits** is a fast, open-source, cross-platform **Wails desktop app** for **Git analytics** and **Git contributor statistics**. It works as a local-first **GitHub Insights alternative** for *any* repository you can access — local Git stats from folders on disk, private GitHub/GitLab/Bitbucket/Gitea repositories, or self-hosted servers — with zero API rate limits on Git history and without uploading your source code anywhere.

Combine repositories into a unified **multi-repo dashboard**, measure team health with a built-in **bus factor calculator** and **code churn** ratio, inspect 365-day **GitHub GraphQL contribution heatmaps** across full past years, and export shareable posters with the 4-slide **GitHub Wrapped generator**.

Built with **Go + Wails v3** over the OS native WebView (**WebView2** on Windows, **WebKit** on macOS/Linux) and a zero-CGO **SQLite** cache (`ncruces/go-sqlite3`), GitCheckCommits ships as a single **~16.2 MB** binary with **no Electron**, instant re-filtering, smooth ECharts visualizations, bundled offline **Inter & JetBrains Mono** fonts, and strictly read-only access to local repositories.

---

## Screenshots

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits multi-repo git analytics dashboard with synchronized commit timeline, git contributor statistics, and ranked author cards in dark and light themes" />
  </picture>
  <br />
  <em>Multi-Repo Contributors Dashboard — synchronized commit timeline, interactive <code>dataZoom</code> brush, repo owner icons, and ranked cards (GitHub Dark &amp; Light themes)</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="GitCheckCommits local git stats contributor drill-down drawer displaying commit history, per-file diffs, directories, and programming languages" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="GitCheckCommits author alias manager and .mailmap importer with duplicate detection, email chips, and drag-and-drop grouping" />
  <br />
  <em>Contributor Drill-Down (commits, per-file diffs, directories &amp; languages) &nbsp;•&nbsp; Author Aliases &amp; <code>.mailmap</code> manager</em>
</p>

<p align="center">
  <img src="docs/screenshots/profile-heatmap.png" width="49%" alt="GitCheckCommits GitHub profile view with 365-day GraphQL contribution heatmap, year filter, streaks, and sidebar repository groups" />
  <img src="docs/screenshots/team-insights.png" width="49%" alt="GitCheckCommits Team Insights analytics showing 7x24 commit heatmap, Bus Factor, code churn ratio, hotspots, and directory ownership matrix" />
  <br />
  <em>GitHub Profile &amp; 365-day contribution heatmap (with sidebar repo groups) &nbsp;•&nbsp; Team Insights (7×24 heatmap, Bus Factor, churn, hotspots &amp; ownership)</em>
</p>

<p align="center">
  <img src="docs/screenshots/wrapped-poster.png" width="760" alt="GitCheckCommits GitHub Wrapped 2026 shareable year-in-review poster with contributions, peak day, streak, top languages, and top repositories" />
  <br />
  <em>GitHub Wrapped 4-slide poster carousel — animated transitions, privacy toggle to hide private repos, 2x PNG slide, vertical collage &amp; 4-PNG folder export</em>
</p>

---

## Features

### Repository Groups, Multi-Repo Dashboard & Drag-and-Drop
- Organize repositories into collapsible **groups / folders** with `indeterminate` parent checkboxes for partial selection.
- **Auto-group by owner**, drag-and-drop to reorder repos and groups, and move repos across folders effortlessly.
- Filter the sidebar with live search and **`All / Local / Remote / Errors`** tabs, jump anywhere with the **`Ctrl+K` quick switcher**, and open folders on disk via **`OpenRepoLocation`**.
- Save multi-repo combinations as named **Workspaces** and inspect unified contributor analytics on a single shared-axis timeline.

### Team Insights — Bus Factor Calculator, Code Churn & Hotspots
- **Bus Factor** metric and **period trend delta** comparing current activity against the previous window.
- **Weekday × Hour (`7×24`) heatmap**, developer **chronotype** (`owl` / `lark` / `balanced`), plus **weekend & late-night `%`** indicators.
- **Code Churn Ratio**, **average commit size**, **Hotspots** (most frequently modified files), and a **Code Ownership Matrix** by directory.

### GitHub & GitLab Profiles, OAuth Device Flow & Side-by-Side Comparison
- One-click **Sign in with GitHub** & **Sign in with GitLab** (**OAuth Device Flow**, no Client Secret required) — tokens are stored strictly in the **OS keyring**.
- Supports **GitHub**, **`gitlab.com`**, and **self-hosted GitLab** URLs with full **private repos/projects & events**, mark your own profile as **`ME`**, and track any repo in one click (`Full stats` or `Commits only`, with automatic `oauth2:` HTTPS cloning for GitLab).
- **Unified Profiles (`GH+GL`):** combine GitHub and GitLab accounts into a single profile with merged 365-day heatmaps, streaks, repos, commit-weighted **period languages** (custom **`DateRangePicker`** + clickable language → repo breakdown), and a **combined 4-slide `Wrapped`**.
- **Compare 2+ GitHub profiles side-by-side** on an interactive overlay chart.

### 365-Day GraphQL Contribution Heatmap & Full Past Years
- Load complete past calendar years (`2026`, `2025`, `2024`, …) via **`contributionsCollection(from, to)`**.
- Track **`current` and `longest` streaks**, **top repositories by commits per year**, an interactive **`Languages` filter bar**, and a **clickable daily activity chart**.

### 4-Slide GitHub Wrapped Generator & Poster Carousel
- Turn any profile year into an animated 4-slide poster carousel:
  1. **Overview** — headline commit stats, streaks, and total activity.
  2. **Year Rhythm** — full-year contribution heatmap paired with 12-month bar breakdown.
  3. **Top 10 Projects & Languages** — ranked repos and dominant stack distribution.
  4. **Milestones & YoY Growth** — peak days and year-over-year comparison.
- Toggle **`Hide private repos`** before sharing to keep confidential repository names off exported graphics.
- Export as a **single slide**, a **vertical PNG collage (`2480×5600`)**, or **4 separate PNGs to a folder**.

### Author Aliases & `.mailmap` Manager
- Automatic **duplicate detection** across names and emails with one-click merge suggestions.
- Clean **inline email chips**, **`+ Add email`** inside any group, **drag-and-drop** ungrouped authors onto existing groups, inline **rename**, and **`.mailmap` import**.

### Remote Probe Preview & Commits-Only Mode
- Run a **Remote Probe Preview** to verify authentication and inspect remote branches/metadata *before* cloning.
- Enable optional fast **commits-only indexing** when you want rapid commit counts and timelines without full line-level diffs.

### Dynamic Noise Filter (19 Built-In Presets)
- Strip lockfiles (`package-lock.json`, `go.sum`, `Cargo.lock`, etc.), build directories (`dist/**`, `vendor/**`, `node_modules/**`), and generated/minified code on the fly without re-indexing.
- Add **custom glob rules** with a live excluded files/lines preview and toggle **`Hide noise-only commits`**.

### Exports, Auto-Update & Background Sync
- Export reports as **CSV** (summary or full commit log), **JSON**, **Markdown Report** (copy to clipboard), and **2x PNG** snapshots.
- Built-in **GitHub Releases Auto-Update** with **SHA-256** checksum verification (`SHA256SUMS.txt`).
- Optional **Background Auto-Sync** (`15m` / `30m` / `1h`) plus keyboard shortcuts: **`Ctrl+K`** (quick switcher), **`Ctrl+R`** (refresh/sync), and **`Ctrl+,`** (settings).

### 4 Languages, 6 Built-In Themes & Custom Theme Creator
- Full UI localization in **English**, **Русский**, **Español**, and **中文**.
- 6 built-in themes (**GitHub Dark, GitHub Light, Nord, Dracula, Tokyo Night, Solarized Dark**) plus a **Custom Theme** creator with live preview.
- Bundled offline **Inter & JetBrains Mono** fonts for crisp typography without internet access.

---

## Why GitCheckCommits?

| Capability | GitCheckCommits | Web GitHub Insights | Electron Git GUIs |
| --- | --- | --- | --- |
| **App size & runtime** | **~16.2 MB** native Wails desktop app (**no Electron**) | Browser tab only | 150–400 MB bundled Chromium |
| **Multi-repo analytics** | **Yes** — groups, Workspaces & shared axes | Single repository only | Limited / per-tab |
| **Team health metrics** | **Bus factor, code churn, hotspots, 7×24 heatmap** | Basic commit graph | Rarely built in |
| **GitHub Wrapped generator** | **4-slide carousel + `2480×5600` PNG collage** | None | None |
| **Local Git stats & privacy** | **100% local, read-only, OS keyring auth** | Cloud-only, rate-limited | Varies |
| **Cross-platform** | **Windows, macOS & Linux** | Web | Windows / macOS / Linux |

---

## Installation

Download the latest prebuilt binary from the [**Releases**](https://github.com/krl76/GitCheckCommits/releases) page:

| Platform | Asset | Notes |
| --- | --- | --- |
| **Windows (x64)** | `GitCheckCommits-windows-amd64.exe` | Portable single executable (~16.2 MB). Uses built-in Edge WebView2 on Windows 10/11. |
| **macOS (Universal)** | `GitCheckCommits-macos-universal.zip` | Unzip and drag `GitCheckCommits.app` to `/Applications`. |
| **Linux (x64)** | `GitCheckCommits-linux-amd64.tar.gz` | Extract and run `./GitCheckCommits` (requires GTK3 + WebKit2GTK 4.1). |

> **Requirement:** `git` installed and available in `PATH` (or configure a custom binary path in **Settings**).

---

## Usage Guide

1. **Add Local or Remote Repositories**
   - Click **Local** to index any Git folder strictly read-only, or click **Remote** to probe access, preview the repo, and clone it into a managed `--bare` cache (with optional **commits-only** fast mode).
2. **Organize Your Multi-Repo Dashboard**
   - Group repos into collapsible folders, auto-group by owner, drag-and-drop to reorder, filter by **`All / Local / Remote / Errors`**, or press **`Ctrl+K`** to jump immediately.
3. **Explore Team Insights & Author Drill-Downs**
   - Drag the bottom `dataZoom` slider to inspect any time window, review **Bus Factor**, **Code Churn**, **Hotspots**, and **Ownership Matrix**, or click any contributor card for commits, diffs, directories, and languages.
4. **Connect GitHub Profiles & Generate Wrapped Posters**
   - Use **Sign in with GitHub (Device Flow)** to load private repos, full past-year **365-day GraphQL heatmaps**, and streaks. Mark your profile as **`ME`**, select 2+ profiles to **compare side-by-side**, or open **Wrapped** to export a single slide, a **`2480×5600` PNG collage**, or **4 separate PNGs**.
5. **Clean Up Aliases & Noise**
   - Merge duplicate authors with inline email chips, `+ Add email`, drag-and-drop, or `.mailmap` import, and enable the **19-preset Noise Filter** to exclude generated files and lockfiles.
6. **Export & Stay Updated**
   - Save **CSV**, **JSON**, **Markdown Report** (clipboard), or **2x PNG** snapshots, and enable **Background Auto-Sync** (`15m`/`30m`/`1h`) and **GitHub Releases Auto-Update** (`SHA-256` verified) in **Settings** (`Ctrl+,`).

---

## FAQ

<details>
<summary><b>Does GitCheckCommits modify my local Git repositories?</b></summary>

No. Local repositories are opened strictly **read-only** (`git rev-parse`, `git remote get-url`, `git for-each-ref`, `git log --numstat`, `git rev-list`, `git show HEAD:.mailmap`). It never stages, commits, fetches, or deletes files in your working folders.
</details>

<details>
<summary><b>How are GitHub Device Flow tokens and private PATs stored?</b></summary>

Both the **OAuth Device Flow** token (no Client Secret required) and optional per-repo PATs are stored exclusively in your **OS native keyring** (Windows Credential Manager / macOS Keychain / Linux Secret Service). Git credentials are injected per command via Git 2.31+ `GIT_CONFIG_*` environment variables and are never written to SQLite, `.git/config`, command arguments, or logs.
</details>

<details>
<summary><b>Can I hide private repositories in GitHub Wrapped exports?</b></summary>

Yes. Enable the **`Hide private repos`** privacy toggle inside the 4-slide Wrapped modal before exporting a single slide, the **`2480×5600` vertical PNG collage**, or the **4 separate PNGs**.
</details>

<details>
<summary><b>How does the Bus Factor calculator and Code Churn Ratio work?</b></summary>

**Team Insights** calculates the **Bus Factor** from the minimum number of active contributors responsible for the bulk of recent repository output, compares activity against the previous period for trend deltas, and computes **Code Churn Ratio**, average commit size, **Hotspots**, and a directory-level **Code Ownership Matrix** from your filtered commit data.
</details>

<details>
<summary><b>Can I use GitCheckCommits completely offline?</b></summary>

Yes. Local Git stats, already-synced remote caches, SQLite filtering, and bundled **Inter & JetBrains Mono** fonts work 100% offline. You can also disable online GitHub/Gravatar avatar lookups in **Settings**.
</details>

<details>
<summary><b>Where are the SQLite cache and bare clones stored?</b></summary>

Under your OS user config directory (`os.UserConfigDir()/GitCheckCommits/`):
- **Windows:** `%AppData%\GitCheckCommits\cache.db` and `%AppData%\GitCheckCommits\repos\`
- **macOS:** `~/Library/Application Support/GitCheckCommits/`
- **Linux:** `~/.config/GitCheckCommits/`
</details>

---

## Support the Project

**GitCheckCommits** is 100% free and open-source. If it saves you time analyzing commits or generating Wrapped recaps, please **star the repository on GitHub**! Voluntary crypto donations are also warmly appreciated to support ongoing development and cross-platform releases:

| Network / Asset | Wallet Address |
| --- | --- |
| **USDT (TRC-20) / TRX** | `TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2` |
| **TON / USDT (TON)** | `UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde` |

---

## Tech Stack

| Layer | Technology | Notes |
| --- | --- | --- |
| **Desktop Container** | Wails v3 (`v3.2.0`) | Native OS WebView (WebView2 / WebKit) + System Tray — no Electron |
| **Backend** | Go (`1.26.5`) | Streaming `git log` parser, GitHub REST/GraphQL (`go-github` / `githubv4`), insights & updater |
| **Cache Storage** | SQLite (`ncruces/go-sqlite3`) | Zero-CGO SQLite driver (WASM), goose migrations, sqlc queries, WAL mode |
| **Secret Storage** | `go-keyring` | OS Credential Manager / Keychain / Secret Service |
| **Frontend** | React 19, TypeScript, Zustand, Tailwind CSS v4 | 4-language lazy i18next, 6 built-in + System + custom themes, Radix Dialog, bundled Inter & JetBrains Mono fonts |
| **Visualization** | Apache ECharts 6 + `html-to-image` | Synchronized brush timelines, 7×24 heatmaps, 2x PNG & `2480×5600` Wrapped collage |

---

## Architecture

```text
GitCheckCommits/
├── main.go                                 # Wails v3 bootstrap & embedded frontend/dist assets
├── app.go                                  # Thin Wails IPC layer, native dialogs & event emission
├── Taskfile.yml                            # Wails v3 build & binding generation tasks
├── build/config.yml                        # Wails v3 project metadata
├── internal/
│   ├── analytics/
│   │   ├── engine.go                       # Time bucketing, sharedMaxY, multi-repo & drill-down engine
│   │   ├── insights.go                     # Bus Factor, trend deltas, 7×24 heatmap, churn, hotspots & ownership
│   │   └── types.go                        # Shared analytics models
│   ├── exporter/                           # CSV, JSON, and report writers
│   ├── filter/                             # Cross-platform doublestar glob noise matcher (19 presets)
│   ├── gitexec/                            # Safe exec.CommandContext runner, HideWindow, env-only auth
│   ├── github/
│   │   ├── client.go                       # GitHub REST & GraphQL client (contributionsCollection, profiles)
│   │   └── device_flow.go                  # OAuth Device Flow authentication (no Client Secret)
│   ├── gitlog/                             # Streaming git log --numstat -M parser (UTF-8, renames, binary)
│   ├── identity/                           # Email normalization, .mailmap parser, duplicate detection, avatars
│   ├── keyring/                            # OS keyring wrapper + in-memory test double
│   ├── repo/                               # Local/remote manager, probe preview, bare cache, OpenRepoLocation
│   ├── store/                              # Pure-Go SQLite schema, migrations, groups & GitHub profile cache
│   └── updater/                            # GitHub Releases auto-update with SHA-256 verification
├── frontend/src/
│   ├── api/                                # Typed Wails IPC client & TypeScript models
│   ├── i18n/                               # English, Русский, Español, 中文 translations
│   ├── store/                              # Zustand store with monotonic request-ID race guards
│   ├── utils/
│   │   ├── chartOptions.ts                 # ECharts builders (timelines, heatmaps, comparisons)
│   │   ├── exportPng.ts                    # 2x PNG & Wrapped vertical collage exporter
│   │   ├── format.ts                       # UTC date/number formatters
│   │   └── themes.ts                       # 6 built-in themes + custom theme engine
│   └── components/
│       ├── charts/                         # Overview, mini-chart & language ECharts wrappers
│       ├── common/                         # AuthorAvatar cascade & RepoOwnerIcon
│       ├── dashboard/                      # FilterHeader, OverviewCard, ContributorGrid & TeamInsightsPanel
│       ├── drilldown/                      # ContributorDrawer (commits, diffs, dirs & languages)
│       ├── modals/                         # AddRemote, AddProfile, AliasManager, NoiseFilter, Export,
│       │                                   # QuickSwitcherModal, WrappedModal, SupportModal & Settings
│       ├── profiles/                       # DeviceFlowCard, ProfileView & ProfileCompareView
│       └── sidebar/                        # Groups, drag-and-drop, search filters, workspaces & sync status
└── .github/workflows/release.yml           # Cross-platform CI test, build & GitHub Release workflow
```

---

## Security & Privacy

- **Strictly read-only local access:** Never modifies user repositories or working trees.
- **Command-injection safe:** All `git` invocations use `exec.CommandContext(ctx, gitBin, args...)` without shell interpolation, enforce `GIT_TERMINAL_PROMPT=0` and `GCM_INTERACTIVE=never`, hide console windows on Windows, and delimit revisions/paths with `--`.
- **Zero-disk secrets:** OAuth Device Flow tokens and optional PATs live exclusively in the OS keyring, are passed via `GIT_CONFIG_*` environment variables when invoking `git`, and are redacted from error output.
- **Verified updates:** Auto-updates from GitHub Releases verify **SHA-256** checksums before replacing binaries.

---

## Building from Source

### Prerequisites
- **Go** `1.26.5+` (see [`go.mod`](go.mod))
- **Node.js** `22+` and `npm`
- **Git** on `PATH`
- **Wails CLI v3:**
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
  ```
- **Linux only (Ubuntu 24.04 / Debian):**
  ```bash
  sudo apt-get update && sudo apt-get install -y libgtk-4-dev libwebkitgtk-6.0-dev pkg-config
  ```

### Build & Test Commands

```bash
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits
# frontend/dist is embedded into the Go binary, so build it before go test/go build
cd frontend && npm ci && npm run build && cd ..

# Generate Wails v3 Go-to-JS bindings required by the frontend build
wails3 generate bindings -ts -i -d frontend/bindings ./...

# Run all backend & frontend tests
go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

# Production build
wails3 build

# Development mode
wails3 dev
```
