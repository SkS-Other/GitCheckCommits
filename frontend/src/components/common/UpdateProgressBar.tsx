import type { UpdateProgress } from "../../api/types";
import { useT } from "../../i18n";

function formatMB(bytes: number): string {
  return (bytes / (1024 * 1024)).toFixed(1);
}

export function UpdateProgressBar({ progress }: { progress: UpdateProgress }) {
  const t = useT();

  const stageLabel =
    progress.stage === "verifying"
      ? t("updateVerifying")
      : progress.stage === "installing"
        ? t("updateInstalling")
        : t("updateDownloading");

  const pct = Math.max(0, Math.min(100, Math.round(progress.percent)));
  const indeterminate =
    progress.stage === "verifying" || progress.stage === "installing" || progress.total <= 0;
  const barWidth =
    progress.stage === "verifying" || progress.stage === "installing"
      ? 100
      : progress.total > 0
        ? pct
        : 35;

  const rightText =
    progress.stage === "downloading"
      ? progress.total > 0
        ? `${formatMB(progress.downloaded)} / ${formatMB(progress.total)} MB · ${pct}%`
        : progress.downloaded > 0
          ? `${formatMB(progress.downloaded)} MB`
          : ""
      : "100%";

  return (
    <div className="w-full space-y-1.5">
      <div className="flex items-center justify-between gap-2 text-[11px]">
        <span className="text-[var(--text-primary)] font-medium truncate">{stageLabel}</span>
        <span className="text-[var(--text-muted)] font-mono shrink-0">{rightText}</span>
      </div>
      <div
        className="h-2 w-full rounded-full bg-[var(--bg-elevated)] overflow-hidden"
        role="progressbar"
        aria-valuenow={pct}
        aria-valuemin={0}
        aria-valuemax={100}
      >
        <div
          className={`h-full rounded-full bg-gradient-to-r from-[#1f6feb] via-[#58a6ff] to-[#3fb950] transition-[width] duration-150 ease-out${
            indeterminate ? " animate-pulse" : ""
          }`}
          style={{ width: `${barWidth}%` }}
        />
      </div>
    </div>
  );
}
