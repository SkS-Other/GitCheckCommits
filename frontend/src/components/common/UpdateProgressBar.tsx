import type { UpdateProgress } from "../../api/types";
import { useT } from "../../i18n";

function formatMB(bytes: number): string {
  return (bytes / (1024 * 1024)).toFixed(1);
}

export function UpdateProgressBar({ progress }: { progress: UpdateProgress }) {
  const t = useT();

  const isConnecting =
    progress.stage === "downloading" && progress.downloaded <= 0 && progress.total <= 0;

  const stageLabel =
    progress.stage === "verifying"
      ? t("updateVerifying")
      : progress.stage === "installing"
        ? t("updateInstalling")
        : isConnecting
          ? t("updateConnecting")
          : t("updateDownloading");

  const pct = Math.max(0, Math.min(100, Math.round(progress.percent)));
  const isDeterminate = progress.stage === "downloading" && progress.total > 0;
  const isFinalStage = progress.stage === "verifying" || progress.stage === "installing";
  const barWidth = isFinalStage ? 100 : isDeterminate ? pct : undefined;

  const rightText =
    progress.stage === "downloading"
      ? progress.total > 0
        ? `${formatMB(progress.downloaded)} / ${formatMB(progress.total)} MB · ${pct}%`
        : progress.downloaded > 0
          ? `${formatMB(progress.downloaded)} MB`
          : "..."
      : "100%";

  return (
    <div className="w-full space-y-1.5">
      <div className="flex items-center justify-between gap-2 text-[11px]">
        <span className="text-[var(--text-primary)] font-medium truncate">{stageLabel}</span>
        <span className="text-[var(--text-muted)] font-mono shrink-0">{rightText}</span>
      </div>
      <div
        className="h-2 w-full rounded-full bg-[var(--bg-elevated)] overflow-hidden relative"
        role="progressbar"
        aria-valuenow={isDeterminate ? pct : isFinalStage ? 100 : undefined}
        aria-valuemin={0}
        aria-valuemax={100}
      >
        <div
          className={`h-full rounded-full bg-gradient-to-r from-[#1f6feb] via-[#58a6ff] to-[#3fb950]${
            isDeterminate
              ? " transition-[width] duration-150 ease-out"
              : isFinalStage
                ? " animate-pulse"
                : " update-indeterminate"
          }`}
          style={barWidth !== undefined ? { width: `${barWidth}%` } : undefined}
        />
      </div>
    </div>
  );
}
