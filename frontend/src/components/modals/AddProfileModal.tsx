import { useEffect, useRef, useState } from "react";
import { Github, X } from "lucide-react";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { DeviceFlowCard } from "../profiles/DeviceFlowCard";
import { useEscapeKey } from "./useEscapeKey";

interface AddProfileModalProps {
  open: boolean;
  onClose: () => void;
}

export function AddProfileModal({ open, onClose }: AddProfileModalProps) {
  const t = useT();
  const deviceFlow = useAppStore((s) => s.deviceFlow);
  const deviceFlowBusy = useAppStore((s) => s.deviceFlowBusy);
  const deviceFlowError = useAppStore((s) => s.deviceFlowError);
  const startGitHubDeviceFlow = useAppStore((s) => s.startGitHubDeviceFlow);
  const addGitHubProfile = useAppStore((s) => s.addGitHubProfile);

  const [login, setLogin] = useState("");
  const [token, setToken] = useState("");
  const [isSelf, setIsSelf] = useState(false);
  const [saving, setSaving] = useState(false);
  const wasBusyRef = useRef(false);

  useEscapeKey(open, onClose);

  useEffect(() => {
    if (wasBusyRef.current && !deviceFlowBusy && !deviceFlowError && open) {
      onClose();
    }
    wasBusyRef.current = deviceFlowBusy;
  }, [deviceFlowBusy, deviceFlowError, open, onClose]);

  useEffect(() => {
    if (open) {
      setLogin("");
      setToken("");
      setIsSelf(false);
    }
  }, [open]);

  if (!open) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = login.trim();
    if (!trimmed) return;
    setSaving(true);
    try {
      const created = await addGitHubProfile(trimmed, token.trim(), isSelf);
      if (created) {
        setLogin("");
        setToken("");
        setIsSelf(false);
        onClose();
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("addProfileTitle")}</h2>
          <button
            type="button"
            onClick={onClose}
            aria-label={t("close")}
            className="p-1 rounded hover:bg-[var(--bg-elevated)] cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {deviceFlow ? (
          <DeviceFlowCard />
        ) : (
          <div className="space-y-4">
            <button
              type="button"
              disabled={deviceFlowBusy}
              onClick={() => void startGitHubDeviceFlow()}
              className="w-full flex items-center justify-center gap-2 text-xs font-medium py-2.5 px-3 rounded-md bg-[#238636] text-white hover:bg-[#238636]/90 disabled:opacity-50 cursor-pointer"
            >
              <Github className="w-4 h-4 shrink-0" />
              <span>{t("signInWithGitHub")}</span>
            </button>

            <div className="flex items-center gap-3 text-[11px] text-[var(--text-muted)]">
              <div className="h-px flex-1 bg-[var(--border-default)]" />
              <span>{t("orAddManually")}</span>
              <div className="h-px flex-1 bg-[var(--border-default)]" />
            </div>

            <form onSubmit={(e) => void handleSubmit(e)} className="space-y-3 text-xs">
              <div>
                <label htmlFor="add-profile-login" className="block mb-1 text-[var(--text-muted)]">
                  {t("usernameOrUrlPlaceholder")}
                </label>
                <input
                  id="add-profile-login"
                  type="text"
                  value={login}
                  onChange={(e) => setLogin(e.target.value)}
                  placeholder={t("usernameOrUrlPlaceholder")}
                  autoFocus
                  className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
                />
              </div>

              <div>
                <label htmlFor="add-profile-pat" className="block mb-1 text-[var(--text-muted)]">
                  {t("patOptionalPlaceholder")}
                </label>
                <input
                  id="add-profile-pat"
                  type="password"
                  value={token}
                  onChange={(e) => setToken(e.target.value)}
                  placeholder={t("patOptionalPlaceholder")}
                  className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
                />
              </div>

              <label className="flex items-center gap-2 text-[var(--text-muted)] cursor-pointer">
                <input
                  type="checkbox"
                  checked={isSelf}
                  onChange={(e) => setIsSelf(e.target.checked)}
                  className="accent-[#1f6feb] rounded"
                />
                <span>{t("myProfile")}</span>
              </label>

              {deviceFlowError && <div className="text-[#f85149]">{deviceFlowError}</div>}

              <div className="flex justify-end gap-2 pt-1">
                <button
                  type="button"
                  onClick={onClose}
                  className="px-3 py-1.5 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] cursor-pointer"
                >
                  {t("cancel")}
                </button>
                <button
                  type="submit"
                  disabled={!login.trim() || saving}
                  className="px-3 py-1.5 rounded bg-[#238636] text-white font-medium hover:bg-[#238636]/90 disabled:opacity-50 cursor-pointer"
                >
                  {t("addBtn")}
                </button>
              </div>
            </form>
          </div>
        )}
      </div>
    </div>
  );
}
