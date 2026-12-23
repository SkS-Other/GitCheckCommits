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

  // Bus Factor calculation from dashboard.contributors
  const pickContributorValue = (c: (typeof dashboard.contributors)[number]) =>
    metric === "additions" ? c.additions : metric === "deletions" ? c.deletions : c.commits;

  const contributorValues = dashboard.contributors
    .map(pickContributorValue)
    .filter((v) => v > 0)
    .sort((a, b) => b - a);
  const totalMetric = contributorValues.reduce((sum, v) => sum + v, 0);

  let busFactor: number | null = null;
  let topSharePct = 0;
  if (totalMetric > 0 && contributorValues.length > 0) {
    topSharePct = Math.round((contributorValues[0] / totalMetric) * 100);
    let cumulative = 0;
    let count = 0;
    for (const v of contributorValues) {
      cumulative += v;
      count += 1;
      if (cumulative / totalMetric >= 0.5) break;
    }
    busFactor = count;
  }

  const busFactorClass =
    busFactor === 1 && dashboard.contributors.length > 1
      ? "border-[#d29922]/50 bg-[#d29922]/15 text-[#d29922]"
      : busFactor !== null && busFactor >= 2
      ? "border-[#238636]/50 bg-[#238636]/15 text-[#3fb950]"
      : "border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)]";

  // Period Trend calculation from dashboard.windowBuckets
  const pickBucketValue = (b: (typeof dashboard.windowBuckets)[number]) =>
    metric === "additions" ? b.additions : metric === "deletions" ? b.deletions : b.commits;

  let periodDeltaPct: number | null = null;
  if (dashboard.windowBuckets.length >= 4) {
    const mid = Math.floor(dashboard.windowBuckets.length / 2);
    const firstHalf = dashboard.windowBuckets.slice(0, mid).reduce((s, b) => s + pickBucketValue(b), 0);
    const secondHalf = dashboard.windowBuckets.slice(mid).reduce((s, b) => s + pickBucketValue(b), 0);
    if (firstHalf === 0) {
      periodDeltaPct = secondHalf > 0 ? 100 : 0;
    } else {
      periodDeltaPct = Math.round(((secondHalf - firstHalf) / firstHalf) * 100);
    }
  }

  const trendClass =
    periodDeltaPct === null || periodDeltaPct === 0
      ? "border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)]"
      : periodDeltaPct > 0
      ? "border-[#238636]/50 bg-[#238636]/15 text-[#3fb950]"
      : "border-[#f85149]/50 bg-[#f85149]/15 text-[#f85149]";

  return (
    <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-canvas)] p-4">
      <div className="flex flex-wrap items-center justify-between gap-2 mb-2">
        <div>
          <h2 className="text-sm font-semibold">{title}</h2>
          <p className="text-xs text-[var(--text-muted)]">
            {granPrefix} {t("fromDate")} {formatShortDate(dashboard.windowStart)} {t("toDate")} {formatShortDate(dashboard.windowEnd)}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
          {busFactor !== null && (
            <span
              data-testid="bus-factor-badge"
              title="Minimum number of top authors responsible for >=50% of contributions. Lower = higher knowledge concentration risk."
              className={`inline-flex items-center px-2 py-0.5 rounded-full border font-medium ${busFactorClass}`}
            >
              Bus Factor: {busFactor} (top author {topSharePct}%)
            </span>
          )}
          {periodDeltaPct !== null && (
            <span
              data-testid="period-trend-badge"
              title="Change in the second half of the selected period vs the first half."
              className={`inline-flex items-center px-2 py-0.5 rounded-full border font-medium ${trendClass}`}
            >
              {periodDeltaPct > 0 ? `+${periodDeltaPct}%` : `${periodDeltaPct}%`}
            </span>
          )}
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
