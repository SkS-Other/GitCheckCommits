import { useEffect, useMemo, useRef, useState } from "react";
import { FolderGit2, Search, User } from "lucide-react";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { useEscapeKey } from "./useEscapeKey";

interface QuickSwitcherModalProps {
  open: boolean;
  onClose: () => void;
}

type SwitcherItem =
  | {
      kind: "repo";
      id: number;
      title: string;
      subtitle: string;
      key: string;
    }
  | {
      kind: "profile";
      id: number;
      title: string;
      subtitle: string;
      key: string;
    };

export function QuickSwitcherModal({ open, onClose }: QuickSwitcherModalProps) {
  const t = useT();
  const { repos, profiles, selectOnlyRepo, selectOnlyProfile } = useAppStore();
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEscapeKey(open, onClose);

  useEffect(() => {
    if (open) {
      setQuery("");
      setActiveIndex(0);
      inputRef.current?.focus();
    }
  }, [open]);

  const items = useMemo<SwitcherItem[]>(() => {
    const q = query.trim().toLowerCase();
    const repoItems: SwitcherItem[] = repos
      .filter((r) => {
        if (!q) return true;
        const hay = `${r.name} ${r.ownerName ?? ""} ${r.sourceLocation} ${r.sourceType}`.toLowerCase();
        return hay.includes(q);
      })
      .map((r) => ({
        kind: "repo" as const,
        id: r.id,
        title: r.name,
        subtitle: [r.ownerName, r.sourceType === "remote" ? t("remote") : t("local")].filter(Boolean).join(" • "),
        key: `repo-${r.id}`,
      }));

    const profileItems: SwitcherItem[] = profiles
      .filter((p) => {
        if (!q) return true;
        const hay = `${p.login} ${p.displayName}`.toLowerCase();
        return hay.includes(q);
      })
      .map((p) => ({
        kind: "profile" as const,
        id: p.id,
        title: p.displayName || p.login,
        subtitle: `@${p.login}`,
        key: `profile-${p.id}`,
      }));

    return [...repoItems, ...profileItems];
  }, [repos, profiles, query, t]);

  useEffect(() => {
    setActiveIndex(0);
  }, [query]);

  if (!open) return null;

  const safeIndex = items.length > 0 ? Math.min(activeIndex, items.length - 1) : 0;

  const handleSelect = (item: SwitcherItem) => {
    if (item.kind === "repo") {
      selectOnlyRepo(item.id);
    } else {
      selectOnlyProfile(item.id);
    }
    onClose();
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (items.length > 0) {
        setActiveIndex((prev) => (prev + 1) % items.length);
      }
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      if (items.length > 0) {
        setActiveIndex((prev) => (prev - 1 + items.length) % items.length);
      }
    } else if (e.key === "Enter") {
      e.preventDefault();
      const target = items[safeIndex];
      if (target) {
        handleSelect(target);
      }
    }
  };

  return (
    <div
      data-testid="quick-switcher-backdrop"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
      className="fixed inset-0 z-50 bg-black/60 flex items-start justify-center pt-[15vh] p-4"
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={t("quickSwitcherLabel")}
        className="w-full max-w-lg rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] shadow-xl overflow-hidden"
      >
        <div className="flex items-center gap-2 px-3 py-2.5 border-b border-[var(--border-default)]">
          <Search className="w-4 h-4 text-[var(--text-muted)] shrink-0" />
          <input
            ref={inputRef}
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={t("quickSwitcherPlaceholder")}
            aria-label={t("quickSwitcherAriaLabel")}
            autoFocus
            className="flex-1 bg-transparent text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] outline-none"
          />
          <kbd className="text-[10px] px-1.5 py-0.5 rounded border border-[var(--border-default)] text-[var(--text-muted)]">
            Esc
          </kbd>
        </div>

        <div className="max-h-72 overflow-y-auto p-1.5">
          {items.length === 0 ? (
            <div className="py-8 text-center text-xs text-[var(--text-muted)]">
              {t("quickSwitcherEmpty")}
            </div>
          ) : (
            items.map((item, idx) => {
              const active = idx === safeIndex;
              return (
                <button
                  key={item.key}
                  type="button"
                  data-active={active ? "true" : "false"}
                  onMouseEnter={() => setActiveIndex(idx)}
                  onClick={() => handleSelect(item)}
                  className={`w-full flex items-center gap-2.5 px-2.5 py-2 rounded-md text-left cursor-pointer ${
                    active ? "bg-[#1f6feb]/20 text-[var(--text-primary)]" : "hover:bg-[var(--bg-elevated)]/70"
                  }`}
                >
                  {item.kind === "repo" ? (
                    <FolderGit2 className="w-4 h-4 text-[#58a6ff] shrink-0" />
                  ) : (
                    <User className="w-4 h-4 text-[#3fb950] shrink-0" />
                  )}
                  <div className="min-w-0 flex-1">
                    <div className="text-xs font-medium truncate">{item.title}</div>
                    {item.subtitle && (
                      <div className="text-[10px] text-[var(--text-muted)] truncate">{item.subtitle}</div>
                    )}
                  </div>
                  <span className="text-[10px] uppercase tracking-wider text-[var(--text-muted)] shrink-0">
                    {item.kind === "repo" ? t("repoBadge") : t("profileBadge")}
                  </span>
                </button>
              );
            })
          )}
        </div>
      </div>
    </div>
  );
}
