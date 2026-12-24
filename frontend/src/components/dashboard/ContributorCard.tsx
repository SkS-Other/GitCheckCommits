import { useEffect, useRef, useState } from "react";
import { MoreHorizontal } from "lucide-react";
import type { ContributorSummary, MetricType, TimeBucket } from "../../api/types";
import { api } from "../../api/client";
import { usePlural, useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { captureElementToPng, formatExportError } from "../../utils/exportPng";
import { formatCount } from "../../utils/format";
import { AuthorAvatar } from "../common/AuthorAvatar";
import { ContributorMiniChart } from "../charts/ContributorMiniChart";

interface Props {
  contributor: ContributorSummary;
  buckets: TimeBucket[];
  sharedMaxY: number;
  metric: MetricType;
  isDark: boolean;
  avatarsOnline: boolean;
  multiRepo: boolean;
  commitsOnly?: boolean;
  onSelect: () => void;
  onMergeAlias: () => void;
}

export function ContributorCard({
  contributor,
  buckets,
  sharedMaxY,
  metric,
  isDark,
  avatarsOnline,
  multiRepo,
  commitsOnly = false,
  onSelect,
  onMergeAlias,
}: Props) {
  const t = useT();
  const plural = usePlural();
  const cardRef = useRef<HTMLElement>(null);
  const menuContainerRef = useRef<HTMLDivElement>(null);
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    if (!menuOpen) return;
    const handlePointerDown = (e: PointerEvent) => {
      if (menuContainerRef.current && !menuContainerRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setMenuOpen(false);
      }
    };
    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [menuOpen]);

  const handleSaveCardPNG = async (e: React.MouseEvent) => {
    e.stopPropagation();
    setMenuOpen(false);
    if (!cardRef.current) return;
    try {
      const dataUrl = await captureElementToPng(cardRef.current, isDark);
      await api.savePNGFile(`${contributor.displayName.replace(/\s+/g, "_")}.png`, dataUrl);
    } catch (err) {
      useAppStore.getState().setToast(formatExportError(err));
    }
  };

  return (
    <article
      ref={cardRef}
      onClick={onSelect}
      className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-canvas)] hover:border-[#58a6ff]/70 transition-colors p-4 cursor-pointer"
    >
      <div className="flex items-start justify-between gap-2 mb-3">
        <div className="flex items-center gap-3 min-w-0">
          <AuthorAvatar
            displayName={contributor.displayName}
            avatarColor={contributor.avatarColor}
            candidates={contributor.avatarCandidates}
            onlineEnabled={avatarsOnline}
          />
          <div className="min-w-0">
            <div className="text-sm font-semibold text-[#58a6ff] truncate">{contributor.displayName}</div>
            <div className="text-xs flex flex-wrap items-center gap-2 mt-0.5">
              <span className="text-[var(--text-muted)]">{plural("commitsCountPlural", contributor.commits)}</span>
              {!commitsOnly && (
                <>
                  <span className="text-[var(--stat-add)] font-medium">{formatCount(contributor.additions)} ++</span>
                  <span className="text-[var(--stat-del)] font-medium">{formatCount(contributor.deletions)} --</span>
                </>
              )}
            </div>
          </div>
        </div>

        <div ref={menuContainerRef} className="relative flex items-center gap-1.5 shrink-0">
          <span className="text-xs font-medium px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-surface)] text-[var(--text-muted)]">
            #{contributor.rank}
          </span>
          <button
            onClick={(e) => {
              e.stopPropagation();
              setMenuOpen((o) => !o);
            }}
            title={t("cardActions")}
            className="p-1 rounded text-[var(--text-muted)] hover:bg-[var(--bg-elevated)]"
          >
            <MoreHorizontal className="w-4 h-4" />
          </button>
          {menuOpen && (
            <div
              onClick={(e) => e.stopPropagation()}
              className="absolute right-0 top-7 z-20 w-40 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] shadow-lg py-1 text-xs"
            >
              <button
                onClick={() => {
                  setMenuOpen(false);
                  onSelect();
                }}
                className="w-full text-left px-3 py-1.5 hover:bg-[var(--bg-elevated)]"
              >
                {t("viewDetails")}
              </button>
              <button
                onClick={() => {
                  setMenuOpen(false);
                  onMergeAlias();
                }}
                className="w-full text-left px-3 py-1.5 hover:bg-[var(--bg-elevated)]"
              >
                {t("mergeAlias")}
              </button>
              <button onClick={handleSaveCardPNG} className="w-full text-left px-3 py-1.5 hover:bg-[var(--bg-elevated)]">
                {t("exportCardPng")}
              </button>
            </div>
          )}
        </div>
      </div>

      {multiRepo && contributor.repoBreakdown.length > 0 && (
        <div className="flex flex-wrap gap-1 mb-2">
          {contributor.repoBreakdown.map((rb) => (
            <span
              key={rb.repoId}
              className="text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-surface)] border border-[var(--border-default)] text-[var(--text-muted)]"
            >
              {rb.repoName}: {rb.commits}
            </span>
          ))}
        </div>
      )}

      <ContributorMiniChart
        buckets={buckets}
        series={contributor.series}
        sharedMaxY={sharedMaxY}
        metric={metric}
        isDark={isDark}
      />
    </article>
  );
}
