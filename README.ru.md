<div align="center">

# GitCheckCommits

**Быстрая нативная аналитика контрибьюторов Git для локальных и удалённых репозиториев**
*Аналог GitHub Insights → Contributors на вашем компьютере — коммиты, объём правок, мультирепо-пространства и детализация по авторам в компактном приложении ~16.2 МБ (без Electron).*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Wails-v2.17-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_5-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[Скачать](https://github.com/krl76/GitCheckCommits/releases) •
[Скриншоты](#скриншоты) •
[Возможности](#ключевые-возможности) •
[Установка](#установка) •
[Руководство](#руководство-пользователя) •
[FAQ](#faq) •
[Поддержать проект](#поддержать-проект) •
[Архитектура](#архитектура) •
[Безопасность](#безопасность-и-приватность) •
[Сборка из исходников](#сборка-из-исходников) •
**[English](README.md)** • **Русский** • **[Español](README.es.md)** • **[中文](README.zh.md)**

</div>

---

## Обзор

**GitCheckCommits** — лёгкое кроссплатформенное десктопное приложение, которое переносит аналитику **GitHub Insights → Contributors** на *любой* Git-репозиторий, к которому у вас есть доступ: локальные папки, приватные репозитории GitHub, GitLab, Bitbucket, Gitea или self-hosted серверы — без лимитов API и без отправки исходного кода на сторонние сервисы.

Вместо тяжёлых 150+ МБ Electron-сборок приложение построено на **Go + Wails v2** поверх системного WebView (**WebView2** на Windows, **WebKit** на macOS/Linux) и чистом Go-драйвере **SQLite** (`modernc.org/sqlite`). Итог — один бинарник **~16.2 МБ**, мгновенная перефильтрация, плавные графики ECharts и строго read-only доступ к локальным репозиториям.

---

## Скриншоты

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits — дашборд аналитики контрибьюторов Git с интерактивным графиком коммитов и карточками участников" />
  </picture>
  <br />
  <em>Дашборд Contributors — синхронизированный график активности, ползунок <code>dataZoom</code>, иконки организаций и карточки участников (темы GitHub Dark и Light)</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="Панель детализации контрибьютора GitCheckCommits: история коммитов, изменения по файлам, папки и языки" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="Менеджер алиасов авторов и .mailmap в GitCheckCommits с автопоиском дубликатов и переименованием" />
  <br />
  <em>Детализация по автору (коммиты, файлы, папки и языки) &nbsp;•&nbsp; Объединение алиасов и <code>.mailmap</code></em>
</p>

---

### Ключевые возможности

- **Дашборд в стиле GitHub Contributors — с расширениями:** интерактивный график **Commits over time** с нижним ползунком диапазона (`dataZoom`), синхронизированным со всеми карточками участников (`#1`, `#2`, ...) по общей оси X и общей шкале Y (`sharedMaxY`). Переключение метрик **Commits / Additions (`++`) / Deletions (`--`)**, выбор ветки (`Default` / `All` / конкретная) и тумблер исключения merge-коммитов.
- **Локальные и удалённые репозитории:** открывайте локальные папки (строго на чтение) или добавляйте HTTPS/SSH URL. Автоматически работают системный **SSH-агент** и **Git Credential Manager**, а опциональные PAT-токены безопасно хранятся в **системном keyring ОС**.
- **Реальные аватарки авторов и иконки организаций:** каскадный подбор аватаров (GitHub noreply ID → GitHub-логин → Gravatar → цветные инициалы) и автоопределение владельца/организации репозитория (`owner / repo`) для удалённых и локальных репо (с возможностью перевести всё в 100% офлайн в **Settings**).
- **Умное объединение алиасов и `.mailmap`:** автоматический поиск дубликатов, ручное объединение с сохранением реального ника, быстрое переименование групп прямо в списке и импорт `.mailmap` в один клик.
- **Динамический фильтр шума (19 встроенных пресетов):** исключает lock-файлы (`package-lock.json`, `go.sum`, `Cargo.lock` и др.), `vendor/**`, `dist/**`, `node_modules/**`, минифицированный и генерируемый код без переиндексации + свои glob-правила и опция скрытия «шумовых» коммитов.
- **Детализация по автору (Drill-Down) и экспорт:** клик по карточке открывает панель с **Коммитами** (поиск + раскрываемые изменения по файлам), **Топом директорий и файлов** и разбивкой по **Языкам/расширениям**. Экспорт в **CSV**, **JSON** и **2x PNG**.
- **Нативный UX:** темы GitHub Dark и Light, кастомные тонкие скроллбары, скрытые фоновые консоли `git` на Windows (`HideWindow: true`) и полная поддержка кириллицы/UTF-8 в именах файлов (`-c core.quotePath=false`).

---

## Установка

Скачайте готовый бинарник со страницы [**Releases**](https://github.com/krl76/GitCheckCommits/releases):

| Платформа | Файл | Примечание |
| --- | --- | --- |
| **Windows (x64)** | `GitCheckCommits-windows-amd64.exe` | Портативный `.exe` (~16.2 МБ). Использует встроенный Edge WebView2 (Windows 10/11). |
| **macOS (Universal)** | `GitCheckCommits-macos-universal.zip` | Распакуйте и перенесите `GitCheckCommits.app` в `/Applications`. |
| **Linux (x64)** | `GitCheckCommits-linux-amd64.tar.gz` | Распакуйте и запустите `./GitCheckCommits` (нужны GTK3 + WebKit2GTK 4.1). |

> **Требование:** установленный `git` в `PATH` (или укажите путь к `git.exe`/`git` в **Settings**).

---

## Руководство пользователя

1. **Добавьте репозитории**
   - **Local:** нажмите **Local** в боковой панели и выберите папку с репозиторием. Приложение работает с ней строго на чтение и подтягивает иконку владельца/организации из `origin`.
   - **Remote:** нажмите **Remote** и вставьте HTTPS- или SSH-ссылку (`https://...`, `git@host:org/repo.git`, `ssh://git@host/...`). Репозиторий клонируется в локальный `--bare`-кэш с инкрементальным `fetch`, прогресс-баром и кнопкой отмены.
2. **Мультирепо-пространства (Workspaces)**
   - Отметьте галочками сразу несколько репозиториев, чтобы увидеть общую статистику по команде с разбивкой по проектам, и сохраните набор как **Workspace**.
3. **Объединяйте и переименовывайте алиасы**
   - Откройте **Author Aliases**: принимайте подсказки дубликатов, объединяйте несколько email под одним ником, переименовывайте группы (иконка карандаша) или импортируйте `.mailmap`.
4. **Фильтруйте шум и разбирайте детали**
   - Двигайте нижний ползунок на графике **Commits over time**, чтобы мгновенно пересчитать рейтинг и графики за нужный период.
   - Настраивайте правила **Noise filter** с предпросмотром исключённых файлов и строк.
   - Кликните по любой карточке автора, чтобы увидеть его **Коммиты**, **Файлы/папки** и **Языки**.
5. **Экспортируйте отчёты**
   - Нажмите **Export** для сохранения **CSV** (сводка или журнал коммитов), **JSON** (полный отчёт с фильтрами и таймлайнами) или **2x PNG** (график, отдельная карточка или весь дашборд).

---

## FAQ

<details>
<summary><b>Меняет ли приложение мои локальные Git-репозитории?</b></summary>

Нет. К локальным репозиториям выполняются исключительно команды чтения (`git rev-parse`, `git remote get-url`, `git for-each-ref`, `git log --numstat`, `git rev-list`, `git show HEAD:.mailmap`). Удаление локального репо из списка удаляет только запись из `cache.db`, не трогая папку на диске.
</details>

<details>
<summary><b>Как работает авторизация для приватных репозиториев?</b></summary>

Используется ваш системный `git`, поэтому уже настроенные **SSH-ключи** и **Git Credential Manager** работают «из коробки». Опциональный PAT-токен хранится исключительно в **системном хранилище секретов ОС** (Windows Credential Manager / macOS Keychain / Linux Secret Service) и передаётся в `git` только через переменные окружения `GIT_CONFIG_*` — без записи в SQLite, `.git/config`, аргументы процесса или логи.
</details>

<details>
<summary><b>Можно ли работать на 100% офлайн?</b></summary>

Да. Локальные репозитории и уже синхронизированный SQLite-кэш полностью работают без сети. Чтобы отключить и подгрузку аватарок с GitHub/Gravatar, снимите галочку **Enable online Gravatar / GitHub avatar lookup** в **Settings**.
</details>

<details>
<summary><b>Где хранятся кэш SQLite и bare-клоны?</b></summary>

В каталоге пользовательской конфигурации ОС (`os.UserConfigDir()/GitCheckCommits/`):
- **Windows:** `%AppData%\GitCheckCommits\cache.db` и `%AppData%\GitCheckCommits\repos\`
- **macOS:** `~/Library/Application Support/GitCheckCommits/`
- **Linux:** `~/.config/GitCheckCommits/`
</details>

<details>
<summary><b>Почему бинарник весит ~16 МБ, а не 150+ МБ?</b></summary>

Приложение построено на **Wails v2** (бэкенд на Go + нативный WebView ОС) и не тащит за собой встроенный браузер Chromium и Node.js, как это делает Electron.
</details>

---

## Поддержать проект

**GitCheckCommits** полностью бесплатен и открыт. Если инструмент экономит вам время при анализе коммитов и вы хотите поддержать дальнейшую разработку и кроссплатформенные сборки, буду искренне рад добровольной поддержке:

| Сеть / Актив | Адрес кошелька |
| --- | --- |
| **USDT (TRC-20) / TRX** | `TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2` |
| **TON / USDT (TON)** | `UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde` |

Любая звезда на GitHub, баг-репорт, pull request или донат помогают проекту развиваться!

---

## Стек и производительность

| Слой | Технология | Примечание |
| --- | --- | --- |
| **Десктоп-контейнер** | Wails v2 (`v2.17.1`) | Нативный WebView ОС (WebView2 / WebKit) — без встроенного Chromium |
| **Бэкенд** | Go (`1.26.5`) | Потоковый парсер `git log`, инкрементальный sync, обработка force-push, аналитика и экспорт |
| **Кэш-хранилище** | SQLite (`modernc.org/sqlite`) | Чистый Go-драйвер SQLite (без CGO), режим WAL, мгновенная перефильтрация |
| **Секреты** | `go-keyring` | Системный Credential Manager / Keychain / Secret Service |
| **Фронтенд** | React 19, TypeScript, Zustand, Tailwind CSS v4 | Строгая типизация, защита от гонок запросов, темы Dark/Light, кастомные скроллбары |
| **Графики** | Apache ECharts 5 + `html-to-image` | Синхронизированный ползунок диапазона, общие оси карточек, экспорт 2x PNG |

---

## Архитектура

```text
GitCheckCommits/
├── main.go                       # Точка входа Wails v2 и встраивание frontend/dist
├── app.go                        # Тонкий слой Wails IPC, системные диалоги и события
├── wails.json                    # Конфигурация Wails
├── internal/
│   ├── analytics/                # Бакеты времени, sharedMaxY, мультирепо и drill-down
│   ├── exporter/                 # Генерация CSV (сводка/коммиты) и JSON
│   ├── filter/                   # Кроссплатформенный doublestar glob-фильтр шума
│   ├── gitexec/                  # Безопасный exec.CommandContext, HideWindow, env-авторизация
│   ├── gitlog/                   # Потоковый парсер git log --numstat -M (UTF-8, renames, binary)
│   ├── identity/                 # Нормализация email, .mailmap, поиск дубликатов, каскад аватаров
│   ├── keyring/                  # Обёртка OS keyring + in-memory store для тестов
│   ├── repo/                     # Менеджер локальных/удалённых репо, bare-кэш, owner-иконки, sync
│   └── store/                    # Чистый Go SQLite, миграции, батч-запись и запросы
├── frontend/src/
│   ├── api/                      # Типизированный IPC-клиент Wails и модели TS
│   ├── store/                    # Zustand-стор с защитой от устаревших ответов
│   ├── utils/                    # UTC-форматтеры дат/чисел и генераторы опций ECharts
│   └── components/
│       ├── common/               # AuthorAvatar (каскад) и RepoOwnerIcon
│       ├── sidebar/              # Список репо, Workspaces, прогресс sync и ввод PAT
│       ├── dashboard/            # Панель фильтров, обзорный график и сетка карточек
│       ├── charts/               # Обёртки ECharts (обзор, мини-графики, языки)
│       ├── drilldown/            # Выдвижная панель автора (коммиты, файлы/папки, языки)
│       └── modals/               # Remote URL, алиасы (merge/rename/.mailmap), шум, экспорт, настройки
└── .github/workflows/release.yml # Кроссплатформенный CI: тесты, сборка и публикация GitHub Release
```

---

## Безопасность и приватность

- **Строго read-only для локальных папок:** рабочие деревья и `.git` пользователя никогда не изменяются.
- **Защита от инъекций команд:** каждый вызов `git` идёт через `exec.CommandContext(ctx, gitBin, args...)` без shell, с `GIT_TERMINAL_PROMPT=0`, `GCM_INTERACTIVE=never`, скрытым окном на Windows и разделителем `--`.
- **Никаких секретов на диске:** PAT-токены хранятся только в системном keyring (`GitCheckCommits` / `repo:<id>`), передаются через переменные окружения `GIT_CONFIG_*` (не в `argv` и не в `.git/config`) и маскируются в ошибках. `SanitizeURL` очищает креды из HTTP/HTTPS URL, сохраняя `git@` в `ssh://`.

---

## Сборка из исходников

### Требования
- **Go** `1.26.5+` (см. [`go.mod`](go.mod))
- **Node.js** `22+` и `npm`
- **Git** в `PATH`
- **Wails CLI v2:**
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- **Только для Linux (Ubuntu 24.04 / Debian):**
  ```bash
  sudo apt-get update && sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev
  ```

### Команды сборки и тестов

```bash
# Клонирование и установка зависимостей фронтенда
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits
cd frontend && npm ci && cd ..

# Полный прогон тестов
go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

# Запуск в режиме разработки (hot reload)
wails dev

# Сборка production-бинарника (Windows / macOS)
wails build

# Сборка production-бинарника (Linux с WebKit2GTK 4.1)
wails build -tags webkit2_41
```
