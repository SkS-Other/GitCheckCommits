import { useEffect, useState } from "react";
import { X, FileSpreadsheet, FileJson, FileText, Image, Loader2, Copy, Check } from "lucide-react";
import type * as echarts from "echarts";
import { api } from "../../api/client";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { captureElementToPng, formatExportError } from "../../utils/exportPng";
import { isDarkTheme } from "../../utils/themes";
import { formatCount, formatShortDate } from "../../utils/format";
import { useEscapeKey } from "./useEscapeKey";

interface ExportModalProps {
  open: boolean;
  onClose: () => void;
  getDashboardEl: () => HTMLElement | null;
  getOverviewChart: () => echarts.ECharts | null;
}

type ExportKind = "csv-summary" | "csv-commits" | "xlsx" | "json" | "html" | "png-chart" | "png-dashboard";

export function ExportModal({ open, onClose, getDashboardEl, getOverviewChart }: ExportModalProps) {
  const t = useT();
  const {
    buildQuery,
    settings,
    setToast,
    dashboard,
    repos,
    selectedRepoIds,
    branchMode,
    branchName,
    fromUnix,
    toUnix,
  } = useAppStore();
  const [busyKind, setBusyKind] = useState<ExportKind | null>(null);
  const [error, setError] = useState("");
  const [copiedMd, setCopiedMd] = useState(false);

  useEscapeKey(open, onClose);

  useEffect(() => {
    if (open) {
      setError("");
      setBusyKind(null);
      setCopiedMd(false);
    }
  }, [open]);

  if (!open) return null;

  const buildMarkdownReport = (): string => {
    const selectedNames = repos
      .filter((r) => selectedRepoIds.includes(r.id))
      .map((r) => r.name);
    const repoLabel = selectedNames.length > 0 ? selectedNames.join(", ") : "Repository";
    const branchLabel =
      branchMode === "all" ? "all branches" : branchMode === "specific" && branchName ? branchName : "default branch";
    const periodLabel =
      fromUnix && toUnix
        ? `${formatShortDate(fromUnix)} – ${formatShortDate(toUnix)}`
        : fromUnix
        ? `From ${formatShortDate(fromUnix)}`
        : toUnix
        ? `Until ${formatShortDate(toUnix)}`
        : "All time";

    const lines: string[] = [
      `## GitCheckCommits Report — ${repoLabel}`,
      "",
      `- **Period:** ${periodLabel}`,
      `- **Branch:** ${branchLabel}`,
      `- **Total commits:** ${formatCount(dashboard?.totalCommits ?? 0)}`,
      `- **Lines changed:** +${formatCount(dashboard?.totalAdditions ?? 0)} / -${formatCount(dashboard?.totalDeletions ?? 0)}`,
      "",
      "| # | Contributor | Commits | Additions | Deletions |",
      "|---:|---|---:|---:|---:|",
    ];

    const contributors = dashboard?.contributors ?? [];
    for (const c of contributors.slice(0, 20)) {
      lines.push(
        `| ${c.rank} | ${c.displayName} | ${formatCount(c.commits)} | +${formatCount(c.additions)} | -${formatCount(c.deletions)} |`
      );
    }
    return lines.join("\n");
  };

  const handleCopyMarkdown = async () => {
    setError("");
    try {
      const md = buildMarkdownReport();
      await navigator.clipboard.writeText(md);
      setCopiedMd(true);
      setToast(t("copiedBang"));
      window.setTimeout(() => setCopiedMd(false), 2000);
    } catch (err) {
      const msg = formatExportError(err);
      setError(msg);
      setToast(msg);
    }
  };

  const runExport = async (kind: ExportKind, fn: () => Promise<string>) => {
    if (busyKind) return;
    setError("");
    setBusyKind(kind);
    try {
      const path = await fn();
      if (path) setToast(`${t("savedTo")} ${path}`);
      onClose();
    } catch (err) {
      const msg = formatExportError(err);
      setError(msg);
      setToast(msg);
    } finally {
      setBusyKind(null);
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4 text-xs"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("exportReportTitle")}</h2>
          <button onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-2">
          <button
            disabled={busyKind !== null}
            onClick={() => void runExport("csv-summary", () => api.exportCSV(buildQuery(), "summary"))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "csv-summary" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#3fb950] shrink-0" />
            ) : (
              <FileSpreadsheet className="w-4 h-4 text-[#3fb950] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("csvSummaryTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("csvSummaryDesc")}</div>
            </div>
          </button>

          <button
            disabled={busyKind !== null}
            onClick={() => void runExport("csv-commits", () => api.exportCSV(buildQuery(), "commits"))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "csv-commits" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#58a6ff] shrink-0" />
            ) : (
              <FileSpreadsheet className="w-4 h-4 text-[#58a6ff] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("csvCommitsTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("csvCommitsDesc")}</div>
            </div>
          </button>

          <button
            disabled={busyKind !== null}
            onClick={() => void runExport("html", () => api.exportHTML(buildQuery()))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "html" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#8b949e] shrink-0" />
            ) : (
              <FileText className="w-4 h-4 text-[#8b949e] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("htmlReportTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("htmlReportDesc")}</div>
            </div>
          </button>

          <button
            disabled={busyKind !== null}
            onClick={() => void runExport("xlsx", () => api.exportXLSX(buildQuery()))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "xlsx" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#3fb950] shrink-0" />
            ) : (
              <FileSpreadsheet className="w-4 h-4 text-[#3fb950] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("xlsxReportTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("xlsxReportDesc")}</div>
            </div>
          </button>

          <button
            disabled={busyKind !== null}
            onClick={() => void runExport("json", () => api.exportJSON(buildQuery()))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "json" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#d29922] shrink-0" />
            ) : (
              <FileJson className="w-4 h-4 text-[#d29922] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("jsonReportTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("jsonReportDesc")}</div>
            </div>
          </button>

          <button
            disabled={busyKind !== null}
            onClick={() =>
              void runExport("png-chart", async () => {
                const overviewChart = getOverviewChart();
                if (!overviewChart) {
                  throw new Error("Overview chart is not ready yet.");
                }
                const canvasBg = getComputedStyle(document.documentElement).getPropertyValue("--bg-canvas").trim();
                const dataUrl = overviewChart.getDataURL({
                  type: "png",
                  pixelRatio: 2,
                  backgroundColor: canvasBg || (isDarkTheme(settings.theme, settings.customTheme) ? "#0d1117" : "#ffffff"),
                });
                return api.savePNGFile("commits-over-time.png", dataUrl);
              })
            }
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "png-chart" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#8957e5] shrink-0" />
            ) : (
              <Image className="w-4 h-4 text-[#8957e5] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("pngOverviewTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("pngOverviewDesc")}</div>
            </div>
          </button>

          <button
            type="button"
            disabled={busyKind !== null}
            onClick={() => void handleCopyMarkdown()}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60 cursor-pointer"
          >
            {copiedMd ? (
              <Check className="w-4 h-4 text-[#3fb950] shrink-0" />
            ) : (
              <Copy className="w-4 h-4 text-[#79c0ff] shrink-0" />
            )}
            <div>
              <div className="font-medium">
                {copiedMd ? t("copiedBang") : t("copyMarkdownTitle")}
              </div>
              <div className="text-[var(--text-muted)]">{t("copyMarkdownDesc")}</div>
            </div>
          </button>

          <button
            disabled={busyKind !== null}
            onClick={() =>
              void runExport("png-dashboard", async () => {
                const dashboardEl = getDashboardEl();
                if (!dashboardEl) {
                  throw new Error("Dashboard is not ready to export yet.");
                }
                const dataUrl = await captureElementToPng(dashboardEl, isDarkTheme(settings.theme, settings.customTheme));
                return api.savePNGFile("contributors-dashboard.png", dataUrl);
              })
            }
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left disabled:opacity-60"
          >
            {busyKind === "png-dashboard" ? (
              <Loader2 className="w-4 h-4 animate-spin text-[#db61a2] shrink-0" />
            ) : (
              <Image className="w-4 h-4 text-[#db61a2] shrink-0" />
            )}
            <div>
              <div className="font-medium">{t("pngDashboardTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("pngDashboardDesc")}</div>
            </div>
          </button>
        </div>

        {error && (
          <div className="p-2.5 rounded border border-[#f85149]/60 bg-[#f85149]/10 text-[#f85149] break-words">
            {error}
          </div>
        )}
      </div>
    </div>
  );
}
