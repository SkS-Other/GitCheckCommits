# Contributing to GitCheckCommits

Thanks for your interest in contributing to **GitCheckCommits** — a cross-platform desktop analytics app built with **Go**, **Wails v3**, **React 19**, **TypeScript**, and **SQLite** (`ncruces/go-sqlite3`).

For an overview of features, installation, and usage, see [README.md](README.md).

## Local Development Setup

### Prerequisites

- **Go** `1.26+`
- **Node.js** `22+` (with `npm`)
- **Wails CLI v3**:
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
  ```
- **Linux only:** GTK4 and WebKitGTK 6.0 development packages are required for Wails v3 (for example, on Ubuntu 24.04 / Debian: `sudo apt-get install -y libgtk-4-dev libwebkitgtk-6.0-dev pkg-config`).

### Running Locally

```bash
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits

# Install frontend dependencies and build the embedded frontend assets
cd frontend
npm ci
npm run build
cd ..

# Generate Go-to-JS Wails v3 bindings used by the frontend
wails3 generate bindings -ts -i -d frontend/bindings ./...

# Run in Wails v3 dev mode
wails3 dev
```

## Verification Before Opening a PR

Run both backend and frontend checks locally and make sure everything passes:

```bash
wails3 generate bindings -ts -i -d frontend/bindings ./...
go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build
```

On Windows PowerShell 5.1, use `;` instead of `&&`:

```powershell
wails3 generate bindings -ts -i -d frontend/bindings ./...
go test -count=1 ./...
go vet ./...
cd frontend; npm test; npm run build
```

## Commit Style

Use [Conventional Commits](https://www.conventionalcommits.org/) with a clear, imperative summary:

- `feat:` — new feature or user-facing capability
- `fix:` — bug fix
- `docs:` — documentation-only changes
- `refactor:` — code restructuring without behavior changes
- `test:` — adding or updating tests
- `chore:` — tooling, dependencies, CI, or maintenance tasks

Example: `fix: prevent duplicate author aliases on case-insensitive names`

## Pull Request Guidelines

- **Keep PRs small and focused.** One logical change per PR makes review faster and safer.
- **Include tests** for any behavior change, bug fix, or new logic (Go unit tests and/or Vitest tests).
- **Add screenshots for UI changes.** Show before/after when modifying layout, charts, or themes — **never include private repository names, emails, or personal data in screenshots**.
- **Update translations.** If you add or change user-facing UI text, update all supported i18n locales: `en`, `ru`, `es`, and `zh`.
- **Match existing conventions.** Follow the repo's Go formatting (`gofmt`), TypeScript strict checks (`tsc --noEmit`), and component patterns.

## Security & Secrets

- **Never commit** GitHub Personal Access Tokens (PATs), API keys, credentials, `.env` files, or local database dumps.
- When reporting bugs with logs or screenshots, redact any tokens, private repo URLs, local paths with sensitive usernames, and email addresses.
- Please report security vulnerabilities privately rather than in a public issue.
