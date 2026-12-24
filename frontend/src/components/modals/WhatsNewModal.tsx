import { Sparkles, X } from "lucide-react";
import { useT } from "../../i18n";
import { openExternalUrl } from "../../utils/openExternal";
import { useEscapeKey } from "./useEscapeKey";

export function WhatsNewModal({
  open,
  version,
  releaseUrl,
  onClose,
}: {
  open: boolean;
  version: string;
  releaseUrl?: string;
  onClose: () => void;
}) {
  const t = useT();
  useEscapeKey(open, onClose);
  if (!open) return null;
  const url = releaseUrl || `https://github.com/krl76/GitCheckCommits/releases/tag/v${version.replace(/^v/, "")}`;
  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        role="dialog"
        aria-modal="true"
        aria-label={t("whatsNewTitle")}
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4 text-xs"
      >
        <div className="flex items-start justify-between gap-3">
          <div className="space-y-1">
            <h2 className="text-sm font-semibold flex items-center gap-1.5">
              <Sparkles className="w-4 h-4 text-[var(--accent-bar)]" />
              {t("whatsNewTitle")}
            </h2>
            <p className="text-[var(--text-muted)]">
              {t("whatsNewDesc")} <span className="font-mono">{version}</span>
            </p>
          </div>
          <button type="button" onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>
        <div className="flex justify-end gap-2">
          <button
            type="button"
            onClick={() => openExternalUrl(url)}
            className="px-3 py-1.5 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)]"
          >
            {t("viewReleaseNotes")}
          </button>
          <button
            type="button"
            onClick={onClose}
            className="px-3 py-1.5 rounded bg-[var(--accent-bar)] hover:bg-[var(--accent-bar-hover)] text-white font-medium"
          >
            {t("close")}
          </button>
        </div>
      </div>
    </div>
  );
}
