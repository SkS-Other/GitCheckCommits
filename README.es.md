<div align="center">

# GitCheckCommits

**Analítica nativa y rápida de colaboradores Git para repositorios locales y remotos**
*GitHub Insights → Contributors en tu escritorio: explora commits, cambios de código, espacios de trabajo multi-repo y detalles por autor en una app nativa de ~16.2 MB (sin Electron).*

[![Build & Release](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml/badge.svg)](https://github.com/krl76/GitCheckCommits/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/krl76/GitCheckCommits?label=download&color=0ea5e9)](https://github.com/krl76/GitCheckCommits/releases)
![Go 1.26.5](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Wails-v2.17-DF0000?logo=go&logoColor=white)
![React + TypeScript + ECharts](https://img.shields.io/badge/React_19-TypeScript_%2B_ECharts_5-61DAFB?logo=react&logoColor=black)
![Platforms](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)

[Descargar](https://github.com/krl76/GitCheckCommits/releases) •
[Capturas](#capturas) •
[Características](#características) •
[Instalación](#instalación) •
[Guía de uso](#guía-de-uso) •
[FAQ](#faq) •
[Apoyar el proyecto](#apoyar-el-proyecto) •
[Compilar desde código fuente](#compilar-desde-código-fuente)

**[English](README.md)** • **[Русский](README.ru.md)** • **Español** • **[中文](README.zh.md)**

</div>

---

## Descripción general

**GitCheckCommits** es una aplicación de escritorio ligera y multiplataforma que lleva la experiencia de **Insights → Contributors** de GitHub a *cualquier* repositorio Git al que tengas acceso: carpetas locales, repositorios privados en GitHub/GitLab/Bitbucket/Gitea o servidores autoalojados, sin límites de API y sin subir tu código a ningún sitio.

Construida con **Go + Wails v2** sobre el WebView nativo del sistema (**WebView2** en Windows, **WebKit** en macOS/Linux) y caché **SQLite** en Go puro (`modernc.org/sqlite`), ocupa apenas **~16.2 MB**, re-filtra al instante y accede a los repositorios locales estrictamente en modo **solo lectura**.

---

## Capturas

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png" />
    <img src="docs/screenshots/dashboard-dark.png" width="880" alt="GitCheckCommits — Panel de analítica de colaboradores Git" />
  </picture>
  <br />
  <em>Panel de colaboradores — línea temporal sincronizada, selector interactivo <code>dataZoom</code>, iconos de propietario y tarjetas clasificadas</em>
</p>

<p align="center">
  <img src="docs/screenshots/drilldown-drawer.png" width="49%" alt="Panel detallado de colaborador con commits, archivos y lenguajes" />
  <img src="docs/screenshots/aliases-modal.png" width="49%" alt="Gestor de alias de autores y .mailmap" />
  <br />
  <em>Detalle del colaborador (commits, archivos, directorios y lenguajes) &nbsp;•&nbsp; Alias de autores y <code>.mailmap</code></em>
</p>

---

## Características

- **Grupos de repositorios y Drag & Drop:** Crea carpetas en la barra lateral, contráelas, selecciona todo un grupo con un clic, reordena repositorios y grupos arrastrándolos y agrupa automáticamente por propietario (`ownerName`).
- **Perfiles de GitHub y comparación:** Agrega perfiles por usuario o URL, marca tu propio perfil (`ME`), visualiza KPIs, actividad reciente, lenguajes, repositorios con botón **`Track`** en un clic y compara **2+ perfiles** lado a lado.
- **Gestión intuitiva de alias y `.mailmap`:** Sugerencias automáticas de duplicados, chips de correo con botón de eliminar, **`+ Add email`** en cada grupo, arrastrar y soltar autores sobre tarjetas de grupo e importación de `.mailmap`.
- **Filtro dinámico de ruido (19 presets):** Excluye lockfiles (`package-lock.json`, `go.sum`, `Cargo.lock`, etc.), `vendor/**`, `dist/**`, `node_modules/**` y archivos minificados/generados al vuelo sin re-indexar.
- **Avatares reales e iconos de propietario:** Resolución automática (ID noreply de GitHub → usuario → Gravatar → iniciales) con modo 100% offline en **Configuración**.
- **Múltiples idiomas y temas personalizados:** Interfaz en **English, Русский, Español, 中文**, 6 temas integrados (**GitHub Dark/Light, Nord, Dracula, Tokyo Night, Solarized Dark**) y un editor de **tema personalizado** con vista previa en vivo.
- **Actualizaciones automáticas (GitHub Releases):** Comprobación silenciosa al iniciar, verificación **SHA-256** con `SHA256SUMS.txt` y actualización integrada en Windows.
- **Exportación completa:** Exporta **CSV** (resumen o commits), **JSON** y capturas **PNG 2x**.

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

1. **Añadir repositorios:** Usa **Local** (solo lectura) o **Remote** (clonado `--bare` gestionado con `fetch` incremental).
2. **Organizar con grupos y Drag & Drop:** Crea carpetas en `REPOSITORIES`, arrastra repositorios entre grupos o reordena los grupos.
3. **Perfiles de GitHub:** Añade usuarios en `PROFILES`, haz clic para ver sus repositorios y actividad, o marca 2+ casillas para compararlos lado a lado.
4. **Alias de autores:** En **Author Aliases**, añade o quita correos de cualquier grupo, arrastra autores no agrupados sobre un perfil o importa `.mailmap`.
5. **Idioma y temas:** En **Settings**, cambia entre English / Русский / Español / 中文, elige un tema integrado o crea tu propia paleta en **Custom**.
6. **Exportar:** Exporta informes en **CSV**, **JSON** o **PNG 2x**.

---

## FAQ

<details>
<summary><b>¿GitCheckCommits modifica mis repositorios locales?</b></summary>

No. Los repositorios locales se leen estrictamente en modo **solo lectura**. Nunca hace `stage`, `commit`, `fetch` ni borra archivos en tus carpetas.
</details>

<details>
<summary><b>¿Cómo se manejan los tokens privados (PAT)?</b></summary>

Los tokens opcionales se almacenan únicamente en el **llavero nativo del SO** (Windows Credential Manager / macOS Keychain / Linux Secret Service) y nunca se escriben en SQLite ni en `.git/config`.
</details>

<details>
<summary><b>¿Funciona sin conexión?</b></summary>

Sí. Los repositorios locales y la caché SQLite funcionan completamente offline. Puedes desactivar también las consultas de avatares en **Configuración**.
</details>

---

## Apoyar el proyecto

**GitCheckCommits** es 100% gratuito y de código abierto. Si te ahorra tiempo, una estrella en GitHub o una donación voluntaria se agradece enormemente:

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

go test -count=1 ./...
go vet ./...
cd frontend && npm test && npm run build && cd ..

wails build
```
