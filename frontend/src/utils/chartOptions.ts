import type { EChartsOption } from "echarts";
import type { LanguageStat, MetricType, TimeBucket } from "../api/types";
import { formatAxisMonth, formatCount, formatShortDate } from "./format";
import { prefersReducedMotion } from "./motion";

function bucketVal(b: TimeBucket, metric: MetricType): number {
  if (metric === "additions") return b.additions;
  if (metric === "deletions") return b.deletions;
  return b.commits;
}

function chartTheme(isDark: boolean) {
  return {
    gridColor: isDark ? "#21262d" : "#e5e7eb",
    labelColor: isDark ? "#8b949e" : "#656d76",
    textColor: isDark ? "#e6edf3" : "#1f2328",
    barColor: isDark ? "#1f6feb" : "#0969da",
    tooltipBg: isDark ? "#161b22" : "#ffffff",
    borderColor: isDark ? "#30363d" : "#d0d7de",
  };
}

export function buildOverviewOption(
  buckets: TimeBucket[],
  metric: MetricType,
  startPercent: number,
  endPercent: number,
  isDark: boolean
): EChartsOption {
  const { gridColor, labelColor, textColor, barColor, tooltipBg, borderColor } = chartTheme(isDark);

  return {
    animationDuration: prefersReducedMotion() ? 0 : 220,
    backgroundColor: "transparent",
    grid: { top: 18, left: 16, right: 56, bottom: 72 },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      backgroundColor: tooltipBg,
      borderColor,
      textStyle: { color: textColor, fontSize: 12 },
      formatter: (params: unknown) => {
        const list = Array.isArray(params) ? params : [params];
        const idx = (list[0] as { dataIndex?: number })?.dataIndex ?? 0;
        const b = buckets[idx];
        if (!b) return "";
        return `
          <div style="font-weight:600;margin-bottom:4px">${formatShortDate(b.timestamp)}</div>
          <div>Commits: <b>${formatCount(b.commits)}</b></div>
          <div style="color:#3fb950">++ ${formatCount(b.additions)}</div>
          <div style="color:#f85149">-- ${formatCount(b.deletions)}</div>
        `;
      },
    },
    xAxis: {
      type: "category",
      data: buckets.map((b) => formatAxisMonth(b.timestamp)),
      axisLine: { lineStyle: { color: gridColor } },
      axisTick: { show: false },
      axisLabel: { color: labelColor, fontSize: 11 },
      splitLine: { show: true, lineStyle: { color: gridColor, type: "dashed" } },
    },
    yAxis: {
      type: "value",
      position: "right",
      name: "Contributions",
      nameLocation: "middle",
      nameGap: 40,
      nameRotate: -90,
      nameTextStyle: { color: labelColor, fontSize: 11 },
      axisLabel: { color: labelColor, fontSize: 11 },
      splitLine: { show: true, lineStyle: { color: gridColor, type: "dashed" } },
    },
    dataZoom: [
      {
        type: "slider",
        xAxisIndex: 0,
        start: startPercent,
        end: endPercent,
        height: 36,
        bottom: 8,
        borderColor,
        backgroundColor: isDark ? "#0d1117" : "#f6f8fa",
        fillerColor: "rgba(31, 111, 235, 0.18)",
        dataBackground: {
          lineStyle: { color: barColor, width: 1 },
          areaStyle: { color: "rgba(31, 111, 235, 0.14)" },
        },
        selectedDataBackground: {
          lineStyle: { color: "#388bfd", width: 1.5 },
          areaStyle: { color: "rgba(56, 139, 253, 0.25)" },
        },
        handleStyle: { color: isDark ? "#30363d" : "#d0d7de", borderColor: labelColor },
        textStyle: { color: labelColor, fontSize: 10 },
      },
    ],
    series: [
      {
        type: "bar",
        data: buckets.map((b) => bucketVal(b, metric)),
        itemStyle: { color: barColor, borderRadius: [2, 2, 0, 0] },
        barMaxWidth: 14,
      },
    ],
  };
}

export function buildMiniChartOption(
  buckets: TimeBucket[],
  series: number[],
  sharedMaxY: number,
  metric: MetricType,
  isDark: boolean
): EChartsOption {
  const { gridColor, labelColor, textColor, barColor, tooltipBg, borderColor } = chartTheme(isDark);
  const yMax = Math.max(1, sharedMaxY);

  return {
    animationDuration: prefersReducedMotion() ? 0 : 180,
    backgroundColor: "transparent",
    grid: { top: 10, left: 28, right: 44, bottom: 26 },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      backgroundColor: tooltipBg,
      borderColor,
      textStyle: { color: textColor, fontSize: 11 },
      formatter: (params: unknown) => {
        const list = Array.isArray(params) ? params : [params];
        const idx = (list[0] as { dataIndex?: number })?.dataIndex ?? 0;
        const b = buckets[idx];
        const val = series[idx] ?? 0;
        if (!b) return "";
        return `<div><b>${formatShortDate(b.timestamp)}</b></div><div>${metric}: <b>${formatCount(val)}</b></div>`;
      },
    },
    xAxis: {
      type: "category",
      data: buckets.map((b) => formatAxisMonth(b.timestamp)),
      axisLine: { lineStyle: { color: gridColor } },
      axisTick: { show: false },
      axisLabel: { color: labelColor, fontSize: 10, hideOverlap: true },
      splitLine: { show: true, lineStyle: { color: gridColor, type: "dashed" } },
    },
    yAxis: {
      type: "value",
      position: "right",
      min: 0,
      max: yMax,
      splitNumber: 3,
      name: "Contributions",
      nameLocation: "middle",
      nameGap: 32,
      nameRotate: -90,
      nameTextStyle: { color: labelColor, fontSize: 10 },
      axisLabel: { color: labelColor, fontSize: 10 },
      splitLine: { show: true, lineStyle: { color: gridColor, type: "dashed" } },
    },
    series: [
      {
        type: "bar",
        data: series,
        itemStyle: { color: barColor, borderRadius: [2, 2, 0, 0] },
        barMaxWidth: 12,
      },
    ],
  };
}

export function buildLanguageChartOption(langs: LanguageStat[], isDark: boolean): EChartsOption {
  const top = langs.slice(0, 10);
  const { gridColor, labelColor, textColor, barColor, tooltipBg, borderColor } = chartTheme(isDark);

  return {
    animationDuration: prefersReducedMotion() ? 0 : 200,
    backgroundColor: "transparent",
    grid: { top: 8, left: 96, right: 48, bottom: 16 },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      backgroundColor: tooltipBg,
      borderColor,
      textStyle: { color: textColor, fontSize: 12 },
    },
    xAxis: {
      type: "value",
      axisLabel: { color: labelColor, fontSize: 11 },
      splitLine: { lineStyle: { color: gridColor, type: "dashed" } },
    },
    yAxis: {
      type: "category",
      inverse: true,
      data: top.map((l) => l.language),
      axisLabel: { color: textColor, fontSize: 11 },
      axisLine: { show: false },
      axisTick: { show: false },
    },
    series: [
      {
        type: "bar",
        data: top.map((l) => l.additions + l.deletions),
        itemStyle: { color: barColor, borderRadius: [0, 3, 3, 0] },
        barMaxWidth: 18,
      },
    ],
  };
}
