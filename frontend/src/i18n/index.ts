import { useAppStore } from "../store/useAppStore";

export type Language = "en" | "ru" | "es" | "zh";

export const LANGUAGE_OPTIONS: { code: Language; label: string }[] = [
  { code: "en", label: "English" },
  { code: "ru", label: "Русский" },
  { code: "es", label: "Español" },
  { code: "zh", label: "中文" },
];

const en = {
  // Sidebar
  local: "+ Local",
  remote: "+ Remote",
  workspaces: "Workspaces",
  repositories: "Repositories",
  ungrouped: "Ungrouped",
  profiles: "Profiles",
  sync: "Sync",
  authorAliases: "Author Aliases",
  noiseFilter: "Noise Filter",
  settings: "Settings",
  supportStar: "Support & Star",
  newGroup: "New group",
  autoGroup: "Auto-group by owner",
  addProfile: "Add profile",
  compare: "Compare",
  myProfile: "My profile",
  me: "Me",

  // Settings
  settingsTitle: "Settings",
  theme: "Theme",
  customTheme: "Custom theme",
  resetToDark: "Reset to GitHub Dark",
  language: "Language",
  avatarsOnline: "Fetch online avatars (Gravatar / GitHub)",
  gitBinaryPath: "Custom git binary path (leave empty for PATH)",
  autoCheckUpdates: "Check for updates automatically",
  checkForUpdates: "Check for updates",
  checking: "Checking…",
  upToDate: "Up to date",
  updates: "Updates",
  save: "Save",
  cancel: "Cancel",

  // Support Modal
  supportTitle: "Support GitCheckCommits",
  supportDesc: "If this tool saves you time, consider starring the repository or supporting development.",
  starOnGitHub: "Star on GitHub",
  donateHint: "Optional crypto donation",
  copyAddress: "Copy address",
  copied: "Copied",
  close: "Close",

  // Update Banner
  updateAvailable: "New version",
  releaseNotes: "Release notes",
  updateAndRestart: "Update & Restart",
  updating: "Updating…",

  // Empty state
  emptySubtitle:
    "Add a local Git folder or paste a remote Git URL (GitHub, GitLab, Bitbucket, Gitea, self-hosted) in the sidebar to explore contributor statistics, timelines, and file-level activity.",
};

export type TranslationKey = keyof typeof en;

const ru: Record<TranslationKey, string> = {
  // Sidebar
  local: "+ Локальный",
  remote: "+ Удалённый",
  workspaces: "Рабочие пространства",
  repositories: "Репозитории",
  ungrouped: "Без группы",
  profiles: "Профили",
  sync: "Синхронизация",
  authorAliases: "Алиасы авторов",
  noiseFilter: "Фильтр шума",
  settings: "Настройки",
  supportStar: "Поддержать",
  newGroup: "Новая группа",
  autoGroup: "Группировать по владельцу",
  addProfile: "Добавить профиль",
  compare: "Сравнить",
  myProfile: "Мой профиль",
  me: "Я",

  // Settings
  settingsTitle: "Настройки",
  theme: "Тема",
  customTheme: "Своя тема",
  resetToDark: "Сбросить к GitHub Dark",
  language: "Язык",
  avatarsOnline: "Загружать аватары онлайн (Gravatar / GitHub)",
  gitBinaryPath: "Путь к Git (необязательно)",
  autoCheckUpdates: "Проверять обновления автоматически",
  checkForUpdates: "Проверить обновления",
  checking: "Проверка…",
  upToDate: "Актуальная версия",
  updates: "Обновления",
  save: "Сохранить",
  cancel: "Отмена",

  // Support Modal
  supportTitle: "Поддержать GitCheckCommits",
  supportDesc: "Если инструмент экономит вам время, поставьте звезду репозиторию или поддержите разработку.",
  starOnGitHub: "Звезда на GitHub",
  donateHint: "Необязательный крипто-донат",
  copyAddress: "Копировать адрес",
  copied: "Скопировано",
  close: "Закрыть",

  // Update Banner
  updateAvailable: "Доступно обновление",
  releaseNotes: "Примечания к релизу",
  updateAndRestart: "Обновить и перезапустить",
  updating: "Обновление…",

  // Empty state
  emptySubtitle: "Добавьте локальный или удалённый Git-репозиторий для анализа активности авторов, изменений кода и истории коммитов.",
};

