import { useEffect, useMemo, useState } from "react";
import {
  Activity,
  ChevronDown,
  ChevronRight,
  Clock,
  FileCode2,
  FolderGit2,
  Moon,
  ShieldAlert,
  Sun,
} from "lucide-react";
import { api } from "../../api/client";
import type { TeamInsights } from "../../api/types";
import { usePlural, useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatCount } from "../../utils/format";

const WEEKDAY_KEYS = ["dayMon", "dayTue", "dayWed", "dayThu", "dayFri", "daySat", "daySun"] as const;
const HOURS = Array.from({ length: 24 }, (_, i) => i);

function formatHour(hour: number): string {
  return `${String(hour).padStart(2, "0")}:00`;
}

function heatCellBg(value: number, maxVal: number): string {
  if (value <= 0 || maxVal <= 0) return "var(--bg-elevated)";
  const ratio = value / maxVal;
  if (ratio <= 0.25) return "#0e4429";
  if (ratio <= 0.5) return "#006d32";
  if (ratio <= 0.75) return "#26a641";
  return "#39d353";
}

function busFactorStyle(bf: number): string {
  if (bf <= 1) return "border-[#f85149]/50 bg-[#f85149]/15 text-[#f85149]";
  if (bf === 2) return "border-[#d29922]/50 bg-[#d29922]/15 text-[#d29922]";
  return "border-[#3fb950]/50 bg-[#3fb950]/15 text-[#3fb950]";
}

