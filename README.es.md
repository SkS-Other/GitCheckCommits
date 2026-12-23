<div align="center">

# GitCheckCommits

**Analítica Git Nativa, Estadísticas de Colaboradores y Generador de GitHub Wrapped para Repositorios Locales y Remotos**
*Una alternativa rápida y multiplataforma a GitHub Insights en tu escritorio: panel multi-repo, calculadora de Bus Factor, code churn, mapa de calor de GitHub y pósters Wrapped en ~16.2 MB (sin Electron).*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
[![Total Downloads](https://img.shields.io/github/downloads/krl76/GitCheckCommits/total?label=downloads&color=22c55e)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Wails-v2.17-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_5-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[Descargar](https://github.com/krl76/GitCheckCommits/releases) •
[Capturas](#capturas) •
[Características](#características) •
[Por qué GitCheckCommits](#por-qué-gitcheckcommits) •
[Instalación](#instalación) •
[Guía de uso](#guía-de-uso) •
[FAQ](#faq) •
[Apoyar el proyecto](#apoyar-el-proyecto) •
[Compilar](#compilar-desde-código-fuente)

**[English](README.md)** • **[Русский](README.ru.md)** • **Español** • **[中文](README.zh.md)**

</div>

---

## Descripción general

**GitCheckCommits** es una **aplicación de escritorio Wails** ligera y multiplataforma para **analítica Git** y **estadísticas de colaboradores**. Funciona como una **alternativa local a GitHub Insights** para *cualquier* repositorio: estadísticas Git locales en carpetas del disco, repositorios privados en GitHub/GitLab/Bitbucket/Gitea o servidores autoalojados, sin límites de API y sin subir tu código a la nube.

Construida con **Go + Wails v2** sobre el WebView nativo (**WebView2** en Windows, **WebKit** en macOS/Linux) y caché **SQLite** en Go puro (`modernc.org/sqlite`), ocupa apenas **~16.2 MB** (**sin Electron**), incluye las fuentes offline **Inter y JetBrains Mono** y accede a los repositorios locales estrictamente en modo **solo lectura**.

---

## Capturas

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits panel multi-repo de analítica Git y estadísticas de colaboradores con línea temporal sincronizada" />
  </picture>
  <br />
  <em>Panel multi-repo de colaboradores — línea temporal sincronizada, selector interactivo <code>dataZoom</code>, iconos de propietario y tarjetas clasificadas (temas GitHub Dark y Light)</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="Panel detallado de colaborador en GitCheckCommits con estadísticas locales de Git, commits, archivos y lenguajes" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="Gestor de alias de autores y .mailmap en GitCheckCommits con detección de duplicados, chips de correo y arrastrar y soltar" />
  <br />
  <em>Detalle del colaborador (commits, archivos, directorios y lenguajes) &nbsp;•&nbsp; Alias de autores y <code>.mailmap</code></em>
</p>

<p align="center">
  <img src="docs/screenshots/profile-heatmap.png" width="49%" alt="Vista de perfil de GitHub en GitCheckCommits con mapa de calor de 365 días por GraphQL, filtro por año, rachas y grupos de repositorios" />
  <img src="docs/screenshots/team-insights.png" width="49%" alt="Panel Team Insights de GitCheckCommits con mapa de calor 7x24, Bus Factor, code churn, hotspots y matriz de propiedad de código" />
  <br />
  <em>Perfil de GitHub y mapa de calor de 365 días &nbsp;•&nbsp; Team Insights (mapa 7×24, Bus Factor, churn, hotspots y propiedad)</em>
</p>

<p align="center">
  <img src="docs/screenshots/wrapped-poster.png" width="760" alt="Póster GitHub Wrapped 2026 generado por GitCheckCommits con contribuciones, día pico, racha, lenguajes y repositorios principales" />
  <br />
  <em>Carrusel GitHub Wrapped de 4 diapositivas — animaciones fluidas, ocultar repos privados, PNG 2x, collage vertical y exportación de 4 PNG</em>
</p>

---

## Características

- **Grupos de repositorios y Drag & Drop:** Carpetas plegables con casillas de grupo **`indeterminate`**, autoagrupación por propietario, reordenación de repos y grupos mediante arrastrar y soltar, búsqueda y filtros **`All / Local / Remote / Errors`**, selector rápido **`Ctrl+K`** y apertura directa con **`OpenRepoLocation`**.
- **Team Insights — Bus Factor y Code Churn:** Calculadora de **`Bus Factor`**, delta de tendencia por periodo, mapa de calor **Día × Hora (`7×24`)**, cronotipo (`owl` / `lark` / `balanced`), `%` de fin de semana y noche, **Code Churn Ratio**, tamaño medio de commit, **Hotspots** y **matriz de propiedad del código** por directorio.
- **Perfiles de GitHub y GitLab, OAuth Device Flow y comparación:** Inicio de sesión en un clic con **Sign in with GitHub** y **Sign in with GitLab** (**OAuth Device Flow**, sin Client Secret; tokens guardados estrictamente en el **llavero del SO**), soporte para **`gitlab.com` y GitLab autoalojado**, repositorios/proyectos privados y eventos, marca de perfil propio (**`ME`**), selector **`Full stats` / `Commits only`** al pulsar **`Track`**, **comparación de 2+ perfiles lado a lado** y **Perfiles unificados (`GH+GL`)** con **`DateRangePicker`**, desglose por lenguaje y **`Wrapped`** combinado.
- **Mapa de calor GraphQL de 365 días y años anteriores:** Carga años completos (`2026`, `2025`, `2024`, …) mediante **`contributionsCollection(from, to)`**, rachas (`current` / `longest`), repositorios principales por año, barra interactiva de **`Languages`** y gráfico diario clicable.
- **Carrusel de pósters GitHub Wrapped (4 diapositivas):** Overview, Year Rhythm (mapa anual + 12 meses), Top 10 Projects & Languages, Milestones & YoY Growth — transiciones animadas, interruptor **`Hide private repos`**, exportación de diapositiva individual, **collage PNG vertical (`2480×5600`)** o **4 PNGs separados en una carpeta**.
- **Alias de autores y `.mailmap`:** Chips de correo en línea, **`+ Add email`**, arrastrar y soltar autores sobre grupos, renombrado en línea, detección automática de duplicados e importación de `.mailmap`.
- **Vista previa Remote Probe y modo Commits-Only:** Comprueba el acceso y previsualiza repositorios remotos antes de clonar, con indexación rápida opcional solo de commits.
- **Filtro dinámico de ruido (19 presets):** Excluye lockfiles, carpetas de build y código generado/minificado al vuelo + reglas glob personalizadas y **`Hide noise-only commits`**.
- **Exportación, actualización automática y sincronización:** **CSV**, **JSON**, **informe Markdown** (copiar al portapapeles), **PNG 2x**, **autoactualización desde GitHub Releases** con verificación **SHA-256**, sincronización automática opcional en segundo plano (`15m`/`30m`/`1h`) y atajos `Ctrl+K`, `Ctrl+R`, `Ctrl+,`.
- **4 idiomas y temas personalizados:** **English**, **Русский**, **Español**, **中文**; 6 temas integrados (**GitHub Dark/Light, Nord, Dracula, Tokyo Night, Solarized Dark**) + creador de **tema personalizado** con vista previa en vivo y fuentes **Inter y JetBrains Mono** integradas offline.

---

## Por qué GitCheckCommits?

| Característica | GitCheckCommits | GitHub Insights Web | Clientes Git Electron |
| --- | --- | --- | --- |
| **Tamaño** | **~16.2 MB**, Wails nativo (**sin Electron**) | Solo navegador | 150–400 MB con Chromium |
| **Panel multi-repo** | **Sí** — grupos y Workspaces | Solo un repositorio | Limitado |
| **Métricas de equipo** | **Bus Factor, code churn, hotspots, 7×24** | Gráfica básica | Raro |
| **Generador GitHub Wrapped** | **4 diapositivas + collage `2480×5600`** | No | No |
| **Privacidad local** | **100% local, solo lectura, llavero del SO** | En la nube | Variable |
| **Multiplataforma** | **Windows, macOS y Linux** | Web | Windows / macOS / Linux |

---

## Instalación

Descarga el binario más reciente desde [**Releases**](https://github.com/krl76/GitCheckCommits/releases):

| Plataforma | Archivo | Notas |
| --- | --- | --- |
| **Windows (x64)** | `GitCheckCommits-windows-amd64.exe` | Ejecutable portátil (~16.2 MB). Usa Edge WebView2 en Windows 10/11. |
| **macOS (Universal)** | `GitCheckCommits-macos-universal.zip` | Descomprime y arrastra `GitCheckCommits.app` a `/Applications`. |
| **Linux (x64)** | `GitCheckCommits-linux-amd64.tar.gz` | Extrae y ejecuta `./GitCheckCommits` (requiere GTK3 + WebKit2GTK 4.1). |

> **Requisito:** Tener `git` instalado en `PATH` (o indicar una ruta personalizada en **Configuración**).

---

## Guía de uso

1. **Añadir repositorios:** Usa **Local** (solo lectura) o **Remote** (con **Probe Preview**, caché `--bare` y modo opcional **commits-only**).
2. **Organizar el panel multi-repo:** Crea carpetas plegables, autoagrupa por propietario, ordena arrastrando, filtra por **`All / Local / Remote / Errors`** o pulsa **`Ctrl+K`**.
3. **Analizar Team Insights:** Consulta **`Bus Factor`**, **Code Churn**, el mapa **`7×24`**, **Hotspots** y la matriz de propiedad por directorio.
4. **Perfiles de GitHub y Wrapped:** Inicia sesión con **Device Flow**, carga años anteriores completos, compara **2+ perfiles** y exporta el carrusel de 4 diapositivas **Wrapped** (individual, collage **`2480×5600`** o **4 PNGs**) con la opción **`Hide private repos`**.
5. **Alias y ruido:** Gestiona chips de correo, arrastra autores sobre grupos, importa `.mailmap` y activa el filtro de ruido con **19 presets**.
6. **Exportar y actualizar:** Exporta **CSV**, **JSON**, **Markdown** (portapapeles) o **PNG 2x**, y activa la sincronización en segundo plano (`15m`/`30m`/`1h`) y actualizaciones verificadas con **SHA-256**.

---

## FAQ

<details>
<summary><b>¿GitCheckCommits modifica mis repositorios locales?</b></summary>

No. Los repositorios locales se leen estrictamente en modo **solo lectura**. Nunca hace `stage`, `commit`, `fetch` ni borra archivos en tus carpetas.
</details>

<details>
<summary><b>¿Dónde se guardan los tokens de GitHub Device Flow y PAT?</b></summary>

Exclusivamente en el **llavero nativo del SO** (Windows Credential Manager / macOS Keychain / Linux Secret Service). Nunca se escriben en SQLite ni en `.git/config`.
</details>

<details>
<summary><b>¿Puedo ocultar repositorios privados en GitHub Wrapped?</b></summary>

Sí. Activa el interruptor **`Hide private repos`** antes de exportar una diapositiva, el collage vertical **`2480×5600`** o los **4 PNGs separados**.
</details>

<details>
<summary><b>¿Funciona sin conexión?</b></summary>

Sí. Las estadísticas Git locales, la caché SQLite y las fuentes **Inter y JetBrains Mono** funcionan 100% offline. También puedes desactivar los avatares en línea en **Configuración**.
</details>

---

## Apoyar el proyecto

**GitCheckCommits** es 100% gratuito y de código abierto. Si te resulta útil, **deja una estrella en GitHub**. Las donaciones voluntarias también ayudan a mantener el proyecto y las compilaciones multiplataforma:

| Red / Activo | Dirección |
| --- | --- |
| **USDT (TRC-20) / TRX** | `TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2` |
| **TON / USDT (TON)** | `UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde` |

---

## Compilar desde código fuente

```bash
git clone https://github.com/krl76/GitCheckCommits.git
cd GitCheckCommits
cd frontend && npm ci && cd ..

# Generar bindings de Wails requeridos por el frontend
wails generate module

go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

wails dev
wails build
# Linux (WebKit2GTK 4.1):
wails build -tags webkit2_41
```
