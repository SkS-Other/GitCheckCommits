# План реализации согласованного бэклога (2026-12-24)

Интеграционная ветка: `dev`. Каждая фича — отдельная ветка от `dev` и merge-коммит в `dev`.
Всего согласовано 72 пункта; отклонённые 34 пункта в план не входят (см. решение от 2026-12-24).
Отметка `[x]` ставится после реализации, проверки тестами/сборкой и мёржа в `dev`.

## Волна 0 — быстрые баги, безопасность, groundwork (38)

- [x] **B5** Единый хелпер `isDark` для всех 6 тем; заменить проверки `theme === "dark"` в графиках, экспорте и UI.
- [x] **F10** Фон PNG-экспорта для светлых/тёмных не-GitHub тем (решается вместе с B5).
- [x] **B3** Применять noise-фильтр в `GetTeamInsights` (churn/hotspots сейчас его игнорируют).
- [x] **B4** Единый резолвер алиасов авторов для дашборда и Team Insights.
- [x] **A3** Debounce текстовых фильтров/поиска автора, отмена in-flight запросов.
- [x] **A4** Убрать дублирующие перезапуски запросов Team Insights и Contributor Drawer.
- [x] **C13** `singleflight` для дедупликации параллельных запросов дашборда на Go.
- [x] **B7** Валидация версии git (≥2.31 для `GIT_CONFIG_*`, ≥2.19 для partial clone `--filter`) с понятной ошибкой.
- [x] **B8** Экспорт CSV: не создавать файл до валидации; commits-CSV одним проходом без N×GetContributorDetail.
- [x] **B9** `SyncRepos` возвращает все ошибки синка, а не только первую.
- [x] **G14** Семафор на одновременные синки (лимит 4).
- [x] **B11** Пометка в UI о merge-коммитах с 0 строк при `excludeMerges=false`.
- [x] **B13** Частичный клон: проверять применение `--filter` (promisor/деревья), при неудаче — полный клон; учитывать `includeStats`.
- [x] **E4** Ограничить `FetchImageDataURL`: allowlist хостов, блокировка приватных IP, проверка редиректов.
- [x] **E5** LRU-кэш изображений вместо произвольного вытеснения.
- [x] **E8** Content-Security-Policy для WebView.
- [x] **E6** Откат при неудачном старте после обновления (trial-маркер без подписи).
- [x] **B6** json-теги у `ActivityDay`, убрать ручную нормализацию PascalCase в `api/client.ts`.
- [x] **B10** Расширить собственный map языков (~150+ расширений), исправить `.env`.
- [x] **G17** Закрыть CVE: `echarts` ≥6.1.0 и `vitest` ≥4.1.11.
- [x] **A14** Tree-shaking ECharts через `echarts/core` (только используемые модули).
- [x] **G21** Субсеттинг шрифтов: latin/latin-ext/cyrillic, только woff2.
- [x] **G20** Обновить Wails v2 до 2.17.4.
- [x] **G2** Кэш Go/npm в CI.
- [x] **G16** Документировать локальную сборку (frontend dist до `go build`).
- [x] **G8** Заполнить `wails.json`: `info`, иконки, метаданные.
- [x] **G13** Логирование через `log/slog` в ротационный файл.
- [x] **D21** Диагностика: лог-файл и кнопка «Export diagnostics».
- [x] **F2** Локализованные даты/числа через `Intl` по `settings.language`.
- [x] **F1** 100% i18n: убрать оставшиеся захардкоженные строки.
- [x] **F3** ICU-плюрализация вместо пар singular/plural.
- [x] **F4** Справка по горячим клавишам (`?`).
- [x] **F6** Скелетоны загрузки при первом расчёте.
- [x] **F7** Пустые состояния с CTA.
- [x] **F8** `prefers-reduced-motion` во всех анимациях (включая ECharts).
- [x] **D12** Тема «System» (следовать `prefers-color-scheme`).
- [x] **D18** «Что нового» после обновления.
- [x] **D13** Сохранение размера/позиции окна и последнего вида.

## Волна 1 — производительность и архитектура (14)

