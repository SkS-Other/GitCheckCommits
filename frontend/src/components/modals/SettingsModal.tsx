import { useEffect, useState } from "react";
import { X } from "lucide-react";
import { api } from "../../api/client";
import { useAppStore } from "../../store/useAppStore";
import { useEscapeKey } from "./useEscapeKey";

export function SettingsModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const {
    settings,
    appVersion,
    updateInfo,
    checkingUpdate,
    installingUpdate,
    checkForUpdate,
    installUpdate,
    applyTheme,
    setToast,
  } = useAppStore();
  const [theme, setTheme] = useState(settings.theme);
  const [avatarsOnline, setAvatarsOnline] = useState(settings.avatarsOnlineEnabled);
  const [gitBin, setGitBin] = useState(settings.gitBinaryPath);
  const [autoCheckUpdates, setAutoCheckUpdates] = useState(settings.autoCheckUpdates !== false);

  useEscapeKey(open, onClose);

  useEffect(() => {
    if (open) {
      setTheme(settings.theme);
      setAvatarsOnline(settings.avatarsOnlineEnabled);
      setGitBin(settings.gitBinaryPath);
      setAutoCheckUpdates(settings.autoCheckUpdates !== false);
    }
  }, [open, settings]);

  if (!open) return null;

  const formattedVersion = appVersion === "dev" ? "dev" : appVersion.startsWith("v") ? appVersion : `v${appVersion}`;

  const handleSave = async () => {
    const next = {
      theme,
      avatarsOnlineEnabled: avatarsOnline,
      gitBinaryPath: gitBin.trim(),
      autoCheckUpdates,
    };
    try {
      await api.saveSettings(next);
      useAppStore.setState({ settings: next });
      applyTheme(theme);
      const gitStatus = await api.checkGitAvailable();
      useAppStore.setState({ gitStatus });
      setToast("Settings saved");
      onClose();
    } catch (err) {
      setToast(String(err));
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4 text-xs"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">Settings</h2>
          <button onClick={onClose} aria-label="Close" className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-3">
          <div>
            <label className="block mb-1 text-[var(--text-muted)]">Theme</label>
            <select
              value={theme}
              onChange={(e) => setTheme(e.target.value as "dark" | "light")}
              className="w-full px-3 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            >
              <option value="dark">GitHub Dark</option>
              <option value="light">GitHub Light</option>
            </select>
          </div>

          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={avatarsOnline}
              onChange={(e) => setAvatarsOnline(e.target.checked)}
              className="accent-[#1f6feb]"
            />
            <span>Enable online Gravatar / GitHub avatar lookup (off = 100% offline)</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={autoCheckUpdates}
              onChange={(e) => setAutoCheckUpdates(e.target.checked)}
              className="accent-[#1f6feb]"
            />
            <span>Automatically check for app updates</span>
          </label>

          <div>
            <label className="block mb-1 text-[var(--text-muted)]">Custom git binary path (leave empty for PATH)</label>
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
                <div className="font-medium">Updates</div>
                <div className="text-[var(--text-muted)]">Current version: {formattedVersion}</div>
              </div>
              <button
                type="button"
                disabled={checkingUpdate}
                onClick={() => void checkForUpdate(false)}
                className="px-2.5 py-1 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] disabled:opacity-50"
              >
                {checkingUpdate ? "Checking..." : "Check for Updates"}
              </button>
            </div>
            {updateInfo?.available && (
              <div className="flex items-center justify-between rounded bg-[#1f6feb]/10 border border-[#1f6feb]/40 px-2.5 py-2">
                <span>New version {updateInfo.latestVersion} available</span>
                <button
                  type="button"
                  disabled={installingUpdate}
                  onClick={() => void installUpdate()}
                  className="px-2.5 py-1 rounded bg-[#238636] text-white font-medium disabled:opacity-50"
                >
                  {installingUpdate ? "Updating..." : "Update & Restart"}
                </button>
              </div>
            )}
          </div>
        </div>

        <div className="flex justify-end gap-2">
          <button onClick={onClose} className="px-3 py-1.5 rounded border border-[var(--border-default)]">
            Cancel
          </button>
          <button onClick={() => void handleSave()} className="px-3 py-1.5 rounded bg-[#238636] text-white font-medium">
            Save
          </button>
        </div>
      </div>
    </div>
  );
}