export function TeamInsightsPanel({ commitsOnly = false }: { commitsOnly?: boolean }) {
  const t = useT();
  const plural = usePlural();
  const { selectedRepoIds, buildQuery } = useAppStore();
  const queryKey = JSON.stringify(buildQuery());
  const [insights, setInsights] = useState<TeamInsights | null>(null);
  const [loading, setLoading] = useState(false);
  const [expanded, setExpanded] = useState(true);
  const [hoveredCell, setHoveredCell] = useState<{
    dayIdx: number;
    hour: number;
    count: number;
    x: number;
    y: number;
  } | null>(null);

  useEffect(() => {
    if (selectedRepoIds.length === 0) {
      setInsights(null);
      return;
    }
    let cancelled = false;
    setLoading(true);
    void api
      .getTeamInsights(buildQuery())
      .then((res) => {
        if (!cancelled) {
          setInsights(res);
          if (res.totalCommits > 0) {
            setExpanded(true);
          }
        }
      })
      .catch(() => {
        if (!cancelled) setInsights(null);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [selectedRepoIds, queryKey, buildQuery]);

  const maxHeat = useMemo(() => {
    if (!insights?.heatmap) return 0;
    let m = 0;
    for (const row of insights.heatmap) {
      if (!row) continue;
      for (const v of row) {
        if (v > m) m = v;
      }
    }
    return m;
  }, [insights]);

  if (!loading && (!insights || insights.totalCommits === 0)) {
    return null;
  }

  const chronotypeLabel =
    insights?.chronotype === "owl"
      ? t("chronotypeOwl")
      : insights?.chronotype === "lark"
      ? t("chronotypeLark")
      : t("chronotypeBalanced");

  const weekdays = WEEKDAY_KEYS.map((k) => t(k));
  const peakLabel = insights
    ? `${weekdays[insights.peakWeekday] ?? weekdays[0]} ${formatHour(insights.peakHour)}`
    : "—";

  return (
    <section
      data-testid="team-insights-panel"
      className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] overflow-hidden"
    >
      <button
        type="button"
        onClick={() => setExpanded((v) => !v)}
        aria-expanded={expanded}
        className="w-full px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-left hover:bg-[var(--bg-elevated)]/40 transition-colors cursor-pointer"
      >
        <div className="flex items-center gap-2">
          {expanded ? (
            <ChevronDown className="w-4 h-4 text-[var(--text-muted)]" />
          ) : (
            <ChevronRight className="w-4 h-4 text-[var(--text-muted)]" />
          )}
          <Activity className="w-4 h-4 text-[#58a6ff]" />
          <h2 className="text-sm font-semibold">{t("teamInsights")}</h2>
          {loading && <span className="text-[11px] text-[var(--text-muted)]">{t("loading")}</span>}
        </div>

        {insights && insights.totalCommits > 0 && (
          <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border border-[#8957e5]/50 bg-[#8957e5]/15 text-[#d2a8ff] font-medium">
              {insights.chronotype === "owl" ? (
                <Moon className="w-3 h-3" />
              ) : insights.chronotype === "lark" ? (
                <Sun className="w-3 h-3" />
              ) : (
                <Clock className="w-3 h-3" />
              )}
              {chronotypeLabel}
            </span>
            <span className="px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)] font-mono">
              {t("weekendLabel")}: <strong className="text-[var(--text-primary)]">{insights.weekendPct.toFixed(1)}%</strong>
            </span>
            <span className="px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)] font-mono">
              {t("nightLabel")}: <strong className="text-[var(--text-primary)]">{insights.nightPct.toFixed(1)}%</strong>
            </span>
            <span className="px-2 py-0.5 rounded-full border border-[#1f6feb]/40 bg-[#1f6feb]/10 text-[#58a6ff] font-mono">
              {t("peakLabel")}: {peakLabel}
            </span>
          </div>
        )}
      </button>

      {expanded && insights && insights.totalCommits > 0 && (
        <div className="px-4 pb-4 pt-2 border-t border-[var(--border-default)] space-y-4">
          {/* Top row: Heatmap + Churn KPIs */}
          <div className={`grid grid-cols-1 ${commitsOnly ? "" : "xl:grid-cols-4"} gap-4 items-start`}>
            <div className={`${commitsOnly ? "" : "xl:col-span-3"} space-y-2 min-w-0`}>
              <div className="flex items-center justify-between text-[11px] text-[var(--text-muted)]">
                <span className="font-medium text-[var(--text-primary)]">{t("weekdayHourHeatmap")}</span>
                <div className="flex items-center gap-1">
                  <span>{t("heatmapLess")}</span>
                  {[0, 0.25, 0.5, 0.75, 1].map((r) => (
                    <span
                      key={r}
                      className="w-2.5 h-2.5 rounded-[2px] border border-[var(--border-default)]/40"
                      style={{ backgroundColor: heatCellBg(r === 0 ? 0 : Math.max(1, Math.round(r * maxHeat)), maxHeat) }}
                    />
                  ))}
                  <span>{t("heatmapMore")}</span>
                </div>
              </div>

              <div className="overflow-x-auto pb-1">
                <div
                  className="inline-grid gap-1 items-center"
                  style={{ gridTemplateColumns: "34px repeat(24, minmax(14px, 1fr))" }}
                  onMouseLeave={() => setHoveredCell(null)}
                >
                  <div />
                  {HOURS.map((h) => (
                    <div
                      key={`hdr-${h}`}
                      className="text-[9px] text-center text-[var(--text-muted)] font-mono select-none"
                    >
                      {h % 3 === 0 ? String(h).padStart(2, "0") : ""}
                    </div>
                  ))}

                  {weekdays.map((day, dIdx) => (
                    <div key={WEEKDAY_KEYS[dIdx]} className="contents">
                      <div className="text-[10px] text-[var(--text-muted)] pr-1 select-none">{day}</div>
                      {HOURS.map((h) => {
                        const count = insights.heatmap?.[dIdx]?.[h] ?? 0;
                        return (
                          <div
                            key={`${dIdx}-${h}`}
                            data-testid={`heat-cell-${dIdx}-${h}`}
                            aria-label={`${day} ${formatHour(h)} — ${count} ${count === 1 ? t("commitSingular") : t("commitsLower")}`}
                            onMouseEnter={(e) =>
                              setHoveredCell({ dayIdx: dIdx, hour: h, count, x: e.clientX, y: e.clientY })
                            }
                            onMouseMove={(e) =>
                              setHoveredCell({ dayIdx: dIdx, hour: h, count, x: e.clientX, y: e.clientY })
                            }
                            className="h-4 min-w-[14px] rounded-[2px] border border-[var(--border-default)]/30 transition-transform hover:scale-110"
                            style={{ backgroundColor: heatCellBg(count, maxHeat) }}
                          />
                        );
                      })}
                    </div>
                  ))}
                </div>
              </div>
            </div>

            {!commitsOnly && (
              <div className="grid grid-cols-2 xl:grid-cols-1 gap-2.5">
                <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] p-3">
                  <div className="text-[10px] uppercase tracking-wider text-[var(--text-muted)]">
                    {t("churnRatioLabel")}
                  </div>
                  <div className="mt-1 text-xl font-semibold font-mono text-[var(--text-primary)]">
                    {insights.churnRatio.toFixed(2)}×
                  </div>
                  <div className="text-[10px] text-[var(--text-muted)] mt-0.5">{t("deletionsOverAdditions")}</div>
                </div>
                <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] p-3">
                  <div className="text-[10px] uppercase tracking-wider text-[var(--text-muted)]">
                    {t("avgCommitSizeLabel")}
                  </div>
                  <div className="mt-1 text-xl font-semibold font-mono text-[#58a6ff]">
                    {insights.avgCommitSize.toFixed(1)}
                  </div>
                  <div className="text-[10px] text-[var(--text-muted)] mt-0.5">{t("linesPerCommit")}</div>
                </div>
              </div>
            )}
          </div>

          {insights.commitHygiene && insights.commitHygiene.total > 0 && (
            <div
              data-testid="commit-hygiene"
              className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] px-3 py-2.5 space-y-2"
            >
              <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-semibold">
                <span>{t("commitHygieneTitle")}</span>
                <span className="text-[11px] font-mono text-[var(--text-muted)]">
                  {t("conventionalPctLabel")}: {insights.commitHygiene.conventionalPct.toFixed(1)}% (
                  {insights.commitHygiene.conventional}/{insights.commitHygiene.total})
                </span>
              </div>
              <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                {Object.entries(insights.commitHygiene.typeCounts)
                  .sort((a, b) => b[1] - a[1])
                  .slice(0, 8)
                  .map(([type, count]) => (
                    <span
                      key={type}
                      className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border border-[#1f6feb]/40 bg-[#1f6feb]/10 text-[#58a6ff] font-mono"
                    >
                      {type} <strong>{count}</strong>
                    </span>
                  ))}
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)] font-mono">
                  {t("fixupWipLabel")}: {insights.commitHygiene.fixupWip}
                </span>
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)] font-mono">
                  {t("avgSubjectLenLabel")}: {insights.commitHygiene.avgSubjectLen.toFixed(1)}
                </span>
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)] font-mono">
                  {t("longSubjectsLabel")}: {insights.commitHygiene.longSubjects}
                </span>
              </div>
            </div>
          )}

          {commitsOnly ? (
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] px-3 py-2 text-[11px]">
              <div className="flex flex-wrap items-center gap-3 font-mono text-[var(--text-primary)]">
                <span>
                  <strong className="text-[#58a6ff]">{formatCount(insights.totalCommits)}</strong>{" "}
                  <span className="font-sans text-[var(--text-muted)]">
                    {plural("commitsCountPlural", insights.totalCommits).replace(/^\d+\s*/, "")}
                  </span>
                </span>
                <span className="text-[var(--text-muted)]">·</span>
                <span>
                  <span className="font-sans text-[var(--text-muted)]">{t("peakLabel")}:</span>{" "}
                  <strong>{peakLabel}</strong>
                </span>
              </div>
              <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full border border-[#d29922]/40 bg-[#d29922]/10 text-[#d29922] text-[10px]">
                <ShieldAlert className="w-3 h-3 shrink-0" />
                {t("commitsOnlyInsightsNote")}
              </span>
            </div>
          ) : (
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] p-3 space-y-2 min-w-0">
              <div className="flex items-center gap-1.5 text-xs font-semibold">
                <FileCode2 className="w-3.5 h-3.5 text-[#f0883e]" />
                <span>{t("hotspotsTitle")}</span>
              </div>
              {insights.hotspots.length === 0 ? (
                <div className="text-[11px] text-[var(--text-muted)] py-3">{t("noHotspots")}</div>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-[11px]">
                    <thead>
                      <tr className="text-left text-[var(--text-muted)] border-b border-[var(--border-default)]">
                        <th className="pb-1.5 font-medium">{t("fileColumn")}</th>
                        <th className="pb-1.5 font-medium text-right whitespace-nowrap pl-2">{t("commitsColumn")}</th>
                        <th className="pb-1.5 font-medium text-right whitespace-nowrap pl-2">+/-</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-[var(--border-default)]/50">
                      {insights.hotspots.slice(0, 8).map((hs) => (
                        <tr key={hs.filePath}>
                          <td className="py-1.5 font-mono text-[var(--text-primary)] truncate max-w-[240px]" title={hs.filePath}>
                            {hs.filePath}
                          </td>
                          <td className="py-1.5 text-right font-mono text-[var(--text-muted)] pl-2 whitespace-nowrap">
                            {formatCount(hs.commits)}
                          </td>
                          <td className="py-1.5 text-right font-mono pl-2 whitespace-nowrap">
                            <span className="text-[#3fb950]">+{formatCount(hs.additions)}</span>{" "}
                            <span className="text-[#f85149]">-{formatCount(hs.deletions)}</span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>

            <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] p-3 space-y-2 min-w-0">
              <div className="flex items-center gap-1.5 text-xs font-semibold">
                <FolderGit2 className="w-3.5 h-3.5 text-[#3fb950]" />
                <span>{t("codeOwnershipTitle")}</span>
              </div>
              {insights.ownership.length === 0 ? (
                <div className="text-[11px] text-[var(--text-muted)] py-3">{t("noOwnership")}</div>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-[11px]">
                    <thead>
                      <tr className="text-left text-[var(--text-muted)] border-b border-[var(--border-default)]">
                        <th className="pb-1.5 font-medium">{t("directoryColumn")}</th>
                        <th className="pb-1.5 font-medium pl-2">{t("topOwnerColumn")}</th>
                        <th className="pb-1.5 font-medium text-right pl-2 whitespace-nowrap">{t("shareColumn")}</th>
                        <th className="pb-1.5 font-medium text-right pl-2 whitespace-nowrap">BF</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-[var(--border-default)]/50">
                      {insights.ownership.slice(0, 8).map((own) => (
                        <tr key={own.directory}>
                          <td className="py-1.5 font-mono text-[var(--text-primary)] truncate max-w-[160px]" title={own.directory}>
                            {own.directory}
                          </td>
                          <td className="py-1.5 pl-2 text-[var(--text-muted)] truncate max-w-[130px]" title={own.topAuthor}>
                            {own.topAuthor}
                          </td>
                          <td className="py-1.5 text-right font-mono text-[var(--text-primary)] pl-2 whitespace-nowrap">
                            {own.sharePct.toFixed(0)}%
                          </td>
                          <td className="py-1.5 text-right pl-2 whitespace-nowrap">
                            <span
                              title={t("busFactorTooltip")}
                              className={`inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full border text-[10px] font-mono ${busFactorStyle(own.busFactor)}`}
                            >
                              {own.busFactor <= 1 && <ShieldAlert className="w-2.5 h-2.5" />}
                              {own.busFactor}
                            </span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
          )}
        </div>
      )}

      {hoveredCell && (
        <div
          role="tooltip"
          className="fixed z-50 pointer-events-none rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] px-2.5 py-1.5 text-[11px] shadow-lg font-mono"
          style={{
            left: Math.min(
              typeof window !== "undefined" ? window.innerWidth - 200 : hoveredCell.x + 12,
              Math.max(8, hoveredCell.x + 12)
            ),
            top: Math.max(8, hoveredCell.y - 10),
            transform: "translateY(-100%)",
          }}
        >
          {weekdays[hoveredCell.dayIdx]} {formatHour(hoveredCell.hour)} —{" "}
          <strong>{hoveredCell.count}</strong> {hoveredCell.count === 1 ? t("commitSingular") : t("commitsLower")}
        </div>
      )}
    </section>
  );
}
