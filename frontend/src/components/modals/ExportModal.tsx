import { X, FileSpreadsheet, FileJson, Image } from "lucide-react";
import { toPng } from "html-to-image";
import type * as echarts from "echarts";
import { api } from "../../api/client";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { useEscapeKey } from "./useEscapeKey";

interface ExportModalProps {
  open: boolean;
  onClose: () => void;
  getDashboardEl: () => HTMLElement | null;
  getOverviewChart: () => echarts.ECharts | null;
}

export function ExportModal({ open, onClose, getDashboardEl, getOverviewChart }: ExportModalProps) {
  const t = useT();
  const { buildQuery, settings, setToast } = useAppStore();

  useEscapeKey(open, onClose);

  if (!open) return null;

  const runExport = async (fn: () => Promise<string>) => {
    try {
      const path = await fn();
      if (path) setToast(`${t("savedTo")} ${path}`);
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
          <h2 className="text-sm font-semibold">{t("exportReportTitle")}</h2>
          <button onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-2">
          <button
            onClick={() => void runExport(() => api.exportCSV(buildQuery(), "summary"))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left"
          >
            <FileSpreadsheet className="w-4 h-4 text-[#3fb950]" />
            <div>
              <div className="font-medium">{t("csvSummaryTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("csvSummaryDesc")}</div>
            </div>
          </button>

          <button
            onClick={() => void runExport(() => api.exportCSV(buildQuery(), "commits"))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left"
          >
            <FileSpreadsheet className="w-4 h-4 text-[#58a6ff]" />
            <div>
              <div className="font-medium">{t("csvCommitsTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("csvCommitsDesc")}</div>
            </div>
          </button>

          <button
            onClick={() => void runExport(() => api.exportJSON(buildQuery()))}
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left"
          >
            <FileJson className="w-4 h-4 text-[#d29922]" />
            <div>
              <div className="font-medium">{t("jsonReportTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("jsonReportDesc")}</div>
            </div>
          </button>

          <button
            onClick={() =>
              void runExport(async () => {
                const overviewChart = getOverviewChart();
                if (overviewChart) {
                  const dataUrl = overviewChart.getDataURL({
                    type: "png",
                    pixelRatio: 2,
                    backgroundColor: settings.theme === "dark" ? "#0d1117" : "#ffffff",
                  });
                  return api.savePNGFile("commits-over-time.png", dataUrl);
                }
                return "";
              })
            }
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left"
          >
            <Image className="w-4 h-4 text-[#8957e5]" />
            <div>
              <div className="font-medium">{t("pngOverviewTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("pngOverviewDesc")}</div>
            </div>
          </button>

          <button
            onClick={() =>
              void runExport(async () => {
                const dashboardEl = getDashboardEl();
                if (!dashboardEl) return "";
                const dataUrl = await toPng(dashboardEl, {
                  pixelRatio: 2,
                  backgroundColor: settings.theme === "dark" ? "#0d1117" : "#ffffff",
                });
                return api.savePNGFile("contributors-dashboard.png", dataUrl);
              })
            }
            className="w-full flex items-center gap-3 p-3 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)] text-left"
          >
            <Image className="w-4 h-4 text-[#db61a2]" />
            <div>
              <div className="font-medium">{t("pngDashboardTitle")}</div>
              <div className="text-[var(--text-muted)]">{t("pngDashboardDesc")}</div>
            </div>
          </button>
        </div>
      </div>
    </div>
  );
}
