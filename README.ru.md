<div align="center">

# GitCheckCommits

**Нативная аналитика Git, статистика контрибьюторов и генератор GitHub Wrapped для локальных и удалённых репозиториев**
*Быстрый кроссплатформенный аналог GitHub Insights на вашем компьютере — мультирепо-дашборд, калькулятор Bus Factor, анализ code churn, тепловая карта коммитов GitHub и Wrapped-постеры в ~16.2 МБ (без Electron).*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
[![Total Downloads](https://img.shields.io/github/downloads/krl76/GitCheckCommits/total?label=downloads&color=22c55e)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v3](https://img.shields.io/badge/Wails-v3.2-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_6-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[Скачать](https://github.com/krl76/GitCheckCommits/releases) •
[Скриншоты](#скриншоты) •
[Возможности](#возможности) •
[Почему GitCheckCommits](#почему-gitcheckcommits) •
[Установка](#установка) •
[Руководство](#руководство-пользователя) •
[FAQ](#faq) •
[Поддержать проект](#поддержать-проект) •
[Архитектура](#архитектура) •
[Сборка](#сборка-из-исходников)

**[English](README.md)** • **Русский** • **[Español](README.es.md)** • **[中文](README.zh.md)**

</div>

---

## Обзор

**GitCheckCommits** — лёгкое кроссплатформенное **десктопное приложение на Wails**, созданное для **аналитики Git** и **статистики контрибьюторов**. Это полноценный локальный **аналог GitHub Insights** для *любых* репозиториев: локальных папок на диске (локальная статистика Git), приватных репозиториев GitHub, GitLab, Bitbucket, Gitea или self-hosted серверов — без лимитов API и без отправки исходного кода наружу.

Объединяйте проекты в единый **мультирепо-дашборд**, оценивайте риски команды с помощью **калькулятора Bus Factor** и **метрики code churn**, загружайте годовую **тепловую карту активности GitHub GraphQL** за прошлые годы и создавайте красивые постеры в 4-слайдовом **генераторе GitHub Wrapped**.

Приложение построено на **Go + Wails v3** поверх системного WebView (**WebView2** на Windows, **WebKit** на macOS/Linux) и zero-CGO драйвере **SQLite** (`ncruces/go-sqlite3`). Один бинарник весит всего **~16.2 МБ** (**без Electron**), работает мгновенно, включает встроенные офлайн-шрифты **Inter и JetBrains Mono** и обращается к локальным репозиториям строго в режиме **read-only**.

---

## Скриншоты

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits — мультирепо-дашборд аналитики Git и статистики контрибьюторов с синхронизированным графиком коммитов" />
  </picture>
  <br />
  <em>Мультирепо-дашборд Contributors — синхронизированный график активности, ползунок <code>dataZoom</code>, иконки владельцев и карточки участников (темы GitHub Dark и Light)</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="Панель детализации контрибьютора GitCheckCommits: локальная статистика коммитов, изменения по файлам, директории и языки" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="Менеджер алиасов авторов и .mailmap в GitCheckCommits с автопоиском дубликатов, чипами email и drag-and-drop" />
  <br />
  <em>Детализация по автору (коммиты, файлы, папки и языки) &nbsp;•&nbsp; Объединение алиасов и <code>.mailmap</code></em>
</p>

<p align="center">
  <img src="docs/screenshots/profile-heatmap.png" width="49%" alt="Профиль GitHub в GitCheckCommits с 365-дневным heatmap контрибуций через GraphQL, фильтром по годам, сериями и группами репозиториев" />
  <img src="docs/screenshots/team-insights.png" width="49%" alt="Панель Team Insights в GitCheckCommits: тепловая карта 7x24, Bus Factor, churn ratio, горячие файлы и матрица владения кодом" />
  <br />
  <em>Профиль GitHub и 365-дневный heatmap (с группами репо в сайдбаре) &nbsp;•&nbsp; Team Insights (карта 7×24, Bus Factor, churn, hotspots и владение кодом)</em>
</p>

<p align="center">
  <img src="docs/screenshots/wrapped-poster.png" width="760" alt="Постер GitHub Wrapped 2026 в GitCheckCommits с итогами года, пиковым днём, серией, топ-языками и топ-репозиториями" />
  <br />
  <em>Карусель постеров GitHub Wrapped (4 слайда) — плавные анимации, скрытие приватных репо, экспорт PNG 2x, вертикальный коллаж и выгрузка всех 4 слайдов</em>
</p>

---

## Возможности

### Группы репозиториев, мультирепо-дашборд и Drag & Drop
- Создавайте сворачиваемые **группы / папки** с **`indeterminate`-чекбоксами** для частичного выделения.
- **Автогруппировка по владельцу**, перетаскивание (**drag-and-drop**) для сортировки репозиториев и групп и переноса между папками.
- Поиск и фильтры **`All / Local / Remote / Errors`**, мгновенный переход через **`Ctrl+K` (быстрый переключатель)** и открытие папки на диске через **`OpenRepoLocation`**.
- Сохраняйте наборы проектов как именованные **Workspaces** и анализируйте общую статистику команды на единой временной шкале.

### Team Insights — Bus Factor, Code Churn и Hotspots
- Расчёт **`Bus Factor`** и **дельты тренда к предыдущему периоду**.
- Тепловая карта **День недели × Час (`7×24`)**, **хронотип разработчика** (`owl` / `lark` / `balanced`), а также доля работы в **выходные и поздней ночью (`%`)**.
- **Коэффициент Code Churn**, **средний размер коммита**, **Hotspots** (самые часто изменяемые файлы) и **матрица владения кодом (Code Ownership Matrix)** по директориям.

### Профили GitHub и GitLab, OAuth Device Flow и сравнение
- Вход в один клик через **Sign in with GitHub** и **Sign in with GitLab** (**OAuth Device Flow**, без Client Secret) — токены хранятся строго в **системном keyring ОС**.
- Поддержка **GitHub**, **`gitlab.com`** и **self-hosted GitLab** с **приватными репозиториями/проектами и событиями**, отметка своего профиля (**`ME`**), выбор режима **`Полная статистика` / `Только коммиты`** и автоматическая `oauth2:`-авторизация при клонировании с GitLab.
- **Объединённые профили (`GH+GL`):** склейка GitHub и GitLab в один сводный профиль с общим 365-дневным heatmap, сериями, списком репо, языками за любой период (кастомный **`DateRangePicker`** + клик по языку → список репо) и **единым 4-слайдовым `Wrapped`**.
- **Сравнение 2+ профилей GitHub** лицом к лицу на общем графике наложения.

### 365-дневная тепловая карта GraphQL и полные прошлые годы
- Загрузка полных календарных лет (`2026`, `2025`, `2024`, …) через **`contributionsCollection(from, to)`**.
- Подсчёт **серий коммитов (`current` / `longest`)**, топ репозиториев по коммитам за год, интерактивная панель фильтрации **`Languages`** и **кликабельный график по дням**.

### 4-слайдовая карусель постеров GitHub Wrapped
- Анимированная карусель из 4 слайдов с плавными переходами:
  1. **Overview** — ключевые итоги года, серии и активность.
  2. **Year Rhythm** — полная годовая тепловая карта и столбцы по 12 месяцам.
  3. **Top 10 Projects & Languages** — лучшие репозитории и распределение языков.
  4. **Milestones & YoY Growth** — рекордные дни и динамика год к году.
- Тумблер приватности **`Hide private repos`**, чтобы скрывать названия закрытых проектов перед публикацией.
- Экспорт **отдельного слайда**, **вертикального PNG-коллажа (`2480×5600`)** или **4 отдельных PNG-файлов в папку**.

### Алиасы авторов и `.mailmap`
- Автоматический **поиск дубликатов** по имени и email с подсказками объединения в один клик.
- Удобные **встроенные чипы email**, кнопка **`+ Add email`**, **drag-and-drop** авторов прямо на карточки групп, переименование и **импорт `.mailmap`**.

### Предпросмотр Remote Probe и режим Commits-Only
- **Remote Probe Preview** — проверка доступа и предпросмотр удалённого репозитория до клонирования.
- Опциональная быстрая индексация **только коммитов (commits-only mode)** для моментального получения графиков без подсчёта diff по строкам.

### Динамический фильтр шума (19 пресетов)
- На лету исключает lock-файлы (`package-lock.json`, `go.sum`, `Cargo.lock` и др.), папки сборки (`dist/**`, `vendor/**`, `node_modules/**`), минифицированный и генерируемый код без переиндексации.
- Пользовательские **glob-правила** с предпросмотром исключённого и тумблер **`Hide noise-only commits`**.

### Экспорт, автообновление и фоновая синхронизация
- Экспорт в **CSV** (сводка или журнал коммитов), **JSON**, **Markdown-отчёт** (в буфер обмена) и **2x PNG**.
- **Автообновление через GitHub Releases** с проверкой **SHA-256**.
- Опциональная **фоновая автосинхронизация (`15m` / `30m` / `1h`)** и горячие клавиши: **`Ctrl+K`**, **`Ctrl+R`**, **`Ctrl+,`**.

### 4 языка, 6 тем и редактор своей темы
- Интерфейс на **English**, **Русский**, **Español**, **中文**.
- 6 встроенных тем (**GitHub Dark/Light, Nord, Dracula, Tokyo Night, Solarized Dark**) + **создание своей темы** с живым предпросмотром.
- Встроенные офлайн-шрифты **Inter и JetBrains Mono**.

---

## Почему GitCheckCommits?

| Критерий | GitCheckCommits | Веб GitHub Insights | Electron Git GUI |
| --- | --- | --- | --- |
| **Размер и движок** | **~16.2 МБ**, нативный Wails (**без Electron**) | Только вкладка браузера | 150–400 МБ со встроенным Chromium |
| **Мультирепо-аналитика** | **Да** — группы, Workspaces и общие оси | Только один репозиторий | Ограниченно |
| **Метрики команды** | **Bus Factor, code churn, hotspots, 7×24 карта** | Базовый график коммитов | Редко встроено |
| **Генератор GitHub Wrapped** | **4 слайда + PNG-коллаж `2480×5600`** | Нет | Нет |
| **Локальная статистика и приватность** | **100% локально, read-only, OS keyring** | Облако, лимиты API | Зависит от клиента |
| **Кроссплатформенность** | **Windows, macOS и Linux** | Веб | Windows / macOS / Linux |

---

## Установка

Скачайте готовый бинарник со страницы [**Releases**](https://github.com/krl76/GitCheckCommits/releases):

| Платформа | Файл | Примечание |
| --- | --- | --- |
| **Windows (x64)** | `GitCheckCommits-windows-amd64.exe` | Портативный `.exe` (~16.2 МБ). Использует встроенный Edge WebView2 (Windows 10/11). |
| **macOS (Universal)** | `GitCheckCommits-macos-universal.zip` | Распакуйте и перенесите `GitCheckCommits.app` в `/Applications`. |
| **Linux (x64)** | `GitCheckCommits-linux-amd64.tar.gz` | Распакуйте и запустите `./GitCheckCommits` (нужны GTK3 + WebKit2GTK 4.1). |

> **Требование:** установленный `git` в `PATH` (или укажите путь в **Settings**).

---

## Руководство пользователя

1. **Добавьте репозитории:** нажмите **Local** (строго read-only) или **Remote** (с **Probe Preview**, кэшированием `--bare` и опцией **commits-only**).
2. **Организуйте мультирепо-дашборд:** создавайте группы, автогруппируйте по владельцу, перетаскивайте мышью, фильтруйте **`All / Local / Remote / Errors`** или жмите **`Ctrl+K`**.
3. **Изучите Team Insights:** анализируйте **`Bus Factor`**, **Code Churn**, карту **`7×24`**, **Hotspots** и матрицу владения кодом, а по клику на автора открывайте коммиты, файлы и языки.
4. **Подключите GitHub и создайте Wrapped:** войдите через **Device Flow**, загрузите годовые тепловые карты за прошлые годы, сравните 2+ профилей и экспортируйте 4-слайдовый **Wrapped** (один слайд, коллаж **`2480×5600`** или **4 PNG в папку**) с защитой **`Hide private repos`**.
5. **Наведите порядок в алиасах и шуме:** управляйте чипами email, перетаскивайте авторов в группы, импортируйте `.mailmap` и включайте **19 пресетов фильтра шума**.
6. **Экспортируйте отчёты:** **CSV**, **JSON**, **Markdown-отчёт** (в буфер обмена), **2x PNG**, плюс фоновая синхронизация (`15m`/`30m`/`1h`) и автообновление (`SHA-256`).

---

## FAQ

<details>
<summary><b>Меняет ли приложение мои локальные Git-репозитории?</b></summary>

Нет. К локальным репозиториям выполняются исключительно команды чтения (`git rev-parse`, `git remote get-url`, `git for-each-ref`, `git log --numstat`, `git rev-list`, `git show HEAD:.mailmap`). Удаление записи из списка не трогает папку на диске.
</details>

<details>
<summary><b>Где хранятся токены GitHub Device Flow и PAT?</b></summary>

Исключительно в **системном хранилище секретов ОС** (Windows Credential Manager / macOS Keychain / Linux Secret Service). Токены никогда не записываются в SQLite, `.git/config`, аргументы процессов или логи.
</details>

<details>
<summary><b>Можно ли скрыть приватные репозитории при экспорте GitHub Wrapped?</b></summary>

Да. В окне карусели Wrapped включите тумблер **`Hide private repos`**, и названия закрытых репозиториев будут скрыты при просмотре и экспорте.
</details>

<details>
<summary><b>Работает ли GitCheckCommits полностью офлайн?</b></summary>

Да. Локальная статистика Git, кэш SQLite и встроенные шрифты **Inter и JetBrains Mono** работают на 100% без сети. Онлайн-загрузку аватарок также можно отключить в настройках.
</details>

<details>
<summary><b>Где хранятся кэш SQLite и bare-клоны?</b></summary>

В каталоге пользовательской конфигурации ОС (`os.UserConfigDir()/GitCheckCommits/`):
- **Windows:** `%AppData%\GitCheckCommits\cache.db` и `%AppData%\GitCheckCommits\repos\`
- **macOS:** `~/Library/Application Support/GitCheckCommits/`
- **Linux:** `~/.config/GitCheckCommits/`
</details>

---

## Поддержать проект

**GitCheckCommits** полностью бесплатен и открыт. Если инструмент экономит вам время, **поставьте звезду на GitHub**! Добровольные крипто-донаты также помогают поддерживать разработку и кроссплатформенные сборки:

| Сеть / Актив | Адрес кошелька |
| --- | --- |
| **USDT (TRC-20) / TRX** | `TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2` |
| **TON / USDT (TON)** | `UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde` |

---

## Архитектура

```text
GitCheckCommits/
├── main.go                                 # Точка входа Wails v3 и встраивание frontend/dist
├── app.go                                  # Тонкий слой Wails IPC, системные диалоги и события
├── Taskfile.yml                            # Задачи сборки и генерации биндингов Wails v3
├── build/config.yml                        # Метаданные проекта Wails v3
├── internal/
│   ├── analytics/
│   │   ├── engine.go                       # Бакеты времени, sharedMaxY, мультирепо и drill-down
│   │   ├── insights.go                     # Bus Factor, дельты трендов, карта 7×24, churn, hotspots, ownership
│   │   └── types.go                        # Общие модели аналитики
│   ├── exporter/                           # Генерация CSV, JSON и отчётов
│   ├── filter/                             # Кроссплатформенный doublestar glob-фильтр шума (19 пресетов)
│   ├── gitexec/                            # Безопасный exec.CommandContext, HideWindow, env-авторизация
│   ├── github/
│   │   ├── client.go                       # Клиент GitHub REST и GraphQL (contributionsCollection, профили)
│   │   └── device_flow.go                  # OAuth Device Flow (без Client Secret)
│   ├── gitlog/                             # Потоковый парсер git log --numstat -M (UTF-8, renames, binary)
│   ├── identity/                           # Нормализация email, .mailmap, поиск дубликатов, аватары
│   ├── keyring/                            # Обёртка OS keyring + in-memory store для тестов
│   ├── repo/                               # Менеджер локальных/удалённых репо, probe preview, OpenRepoLocation
│   ├── store/                              # Чистый Go SQLite, миграции, группы и кэш профилей GitHub
│   └── updater/                            # Автообновление GitHub Releases с проверкой SHA-256
├── frontend/src/
│   ├── api/                                # Типизированный IPC-клиент Wails и модели TS
│   ├── i18n/                               # Локализация: English, Русский, Español, 中文
│   ├── store/                              # Zustand-стор с защитой от устаревших ответов
│   ├── utils/
│   │   ├── chartOptions.ts                 # Генераторы опций ECharts (графики, карты, сравнения)
│   │   ├── exportPng.ts                    # Экспорт 2x PNG и вертикального коллажа Wrapped
│   │   ├── format.ts                       # UTC-форматтеры дат и чисел
│   │   └── themes.ts                       # 6 встроенных тем + движок пользовательских тем
│   └── components/
│       ├── charts/                         # Обёртки ECharts (обзор, мини-графики, языки)
│       ├── common/                         # AuthorAvatar и RepoOwnerIcon
│       ├── dashboard/                      # FilterHeader, OverviewCard, ContributorGrid, TeamInsightsPanel
│       ├── drilldown/                      # ContributorDrawer (коммиты, диффы, папки и языки)
│       ├── modals/                         # AddRemote, AddProfile, AliasManager, NoiseFilter, Export,
│       │                                   # QuickSwitcherModal, WrappedModal, SupportModal, Settings
│       ├── profiles/                       # DeviceFlowCard, ProfileView, ProfileCompareView
│       └── sidebar/                        # Группы, drag-and-drop, поиск/фильтры, Workspaces, синхронизация
└── .github/workflows/release.yml           # Кроссплатформенный CI: тесты, сборка и GitHub Release
```

---

## Безопасность и приватность

- **Строго read-only для локальных папок:** рабочие деревья и `.git` пользователя никогда не изменяются.
- **Защита от инъекций команд:** вызовы `git` выполняются через `exec.CommandContext` без shell, с `GIT_TERMINAL_PROMPT=0`, `GCM_INTERACTIVE=never`, скрытыми окнами на Windows и разделителем `--`.
- **Никаких секретов на диске:** токены Device Flow и PAT живут только в OS keyring и маскируются в ошибках.
- **Проверенные обновления:** автообновление проверяет контрольные суммы **SHA-256** перед заменой бинарника.

---

## Сборка из исходников

```bash
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits
# frontend/dist встраивается в Go-бинарник, поэтому соберите его перед go test/go build
cd frontend && npm ci && npm run build && cd ..

# Сгенерировать Wails v3 биндинги для фронтенда
wails3 generate bindings -ts -i -d frontend/bindings ./...

go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

# Продакшен-сборка
wails3 build

# Режим разработки
wails3 dev
```
