import { useCallback, useEffect, useState } from "react";
import { Monitor, RotateCcw, X } from "lucide-react";
import { api } from "../../api/client";
import { LANGUAGE_OPTIONS, useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import {
  DEFAULT_CUSTOM_THEME,
  THEME_PRESETS,
  parseCustomTheme,
  type CustomThemeColors,
} from "../../utils/themes";
import { UpdateProgressBar } from "../common/UpdateProgressBar";
import { useEscapeKey } from "./useEscapeKey";

const CUSTOM_COLOR_FIELDS: { key: keyof CustomThemeColors; labelKey: "colorCanvas" | "colorSurface" | "colorElevated" | "colorBorder" | "colorText" | "colorMuted" | "colorAccent" | "colorAdditions" | "colorDeletions" }[] = [
  { key: "bgCanvas", labelKey: "colorCanvas" },
  { key: "bgSurface", labelKey: "colorSurface" },
  { key: "bgElevated", labelKey: "colorElevated" },
  { key: "borderDefault", labelKey: "colorBorder" },
  { key: "textPrimary", labelKey: "colorText" },
  { key: "textMuted", labelKey: "colorMuted" },
  { key: "accentBar", labelKey: "colorAccent" },
  { key: "statAdd", labelKey: "colorAdditions" },
  { key: "statDel", labelKey: "colorDeletions" },
];

export function SettingsModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const t = useT();
  const {
    settings,
    appVersion,
    updateInfo,
    updateProgress,
    checkingUpdate,
    installingUpdate,
    checkForUpdate,
    installUpdate,
    applyTheme,
    setToast,
  } = useAppStore();

  const [theme, setTheme] = useState(settings.theme);
  const [customColors, setCustomColors] = useState<CustomThemeColors>(() =>
    parseCustomTheme(settings.customTheme)
  );
  const [language, setLanguage] = useState(settings.language || "en");
  const [avatarsOnline, setAvatarsOnline] = useState(settings.avatarsOnlineEnabled);
  const [gitBin, setGitBin] = useState(settings.gitBinaryPath);
  const [autoCheckUpdates, setAutoCheckUpdates] = useState(settings.autoCheckUpdates !== false);
  const [autoSyncIntervalMin, setAutoSyncIntervalMin] = useState(settings.autoSyncIntervalMin ?? 0);
  const [detectRenames, setDetectRenames] = useState(settings.detectRenames !== false);
  const [timezoneMode, setTimezoneMode] = useState<"utc" | "author">(settings.timezoneMode === "author" ? "author" : "utc");
  const [diagBusy, setDiagBusy] = useState(false);

  const handleCancel = useCallback(() => {
    applyTheme(settings.theme, settings.customTheme);
    onClose();
  }, [applyTheme, onClose, settings.customTheme, settings.theme]);

  useEscapeKey(open, handleCancel);

  useEffect(() => {
    if (open) {
      setTheme(settings.theme);
      setCustomColors(parseCustomTheme(settings.customTheme));
      setLanguage(settings.language || "en");
      setAvatarsOnline(settings.avatarsOnlineEnabled);
      setGitBin(settings.gitBinaryPath);
      setAutoCheckUpdates(settings.autoCheckUpdates !== false);
      setAutoSyncIntervalMin(settings.autoSyncIntervalMin ?? 0);
      setDetectRenames(settings.detectRenames !== false);
      setTimezoneMode(settings.timezoneMode === "author" ? "author" : "utc");
    }
  }, [open, settings]);

  if (!open) return null;

  const formattedVersion =
    appVersion === "dev" ? "dev" : appVersion.startsWith("v") ? appVersion : `v${appVersion}`;

  const handleSelectTheme = (id: string) => {
    setTheme(id);
    const serialized = id === "custom" ? JSON.stringify(customColors) : settings.customTheme;
    applyTheme(id, serialized);
  };

  const handleCustomColorChange = (key: keyof CustomThemeColors, value: string) => {
    const nextColors: CustomThemeColors = { ...customColors, [key]: value };
    setCustomColors(nextColors);
    applyTheme("custom", JSON.stringify(nextColors));
  };

  const handleResetCustom = () => {
    const resetColors: CustomThemeColors = { ...DEFAULT_CUSTOM_THEME };
    setCustomColors(resetColors);
    applyTheme("custom", JSON.stringify(resetColors));
  };

  const handleExportDiagnostics = async () => {
    setDiagBusy(true);
    try {
      const path = await api.exportDiagnostics();
      if (path) setToast(`${t("savedTo")} ${path}`);
    } catch (err) {
      setToast(String(err));
    } finally {
      setDiagBusy(false);
    }
  };

  const handleSave = async () => {
    const next = {
      theme,
      avatarsOnlineEnabled: avatarsOnline,
      gitBinaryPath: gitBin.trim(),
      autoCheckUpdates,
      language,
      customTheme: theme === "custom" ? JSON.stringify(customColors) : settings.customTheme ?? "",
      autoSyncIntervalMin,
      detectRenames,
      timezoneMode,
    };
    try {
      await api.saveSettings(next);
      useAppStore.setState({ settings: next });
      applyTheme(next.theme, next.customTheme);
      const gitStatus = await api.checkGitAvailable();
      useAppStore.setState({ gitStatus });
      setToast(t("settingsSaved"));
      onClose();
    } catch (err) {
      setToast(String(err));
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4"
      onClick={handleCancel}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-lg max-h-[90vh] overflow-y-auto rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4 text-xs"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("settingsTitle")}</h2>
          <button
            type="button"
            onClick={handleCancel}
            aria-label={t("close")}
            className="p-1 rounded hover:bg-[var(--bg-elevated)]"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-3">
          <div>
            <label htmlFor="settings-language" className="block mb-1 text-[var(--text-muted)]">
              {t("language")}
            </label>
            <select
              id="settings-language"
              value={language}
              onChange={(e) => setLanguage(e.target.value)}
              className="w-full px-3 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            >
              {LANGUAGE_OPTIONS.map((opt) => (
                <option key={opt.code} value={opt.code}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>

          <div className="space-y-2">
            <label className="block text-[var(--text-muted)]">{t("theme")}</label>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
              {THEME_PRESETS.map((preset) => {
                const selected = theme === preset.id;
                return (
                  <button
                    key={preset.id}
                    type="button"
                    onClick={() => handleSelectTheme(preset.id)}
                    className={`flex items-center gap-2 px-2.5 py-2 rounded-md border text-left transition-colors ${
                      selected
                        ? "border-[var(--accent-bar)] bg-[var(--accent-bar)]/10"
                        : "border-[var(--border-default)] bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)]"
                    }`}
                  >
                    <span className="flex items-center -space-x-1 shrink-0" aria-hidden="true">
                      <span
                        className="w-3 h-3 rounded-full border border-white/20"
                        style={{ backgroundColor: preset.colors.bgCanvas }}
                      />
                      <span
                        className="w-3 h-3 rounded-full border border-white/20"
                        style={{ backgroundColor: preset.colors.bgSurface }}
                      />
                      <span
                        className="w-3 h-3 rounded-full border border-white/20"
                        style={{ backgroundColor: preset.colors.accentBar }}
                      />
                    </span>
                    <span className="truncate font-medium">{preset.label}</span>
                  </button>
                );
              })}

              <button
                type="button"
                onClick={() => handleSelectTheme("system")}
                className={`flex items-center gap-2 px-2.5 py-2 rounded-md border text-left transition-colors ${
                  theme === "system"
                    ? "border-[var(--accent-bar)] bg-[var(--accent-bar)]/10"
                    : "border-[var(--border-default)] bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)]"
                }`}
              >
                <Monitor className="w-4 h-4 shrink-0 text-[var(--text-muted)]" />
                <span className="truncate font-medium">{t("systemTheme")}</span>
              </button>

              <button
                type="button"
                onClick={() => handleSelectTheme("custom")}
                className={`flex items-center gap-2 px-2.5 py-2 rounded-md border text-left transition-colors ${
                  theme === "custom"
                    ? "border-[var(--accent-bar)] bg-[var(--accent-bar)]/10"
                    : "border-[var(--border-default)] bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)]"
                }`}
              >
                <span className="flex items-center -space-x-1 shrink-0" aria-hidden="true">
                  <span
                    className="w-3 h-3 rounded-full border border-white/20"
                    style={{ backgroundColor: customColors.bgCanvas }}
                  />
                  <span
                    className="w-3 h-3 rounded-full border border-white/20"
                    style={{ backgroundColor: customColors.bgSurface }}
                  />
                  <span
                    className="w-3 h-3 rounded-full border border-white/20"
                    style={{ backgroundColor: customColors.accentBar }}
                  />
                </span>
                <span className="truncate font-medium">{t("customTheme")}</span>
              </button>
            </div>

            {theme === "custom" && (
              <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] p-3 space-y-2.5">
                <div className="flex items-center justify-between">
                  <span className="font-medium text-[var(--text-primary)]">{t("customTheme")}</span>
                  <button
                    type="button"
                    onClick={handleResetCustom}
                    className="inline-flex items-center gap-1 px-2 py-0.5 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-[11px] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                  >
                    <RotateCcw className="w-3 h-3" />
                    {t("resetToDark")}
                  </button>
                </div>
                <div className="grid grid-cols-3 gap-2">
                  {CUSTOM_COLOR_FIELDS.map(({ key, labelKey }) => (
                    <label key={key} className="flex items-center gap-1.5 cursor-pointer">
                      <input
                        type="color"
                        value={customColors[key]}
                        onChange={(e) => handleCustomColorChange(key, e.target.value)}
                        aria-label={t(labelKey)}
                        className="w-6 h-6 p-0 border border-[var(--border-default)] rounded cursor-pointer bg-transparent shrink-0"
                      />
                      <span className="text-[11px] text-[var(--text-muted)] truncate">{t(labelKey)}</span>
                    </label>
                  ))}
                </div>
              </div>
            )}
          </div>

          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={avatarsOnline}
              onChange={(e) => setAvatarsOnline(e.target.checked)}
              className="accent-[#1f6feb]"
            />
            <span>{t("avatarsOnline")}</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer" title={t("detectRenamesHint")}>
            <input
              type="checkbox"
              checked={detectRenames}
              onChange={(e) => setDetectRenames(e.target.checked)}
              className="accent-[#1f6feb]"
            />
            <span>{t("detectRenames")}</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={autoCheckUpdates}
              onChange={(e) => setAutoCheckUpdates(e.target.checked)}
              className="accent-[#1f6feb]"
            />
            <span>{t("autoCheckUpdates")}</span>
          </label>

          <div>
            <label htmlFor="settings-timezone" className="block mb-1 text-[var(--text-muted)]">
              {t("timezoneLabel")}
            </label>
            <select
              id="settings-timezone"
              value={timezoneMode}
              onChange={(e) => setTimezoneMode(e.target.value === "author" ? "author" : "utc")}
              className="w-full px-3 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            >
              <option value="utc">{t("timezoneUtc")}</option>
              <option value="author">{t("timezoneAuthor")}</option>
            </select>
          </div>

          <div>
            <label htmlFor="settings-auto-sync" className="block mb-1 text-[var(--text-muted)]">
              {t("autoSync")}
            </label>
            <select
              id="settings-auto-sync"
              value={autoSyncIntervalMin}
              onChange={(e) => setAutoSyncIntervalMin(Number(e.target.value))}
              className="w-full px-3 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            >
              <option value={0}>{t("autoSyncOff")}</option>
              <option value={15}>{t("autoSync15m")}</option>
              <option value={30}>{t("autoSync30m")}</option>
              <option value={60}>{t("autoSync60m")}</option>
            </select>
          </div>

          <div>
            <label className="block mb-1 text-[var(--text-muted)]">{t("gitBinaryPath")}</label>
            <input
              value={gitBin}
              onChange={(e) => setGitBin(e.target.value)}
              placeholder="git"
              className="w-full px-3 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] font-mono"
            />
          </div>

          <div className="pt-2 border-t border-[var(--border-default)] space-y-2">
            <div className="flex items-center justify-between">
              <div>
                <div className="font-medium">{t("updates")}</div>
                <div className="text-[var(--text-muted)]">{t("currentVersion")} {formattedVersion}</div>
              </div>
              <button
                type="button"
                disabled={checkingUpdate}
                onClick={() => void checkForUpdate(false)}
                className="px-2.5 py-1 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] disabled:opacity-50"
              >
                {checkingUpdate ? t("checking") : t("checkForUpdates")}
              </button>
            </div>
            <button
              type="button"
              disabled={diagBusy}
              onClick={() => void handleExportDiagnostics()}
              className="px-2.5 py-1 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] disabled:opacity-50"
            >
              {diagBusy ? t("exportingDiagnostics") : t("exportDiagnostics")}
            </button>
            {updateInfo?.available && (
              <div className="rounded bg-[#1f6feb]/10 border border-[#1f6feb]/40 px-2.5 py-2 space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <span>
                    {t("updateAvailable")} {updateInfo.latestVersion}
                  </span>
                  <button
                    type="button"
                    disabled={installingUpdate}
                    onClick={() => void installUpdate()}
                    className="px-2.5 py-1 rounded bg-[#238636] text-white font-medium disabled:opacity-50"
                  >
                    {installingUpdate ? t("updating") : t("updateAndRestart")}
                  </button>
                </div>
                {installingUpdate && updateProgress && <UpdateProgressBar progress={updateProgress} />}
              </div>
            )}
          </div>
        </div>

        <div className="flex justify-end gap-2">
          <button
            type="button"
            onClick={handleCancel}
            className="px-3 py-1.5 rounded border border-[var(--border-default)]"
          >
            {t("cancel")}
          </button>
          <button
            type="button"
            onClick={() => void handleSave()}
            className="px-3 py-1.5 rounded bg-[#238636] text-white font-medium"
          >
            {t("save")}
          </button>
        </div>
      </div>
    </div>
  );
}
