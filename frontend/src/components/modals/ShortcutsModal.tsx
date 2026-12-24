import { Keyboard, X } from "lucide-react";
import { useT } from "../../i18n";
import { useEscapeKey } from "./useEscapeKey";

const SHORTCUTS = [
  { keys: "Ctrl/⌘ + K", label: "shortcutQuickSwitcher" },
  { keys: "Ctrl/⌘ + R", label: "shortcutSync" },
  { keys: "Ctrl/⌘ + ,", label: "shortcutSettings" },
  { keys: "?", label: "shortcutHelp" },
  { keys: "Esc", label: "shortcutClose" },
] as const;

export function ShortcutsModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const t = useT();
  useEscapeKey(open, onClose);
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        role="dialog"
        aria-modal="true"
        aria-label={t("shortcutsTitle")}
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4 text-xs"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold flex items-center gap-1.5">
            <Keyboard className="w-4 h-4 text-[var(--accent-bar)]" />
            {t("shortcutsTitle")}
          </h2>
          <button type="button" onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>
        <div className="divide-y divide-[var(--border-default)] border border-[var(--border-default)] rounded-md">
          {SHORTCUTS.map((item) => (
            <div key={item.label} className="flex items-center justify-between gap-3 px-3 py-2">
              <span>{t(item.label)}</span>
              <kbd className="px-1.5 py-0.5 rounded border border-[var(--border-default)] bg-[var(--bg-canvas)] font-mono text-[11px]">
                {item.keys}
              </kbd>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
