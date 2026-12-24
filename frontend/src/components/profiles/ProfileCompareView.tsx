import { useMemo } from "react";
import type { EChartsOption } from "echarts";
import { RefreshCw } from "lucide-react";
import type { GitHubProfileRepo } from "../../api/types";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatCount, getInitials } from "../../utils/format";
import { isDarkTheme } from "../../utils/themes";
import { EChartBox } from "../charts/EChartBox";
import { prefersReducedMotion } from "../../utils/motion";

const COMPARE_COLORS = ["#58a6ff", "#3fb950", "#d2a8ff", "#f0883e", "#f85149", "#79c0ff"];

function getTopLanguage(repos: GitHubProfileRepo[]): string {
  const counts = new Map<string, number>();
  for (const r of repos) {
    const lang = r.language?.trim();
    if (!lang) continue;
    counts.set(lang, (counts.get(lang) ?? 0) + 1);
  }
  let top = "—";
  let max = 0;
  for (const [lang, count] of counts.entries()) {
    if (count > max) {
      max = count;
      top = lang;
    }
  }
  return top;
}

export function ProfileCompareView() {
  const t = useT();
  const {
    profiles,
    selectedProfileIds,
    profileDetails,
    syncingProfileIds,
    settings,
    syncGitHubProfile,
    selectOnlyProfile,
  } = useAppStore();

  const selectedProfiles = useMemo(
    () =>
      selectedProfileIds
        .map((id) => profiles.find((p) => p.id === id))
        .filter((p): p is NonNullable<typeof p> => Boolean(p)),
    [profiles, selectedProfileIds]
  );

  const anySyncing = selectedProfiles.some((p) => Boolean(syncingProfileIds[p.id]));

  const chartOption = useMemo<EChartsOption>(() => {
    const daySet = new Set<string>();
    for (const p of selectedProfiles) {
      const detail = profileDetails[p.id];
      for (const a of detail?.activity ?? []) {
        daySet.add(a.dayBucket);
      }
    }
    const days = Array.from(daySet).sort((a, b) => a.localeCompare(b));
    const isDark = isDarkTheme(settings.theme, settings.customTheme);
    const textMuted = isDark ? "#8b949e" : "#57606a";
    const borderCol = isDark ? "#30363d" : "#d0d7de";

    return {
      color: COMPARE_COLORS,
      animationDuration: prefersReducedMotion() ? 0 : 220,
      tooltip: {
        trigger: "axis",
        backgroundColor: isDark ? "#161b22" : "#ffffff",
        borderColor: borderCol,
        textStyle: { color: isDark ? "#c9d1d9" : "#24292f", fontSize: 12 },
      },
      legend: {
        top: 0,
        textStyle: { color: textMuted, fontSize: 11 },
      },
      grid: { top: 32, right: 16, bottom: 28, left: 40 },
      xAxis: {
        type: "category",
        data: days,
        axisLine: { lineStyle: { color: borderCol } },
        axisLabel: { color: textMuted, fontSize: 10 },
      },
      yAxis: {
        type: "value",
        minInterval: 1,
        splitLine: { lineStyle: { color: borderCol, type: "dashed", opacity: 0.4 } },
        axisLabel: { color: textMuted, fontSize: 10 },
      },
      series: selectedProfiles.map((p, idx) => {
        const byDay = new Map<string, number>();
        for (const a of profileDetails[p.id]?.activity ?? []) {
          byDay.set(a.dayBucket, a.commits);
        }
        const color = COMPARE_COLORS[idx % COMPARE_COLORS.length];
        return {
          name: `@${p.login}`,
          type: "line",
          smooth: true,
          symbol: "circle",
          symbolSize: 5,
          data: days.map((d) => byDay.get(d) ?? 0),
          lineStyle: { color, width: 2 },
          itemStyle: { color },
        };
      }),
    };
  }, [selectedProfiles, profileDetails, settings.theme, settings.customTheme]);

  const handleSyncAll = () => {
    for (const p of selectedProfiles) {
      void syncGitHubProfile(p.id);
    }
  };

  if (selectedProfiles.length < 2) {
    return (
      <div className="h-full flex items-center justify-center text-sm text-[var(--text-muted)]">
        {t("selectProfilesToCompare")}
      </div>
    );
  }

  const allGitLab = selectedProfiles.every((p) => p.provider === "gitlab");
  const allGitHub = selectedProfiles.every((p) => p.provider !== "gitlab");
  const compareProviderLabel = allGitLab ? "GitLab" : allGitHub ? "GitHub" : "Git";

  return (
    <div className="space-y-5">
      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-lg font-semibold truncate">
            {selectedProfiles.map((p) => `@${p.login}`).join(" vs ")}
          </h1>
          <p className="text-xs text-[var(--text-muted)]">
            {t("compareSideBySide").replace("{count}", String(selectedProfiles.length)).replace("{provider}", compareProviderLabel)}
          </p>
        </div>

        <button
          type="button"
          onClick={handleSyncAll}
          disabled={anySyncing}
          className="inline-flex items-center gap-1.5 text-xs px-3 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff] disabled:opacity-60 cursor-pointer"
        >
          <RefreshCw className={`w-3.5 h-3.5 ${anySyncing ? "animate-spin" : ""}`} /> {t("syncAll")}
        </button>
      </section>

      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-2">
        <h2 className="text-sm font-semibold">{t("compareProfiles")}</h2>
        <EChartBox option={chartOption} className="w-full h-64" />
      </section>

      <section className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
        {selectedProfiles.map((p, idx) => {
          const detail = profileDetails[p.id];
          const color = COMPARE_COLORS[idx % COMPARE_COLORS.length];
          const topLang = getTopLanguage(detail?.repos ?? []);
          return (
            <div
              key={p.id}
              data-testid={`compare-card-${p.id}`}
              className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 flex flex-col justify-between gap-4"
            >
              <div className="space-y-3">
                <div className="flex items-center gap-3">
                  <span className="w-1.5 h-10 rounded-full shrink-0" style={{ backgroundColor: color }} />
                  {p.avatarUrl ? (
                    <img
                      src={p.avatarUrl}
                      alt={p.displayName || p.login}
                      className="w-10 h-10 rounded-full border border-[var(--border-default)] object-cover shrink-0"
                    />
                  ) : (
                    <div className="w-10 h-10 rounded-full border border-[var(--border-default)] bg-[#1f6feb]/20 text-[#58a6ff] flex items-center justify-center text-xs font-semibold shrink-0">
                      {getInitials(p.displayName || p.login)}
                    </div>
                  )}
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="text-sm font-semibold truncate">@{p.login}</span>
                      {p.provider === "gitlab" && (
                        <span className="px-1 py-0.2 text-[9px] font-semibold uppercase rounded bg-[#fc6d26]/20 text-[#fc6d26] border border-[#fc6d26]/40 shrink-0">
                          GL
                        </span>
                      )}
                      {p.isSelf && (
                        <span className="px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wider rounded-full bg-[#238636]/20 text-[#3fb950] border border-[#238636]/50">
                          {t("me")}
                        </span>
                      )}
                    </div>
                    {p.displayName && (
                      <div className="text-xs text-[var(--text-muted)] truncate">{p.displayName}</div>
                    )}
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-2 text-xs">
                  <div className="rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 p-2">
                    <div className="text-[10px] text-[var(--text-muted)]">{t("publicRepos")}</div>
                    <div className="font-semibold text-sm">{formatCount(p.publicRepos)}</div>
                  </div>
                  <div className="rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 p-2">
                    <div className="text-[10px] text-[var(--text-muted)]">{t("totalStars")}</div>
                    <div className="font-semibold text-sm">{formatCount(detail?.totalStars ?? 0)}</div>
                  </div>
                  <div className="rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 p-2">
                    <div className="text-[10px] text-[var(--text-muted)]">{t("forks")}</div>
                    <div className="font-semibold text-sm">{formatCount(detail?.totalForks ?? 0)}</div>
                  </div>
                  <div className="rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 p-2">
                    <div className="text-[10px] text-[var(--text-muted)]">{t("followersFollowing")}</div>
                    <div className="font-semibold text-sm">
                      {formatCount(p.followers)} / {formatCount(p.following)}
                    </div>
                  </div>
                  <div className="rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 p-2">
                    <div className="text-[10px] text-[var(--text-muted)]">
                      {t("recentCommitsGithub").replace(
                        /GitHub/i,
                        p.provider === "gitlab" ? "GitLab" : "GitHub"
                      )}
                    </div>
                    <div className="font-semibold text-sm text-[#58a6ff]">
                      {formatCount(detail?.recentCommits ?? 0)}
                    </div>
                  </div>
                  <div className="rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 p-2">
                    <div className="text-[10px] text-[var(--text-muted)]">{t("localTrackedCommits")}</div>
                    <div className="font-semibold text-sm text-[#3fb950]">
                      {formatCount(detail?.localCommits ?? 0)}
                    </div>
                  </div>
                </div>

                <div className="flex items-center justify-between text-xs pt-1 border-t border-[var(--border-default)]">
                  <span className="text-[var(--text-muted)]">{t("topLanguage")}</span>
                  <span className="font-medium">{topLang}</span>
                </div>
              </div>

              <button
                type="button"
                onClick={() => selectOnlyProfile(p.id)}
                className="w-full text-xs font-medium py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff] cursor-pointer"
              >
                {t("viewProfile")}
              </button>
            </div>
          );
        })}
      </section>
    </div>
  );
}