- [x] **A1** Агрегация дашборда в SQL вместо загрузки всех коммитов/файлов в Go — SQL-агрегация по дням/авторам/репам (`QueryDailyAggregate`, `QueryCommitTimeRange`), noise-пути передаются через `json_each`, старая логика не используется.
- [x] **A5** Пул читающих соединений SQLite (WAL; pragma в DSN, FK на каждое соединение).
- [x] **A7** Один проход `git log` (SHA из потока вместо второго `git rev-list`).
- [x] **A15** Прогресс клона/фетча по байтам через потоковый `--progress` stderr.
- [x] **A8** Rename detection: замер и настройка/опция `--no-renames`/`-l0`.
- [x] **A10** Режим `--first-parent` как опция анализа.
- [x] **A11** Кэш запросов (LRU, сброс по событиям изменения данных).
- [x] **A12** `PRAGMA optimize`/`ANALYZE` после синка.
- [x] **C6** Миграции схемы через goose с baseline для существующих БД — `00001_baseline.sql`, legacy-БД помечаются версией 1, далее `provider.Up`.
- [x] **G12** Разбить `app.go` на сервисы; `App` остаётся фасадом с прежними именами методов — вынесено в `app_repos.go`, `app_profiles.go`, `app_analytics.go`, `app_settings.go`, `app_updates.go`, `app_export.go`, `app_media.go`.
- [x] **A2** Материализованный слой `commit_daily` (инкрементальный).
- [x] **A6** Заменить `branch_commits` графом достижимости — замер на 5 249 коммитах: join `branch_commits` 3.0 ms, recursive CTE 2.21 s; внедрение отклонено, оставлена таблица.
- [x] **A13** Прототип виртуализации/лёгких SVG-спарклайнов вместо ECharts-инстансов.
- [x] **C12** Бенчмарки `ncruces/go-sqlite3` против modernc; внедрено: 20k insert 20.7 ms vs 47.8 ms, grouped query 3.77 ms vs 4.89 ms, все Go-тесты проходят.

## Волна 2 — библиотеки, обновления, фичи (17)

- [x] **C1** `go-github/v94` для REST с фасадом, пагинацией и rate limit — REST-профиль/репозитории/события переведены на go-github v94 (фасад `newRESTClient`, `WithURLs`/`WithTransport`, пагинация, обработка rate limit/ошибок, `acceptTransport`).
- [x] **C14** `go-retryablehttp` для GitHub/updater.
- [x] **C15** Парсер Conventional Commits (`leodido/go-conventionalcommits` или эквивалент).
- [x] **C8** i18next/ICU-каркас и ленивые чанки переводов — i18next 27, локали в `i18n/locales/*`, ru/es/zh грузятся отдельными чанками (`ensureLanguage`).
- [x] **C7** Radix Dialog для модальных окон (`Modal.tsx`: focus trap, aria-modal, overlay/Escape; переведены все 11 модалок).
- [x] **F5** Контекстные меню сайдбара.
- [x] **F9** Адаптив под узкие окна.
- [x] **C2** `shurcooL/githubv4` для GraphQL-запросов — GraphQL профиля и годовой активности переведены на githubv4 (query-структуры, транспорт с заголовками/обработкой GraphQL-ошибок, lazy пагинация через REST осталась).
- [x] **C5** `sqlc` для типобезопасных SQL-запросов — `sqlc.yaml`, `internal/store/queries.sql`, сгенерированный пакет `internal/store/sqlcgen`; `GetRepo`/`ListRepos`/`ListRepoGroups` переведены на сгенерированные запросы.
- [x] **C11** Экспорт XLSX через `excelize`.
- [x] **G18** Major-обновления инструментов (vite/vitest/typescript 7/jsdom/plugin-react/jest-dom) по одному.
- [x] **G19** Обновить `html-to-image` 2.x и `lucide-react` 1.x.
- [x] **G5** Playwright E2E с моком `window.go`/`window.runtime`.
- [x] **B2** Часовые пояса авторов (offset из `%ai`, настройка UTC/local).
- [x] **D1** Анализ Conventional Commits и гигиена сообщений.
- [x] **D3** Самодостаточный HTML-отчёт.
- [x] **D4** Rolling bus factor во времени.

## Волна 3 — платформа (3)

- [x] **C9** Линтеры в CI: golangci-lint, govulncheck, ESLint/Biome.
- [x] **G15** Миграция Wails v2 → v3 — main.go переведён на application.New/NewService, App реализует ServiceStartup/ServiceShutdown, диалоги/браузер/события/окно переведены на v3 API, сгенерированы frontend/bindings и подключён @wailsio/runtime, добавлены Taskfile.yml и build/config.yml, обновлены CI/release workflow.
- [x] **D16** Системный трей и фоновая автосинхронизация — SystemTray с меню Open/Sync all/Quit, закрытие окна скрывает в трей, Go-таймер автосинхронизации по auto_sync_interval_min (останов по shutdown, перезапуск при сохранении настроек); тест TestBackgroundAutoSyncLifecycle.

## Проверка перед сдачей

- [x] `go test ./...` — 215 passed в 18 пакетах.
- [x] `npm test` и `npx tsc --noEmit` — 95 passed в 20 файлах, tsc чист.
- [x] `npm run build` и `go build ./...` — успешно, `go vet ./...` чист, `biome lint src` exit 0.
- [x] Ручная/дымовая проверка — Playwright smoke с моками Wails bindings проходит; сборка Wails-бинаря проверена отдельно.

## Итог

Все пункты плана выполнены. Условные A6 и C12 закрыты после замеров: A6 отклонён по результатам бенчмарка, C12 внедрён после подтверждённого выигрыша ncruces/go-sqlite3.