const es: Record<TranslationKey, string> = {
  // Sidebar
  local: "+ Local",
  remote: "+ Remoto",
  workspaces: "Espacios",
  repositories: "Repositorios",
  ungrouped: "Sin grupo",
  profiles: "Perfiles",
  sync: "Sincronizar",
  authorAliases: "Alias de autores",
  noiseFilter: "Filtro de ruido",
  settings: "Configuración",
  supportStar: "Apoyar y estrella",
  newGroup: "Nuevo grupo",
  autoGroup: "Agrupar por propietario",
  addProfile: "Agregar perfil",
  compare: "Comparar",
  myProfile: "Mi perfil",
  me: "Yo",

  // Settings
  settingsTitle: "Configuración",
  theme: "Tema",
  customTheme: "Tema personalizado",
  resetToDark: "Restablecer a GitHub Dark",
  language: "Idioma",
  avatarsOnline: "Obtener avatares en línea (Gravatar / GitHub)",
  gitBinaryPath: "Ruta del binario de Git (opcional)",
  autoCheckUpdates: "Buscar actualizaciones automáticamente",
  checkForUpdates: "Buscar actualizaciones",
  checking: "Comprobando…",
  upToDate: "Actualizado",
  updates: "Actualizaciones",
  save: "Guardar",
  cancel: "Cancelar",

  // Support Modal
  supportTitle: "Apoyar a GitCheckCommits",
  supportDesc: "Si esta herramienta te ahorra tiempo, considera darle una estrella al repositorio o apoyar el desarrollo.",
  starOnGitHub: "Estrella en GitHub",
  donateHint: "Donación cripto opcional",
  copyAddress: "Copiar dirección",
  copied: "Copiado",
  close: "Cerrar",

  // Update Banner
  updateAvailable: "Actualización disponible",
  releaseNotes: "Notas de la versión",
  updateAndRestart: "Actualizar y reiniciar",
  updating: "Actualizando…",

  // Empty state
  emptySubtitle: "Agrega un repositorio Git local o remoto para inspeccionar la actividad de colaboradores, cambios de código e historial de commits.",
};

const zh: Record<TranslationKey, string> = {
  // Sidebar
  local: "+ 本地",
  remote: "+ 远程",
  workspaces: "工作区",
  repositories: "仓库",
  ungrouped: "未分组",
  profiles: "个人资料",
  sync: "同步",
  authorAliases: "作者别名",
  noiseFilter: "噪声过滤",
  settings: "设置",
  supportStar: "支持与加星",
  newGroup: "新建分组",
  autoGroup: "按所有者自动分组",
  addProfile: "添加资料",
  compare: "对比",
  myProfile: "我的资料",
  me: "我",

  // Settings
  settingsTitle: "设置",
  theme: "主题",
  customTheme: "自定义主题",
  resetToDark: "重置为 GitHub Dark",
  language: "语言",
  avatarsOnline: "在线获取头像 (Gravatar / GitHub)",
  gitBinaryPath: "Git 可执行文件路径（可选）",
  autoCheckUpdates: "自动检查更新",
  checkForUpdates: "检查更新",
  checking: "检查中…",
  upToDate: "已是最新版本",
  updates: "更新",
  save: "保存",
  cancel: "取消",

  // Support Modal
  supportTitle: "支持 GitCheckCommits",
  supportDesc: "如果这个工具为您节省了时间，欢迎为仓库点星或支持项目开发。",
  starOnGitHub: "在 GitHub 上加星",
  donateHint: "可选加密货币捐赠",
  copyAddress: "复制地址",
  copied: "已复制",
  close: "关闭",

  // Update Banner
  updateAvailable: "发现新版本",
  releaseNotes: "发布说明",
  updateAndRestart: "更新并重启",
  updating: "更新中…",

  // Empty state
  emptySubtitle: "添加本地或远程 Git 仓库以查看贡献者活跃度、代码变更和提交历史。",
};

const TRANSLATIONS: Record<Language, Record<TranslationKey, string>> = {
  en,
  ru,
  es,
  zh,
};

export function translate(lang: string | undefined, key: TranslationKey): string {
  const dict = (lang && lang in TRANSLATIONS ? TRANSLATIONS[lang as Language] : undefined) ?? TRANSLATIONS.en;
  return dict[key] ?? TRANSLATIONS.en[key];
}

export function useT() {
  const lang = useAppStore((s) => s.settings.language);
  return (key: TranslationKey) => translate(lang, key);
}
