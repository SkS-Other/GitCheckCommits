import { useEffect, useState } from "react";
import { X } from "lucide-react";
import { api } from "../../api/client";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { useEscapeKey } from "./useEscapeKey";

export function AddRemoteModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const t = useT();
  const [url, setUrl] = useState("");
  const [name, setName] = useState("");
  const [token, setToken] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEscapeKey(open, onClose);

  useEffect(() => {
    if (open) {
      setError("");
    }
  }, [open]);

  if (!open) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const added = await api.addRemoteRepo(url.trim(), name.trim(), token.trim());
      await useAppStore.getState().refreshRepos();
      useAppStore.getState().selectOnlyRepo(added.id);
      onClose();
      setUrl("");
      setName("");
      setToken("");
      void api.syncRepo(added.id).catch((err) => useAppStore.getState().setToast(String(err)));
    } catch (err) {
      setError(String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <form
        onSubmit={handleSubmit}
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("addRemoteTitle")}</h2>
          <button type="button" onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-3 text-xs">
          <div>
            <label className="block mb-1 text-[var(--text-muted)]">{t("repoUrlLabel")}</label>
            <input
              required
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder={t("repoUrlPlaceholder")}
              className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
          </div>
          <div>
            <label className="block mb-1 text-[var(--text-muted)]">{t("displayNameOptional")}</label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={t("autoDetectedFromUrl")}
              className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
          </div>
          <div>
            <label className="block mb-1 text-[var(--text-muted)]">{t("patOptionalLabel")}</label>
            <input
              type="password"
              value={token}
              onChange={(e) => setToken(e.target.value)}
              placeholder={t("patPlaceholder")}
              className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
          </div>
          {error && <div className="text-[#f85149]">{error}</div>}
        </div>

        <div className="flex justify-end gap-2 text-xs">
          <button type="button" onClick={onClose} className="px-3 py-1.5 rounded border border-[var(--border-default)]">
            {t("cancel")}
          </button>
          <button type="submit" disabled={busy} className="px-3 py-1.5 rounded bg-[#238636] text-white font-medium disabled:opacity-50">
            {busy ? t("adding") : t("cloneAndIndex")}
          </button>
        </div>
      </form>
    </div>
  );
}
