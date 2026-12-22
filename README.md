<div align="center">

# GitCheckCommits

**Fast, Native Git Contributor Analytics for Local & Remote Repositories**
*GitHub Insights → Contributors on your desktop — explore commits, code churn, multi-repo workspaces, and author drill-downs in a ~16.2 MB native app (zero Electron).*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Wails-v2.17-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_5-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[Download](https://github.com/krl76/GitCheckCommits/releases) •
[Screenshots](#screenshots) •
[Highlights](#highlights) •
[Installation](#installation) •
[Usage Guide](#usage-guide) •
[FAQ](#faq) •
[Support the Project](#support-the-project) •
[Architecture](#architecture) •
[Security & Privacy](#security--privacy) •
[Build from Source](#building-from-source) •
**English** • **[Русский](README.ru.md)** • **[Español](README.es.md)** • **[中文](README.zh.md)**

</div>

---

## Overview

**GitCheckCommits** is a lightweight, cross-platform desktop application that brings GitHub's **Insights → Contributors** experience to *any* Git repository you have access to — local folders, private GitHub/GitLab/Bitbucket/Gitea repositories, or self-hosted servers — without API rate limits and without uploading your code anywhere.

Unlike heavy 150+ MB Electron wrappers, GitCheckCommits is built with **Go + Wails v2** on top of the OS native WebView (**WebView2** on Windows, **WebKit** on macOS/Linux) and a pure-Go **SQLite** cache (`modernc.org/sqlite`), resulting in a single **~16.2 MB** binary with instant re-filtering, smooth interactive ECharts timelines, and strictly read-only access to local repos.

---

## Screenshots

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits — Git Contributors Analytics Dashboard with interactive commit timeline and ranked contributor cards" />
  </picture>
  <br />
  <em>Contributors Dashboard — synchronized weekly commit timeline, interactive <code>dataZoom</code> brush, repo owner icons, and ranked cards (GitHub Dark &amp; Light themes)</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="GitCheckCommits Contributor Drill-Down Drawer showing commit history, expandable per-file diffs, directories, and languages" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="GitCheckCommits Author Aliases and .mailmap manager with automatic duplicate suggestions and inline rename" />
  <br />
  <em>Contributor Drill-Down (commits, per-file diffs, directories &amp; languages) &nbsp;•&nbsp; Author Aliases &amp; <code>.mailmap</code> manager</em>
</p>

---

### Highlights

- **GitHub Contributors Parity — Extended:** Interactive **Commits over time** bar chart with a bottom `dataZoom` brush slider synchronized across every ranked contributor card (`#1`, `#2`, ...) on shared X and Y axes (`sharedMaxY`), plus **Commits / Additions (`++`) / Deletions (`--`)**, **Branch selector** (`Default` / `All` / specific), and **Exclude merge commits** toggle.
- **Universal Local & Remote Access:** Open any local Git folder (strictly read-only) or paste an HTTPS/SSH remote URL. Uses your existing **SSH agent** / **Git Credential Manager** automatically, or stores optional PATs securely in the **OS keyring**.
- **Real Author Avatars & Repo Owner Icons:** Automatically resolves user avatars (GitHub noreply ID → GitHub handle → Gravatar → colored initials) and detects repository organization/user icons (`owner / repo`) for both remote and local repositories (with an offline toggle in **Settings**).
- **Smart Author Alias Merging & `.mailmap`:** Detects likely duplicate authors across emails, merges them with clean display names (plus inline rename & one-click `.mailmap` import), and aggregates unified profiles across multiple repositories.
- **Dynamic Noise Filter (19 Built-In Presets):** Strips lockfiles (`package-lock.json`, `go.sum`, `Cargo.lock`, etc.), `vendor/**`, `dist/**`, `node_modules/**`, and minified/generated code on the fly without re-indexing — plus custom glob rules and a **Hide noise-only commits** toggle.
- **Deep Contributor Drill-Down & Exports:** Click any contributor card to inspect their **Commits** (debounced search + expandable per-file diffs), **Top Directories & Files**, and **Languages** breakdown — or export **CSV**, **JSON**, and **2x PNG** snapshots.
- **Native Desktop Polish:** GitHub Dark & Light themes with custom thin scrollbars, hidden Windows subprocess consoles (`HideWindow: true`), and full UTF-8/Cyrillic filename support (`-c core.quotePath=false`).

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

1. **Add Repositories**
   - **Local:** Click **Local** in the sidebar and choose any Git working tree. GitCheckCommits accesses it strictly read-only and auto-detects its GitHub owner/org icon from `origin`.
   - **Remote:** Click **Remote** and paste an HTTPS or SSH URL (`https://...`, `git@host:org/repo.git`, `ssh://git@host/...`). Remote repos are cloned as managed `--bare` caches with incremental `fetch` and live progress + cancellation.
2. **Multi-Repo Workspaces**
   - Check multiple repositories in the sidebar to view unified team analytics with per-repo breakdowns, and save combinations as named **Workspaces**.
3. **Merge & Rename Author Aliases**
   - Open **Author Aliases** to accept duplicate suggestions in one click, manually merge 2+ identities, rename existing groups inline, or import `.mailmap` rules.
4. **Filter Noise & Inspect Details**
   - Drag the bottom brush slider on **Commits over time** to zoom into any date window.
   - Toggle **Noise filter** or customize glob patterns (with live excluded files/lines preview).
   - Click any contributor card to open the drill-down drawer (**Commits**, **Files & Directories**, **Languages**).
5. **Export Reports**
   - Click **Export** for **CSV** (contributors summary or full commit log), **JSON** (complete report with filters & timelines), or **2x PNG** (overview chart, single contributor card, or full dashboard).

---

## FAQ

<details>
<summary><b>Does GitCheckCommits modify my local Git repositories?</b></summary>

No. Local repositories are opened strictly **read-only** (`git rev-parse`, `git remote get-url`, `git for-each-ref`, `git log --numstat`, `git rev-list`, `git show HEAD:.mailmap`). It never stages, commits, fetches, or deletes files in your local folders. Removing a local repo from the sidebar only removes its metadata from `cache.db`.
</details>

<details>
<summary><b>How does authentication work for private repositories?</b></summary>

GitCheckCommits invokes your system `git` binary, so existing **SSH keys / SSH agent** and **Git Credential Manager** work automatically. If you prefer a Personal Access Token (PAT) for HTTPS, it is stored exclusively in your **OS native keyring** (Windows Credential Manager / macOS Keychain / Linux Secret Service) and injected per command via Git 2.31+ `GIT_CONFIG_*` environment variables — never written to SQLite, `.git/config`, command arguments, or logs.
</details>

<details>
<summary><b>Can I run GitCheckCommits 100% offline?</b></summary>

Yes. Local repos and already-synced remote caches work completely offline from SQLite. To disable GitHub/Gravatar avatar requests as well, open **Settings** and uncheck **Enable online Gravatar / GitHub avatar lookup**.
</details>

<details>
<summary><b>Where are the SQLite cache and bare clones stored?</b></summary>

Under your OS user config directory (`os.UserConfigDir()/GitCheckCommits/`):
- **Windows:** `%AppData%\GitCheckCommits\cache.db` and `%AppData%\GitCheckCommits\repos\`
- **macOS:** `~/Library/Application Support/GitCheckCommits/`
- **Linux:** `~/.config/GitCheckCommits/`
</details>

<details>
<summary><b>Why is the Windows binary ~16 MB instead of 150+ MB?</b></summary>

GitCheckCommits uses **Wails v2** (Go backend + native OS WebView2/WebKit) instead of bundling an entire Chromium browser and Node.js runtime like Electron.
</details>

---

## Support the Project

**GitCheckCommits** is 100% free and open-source. If this tool saves you time inspecting repository activity and you'd like to support ongoing development, cross-platform builds, and future features, voluntary crypto donations are warmly appreciated:

| Network / Asset | Wallet Address |
| --- | --- |
| **USDT (TRC-20) / TRX** | `TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2` |
| **TON / USDT (TON)** | `UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde` |

Every star, bug report, pull request, or donation helps keep this project alive and improving!

---

## Tech Stack & Performance

| Layer | Technology | Notes |
| --- | --- | --- |
| **Desktop Container** | Wails v2 (`v2.17.1`) | Native OS WebView (WebView2 / WebKit) — zero bundled Chromium |
| **Backend** | Go (`1.26.5`) | Streaming `git log` parser, incremental sync, force-push recovery, analytics & exporter |
| **Cache Storage** | SQLite (`modernc.org/sqlite`) | Pure-Go SQLite driver (zero CGO), WAL mode, dynamic re-filtering in milliseconds |
| **Secret Storage** | `go-keyring` | Native OS Credential Manager / Keychain / Secret Service |
| **Frontend** | React 19, TypeScript, Zustand, Tailwind CSS v4 | Strict typing, stale-request guards, GitHub Dark/Light themes, custom scrollbars |
| **Visualization** | Apache ECharts 5 + `html-to-image` | Synchronized brush timelines, shared-scale mini-charts, 2x PNG capture |

---

## Architecture

```text
GitCheckCommits/
├── main.go                       # Wails v2 bootstrap & embedded frontend/dist assets
├── app.go                        # Thin Wails IPC layer, native dialogs & event emission
├── wails.json                    # Wails project configuration
├── internal/
│   ├── analytics/                # Time bucketing, sharedMaxY, multi-repo & drill-down engine
│   ├── exporter/                 # CSV (summary & commits) and JSON report writers
│   ├── filter/                   # Cross-platform doublestar glob noise matcher
│   ├── gitexec/                  # Safe exec.CommandContext runner, HideWindow, env-only auth
│   ├── gitlog/                   # Streaming git log --numstat -M parser (UTF-8, renames, binary)
│   ├── identity/                 # Email normalization, .mailmap parser, duplicate detection, avatar waterfall
│   ├── keyring/                  # OS keyring wrapper + in-memory test double
│   ├── repo/                     # Local/remote manager, bare cache, owner detection, incremental sync
│   └── store/                    # Pure-Go SQLite schema, migrations, batch writes & queries
├── frontend/src/
│   ├── api/                      # Typed Wails IPC client & TypeScript models
│   ├── store/                    # Zustand store with monotonic request-ID race guards
│   ├── utils/                    # UTC date/number formatters & ECharts option builders
│   └── components/
│       ├── common/               # AuthorAvatar cascade & RepoOwnerIcon
│       ├── sidebar/              # Multi-repo selector, workspaces, sync progress & inline PAT input
│       ├── dashboard/            # Filter header, overview brush card & contributor cards grid
│       ├── charts/               # ECharts wrappers (overview, mini-charts, languages)
│       ├── drilldown/            # Contributor detail drawer (commits, files/dirs, languages)
│       └── modals/               # Add remote, aliases (merge/rename/.mailmap), noise, export & settings
└── .github/workflows/release.yml # Cross-platform CI test, build & GitHub Release workflow
```

---

## Security & Privacy

- **Strictly read-only local access:** Never modifies user repositories or working trees.
- **Command-injection safe:** All `git` invocations use `exec.CommandContext(ctx, gitBin, args...)` (never shell interpolation), enforce `GIT_TERMINAL_PROMPT=0` and `GCM_INTERACTIVE=never`, hide console windows on Windows, and delimit revisions/paths with `--`.
- **Zero-disk PAT handling:** Optional PATs live exclusively in the OS keyring (`GitCheckCommits` / `repo:<id>`), are passed via `GIT_CONFIG_*` environment variables (never in `argv` or `.git/config`), and are redacted from error output. `SanitizeURL` strips HTTP/HTTPS userinfo while preserving `ssh://git@...` usernames.

---

## Building from Source

### Prerequisites
- **Go** `1.26.5+` (see [`go.mod`](go.mod))
- **Node.js** `22+` and `npm`
- **Git** on `PATH`
- **Wails CLI v2:**
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- **Linux only (Ubuntu 24.04 / Debian):**
  ```bash
  sudo apt-get update && sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev
  ```

### Build & Test Commands

```bash
# Clone & install frontend deps
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits
cd frontend && npm ci && cd ..

# Run all backend & frontend tests
go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

# Run in hot-reload dev mode
wails dev

# Build production binary (Windows / macOS)
wails build

# Build production binary (Linux with WebKit2GTK 4.1)
wails build -tags webkit2_41
```
