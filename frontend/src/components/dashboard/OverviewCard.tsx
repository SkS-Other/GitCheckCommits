import type * as echarts from "echarts";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { formatShortDate } from "../../utils/format";
import { OverviewChart } from "../charts/OverviewChart";

export function OverviewCard({ onChartInstance }: { onChartInstance?: (inst: echarts.ECharts | null) => void }) {
  const t = useT();
  const { dashboard, metric, settings, setBrushRange } = useAppStore();
  if (!dashboard) return null;

  const title =
    metric === "additions"
      ? t("additionsOverTime")
      : metric === "deletions"
      ? t("deletionsOverTime")
      : t("commitsOverTime");
  const granPrefix =
    dashboard.resolvedGranularity === "day"
      ? t("daily")
      : dashboard.resolvedGranularity === "month"
      ? t("monthly")
      : t("weekly");

  return (
    <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-canvas)] p-4">
      <div className="flex items-baseline justify-between mb-2">
        <div>
          <h2 className="text-sm font-semibold">{title}</h2>
          <p className="text-xs text-[var(--text-muted)]">
            {granPrefix} {t("fromDate")} {formatShortDate(dashboard.windowStart)} {t("toDate")} {formatShortDate(dashboard.windowEnd)}
          </p>
        </div>
      </div>

      <OverviewChart
        buckets={dashboard.fullTimeline}
        metric={metric}
        windowStart={dashboard.windowStart}
        windowEnd={dashboard.windowEnd}
        isDark={settings.theme === "dark"}
        onRangeChange={setBrushRange}
        onInstance={onChartInstance}
      />
    </section>
  );
}
