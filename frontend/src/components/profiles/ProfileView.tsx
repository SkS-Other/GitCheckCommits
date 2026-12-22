import { useMemo, useRef, useState } from "react";
import type { EChartsOption } from "echarts";
import { toPng } from "html-to-image";
import {
  AlertTriangle,
  Building2,
  ExternalLink,
  GitFork,
  Github,
  Image as ImageIcon,
  KeyRound,
  Link as LinkIcon,
  Lock,
  MapPin,
  RefreshCw,
  Search,
  Star,
  Trash2,
} from "lucide-react";
import { api } from "../../api/client";
import type { GitHubProfileActivity, GitHubProfileRepo } from "../../api/types";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatCount, formatRelativeSync, formatShortDate, getInitials } from "../../utils/format";
import { EChartBox } from "../charts/EChartBox";
import { DeviceFlowCard } from "./DeviceFlowCard";

type RepoFilter = "all" | "sources" | "forks" | "tracked";

const DAY_MS = 86_400_000;

function parseDayUTC(dayBucket: string): number {
  const [y, m, d] = dayBucket.split("-").map(Number);
  return Date.UTC(y, (m || 1) - 1, d || 1);
}

function formatDayUTC(ms: number): string {
  return new Date(ms).toISOString().slice(0, 10);
}

interface ContributionStats {
  currentStreak: number;
  longestStreak: number;
  maxCommits: number;
  weeks: Array<Array<{ date: string; commits: number } | null>>;
}

function computeContributionStats(activity: GitHubProfileActivity[]): ContributionStats {
  if (activity.length === 0) {
    return { currentStreak: 0, longestStreak: 0, maxCommits: 0, weeks: [] };
  }

  const byDay = new Map<string, number>();
  let maxCommits = 0;
  for (const item of activity) {
    const next = (byDay.get(item.dayBucket) ?? 0) + item.commits;
    byDay.set(item.dayBucket, next);
    if (next > maxCommits) maxCommits = next;
  }

  const sortedDays = Array.from(byDay.keys()).sort((a, b) => a.localeCompare(b));
  const firstMs = parseDayUTC(sortedDays[0]);
  const lastMs = parseDayUTC(sortedDays[sortedDays.length - 1]);

  let longestStreak = 0;
  let running = 0;
  let prevActiveMs: number | null = null;
  for (const day of sortedDays) {
    const commits = byDay.get(day) ?? 0;
    const ms = parseDayUTC(day);
    if (commits > 0) {
      if (prevActiveMs !== null && ms - prevActiveMs === DAY_MS) {
        running += 1;
      } else {
        running = 1;
      }
      if (running > longestStreak) longestStreak = running;
      prevActiveMs = ms;
    } else {
      running = 0;
      prevActiveMs = null;
    }
  }

  let currentStreak = 0;
  let cursorMs = lastMs;
  if ((byDay.get(formatDayUTC(cursorMs)) ?? 0) === 0) {
    cursorMs -= DAY_MS;
  }
  while (cursorMs >= firstMs) {
    if ((byDay.get(formatDayUTC(cursorMs)) ?? 0) > 0) {
      currentStreak += 1;
      cursorMs -= DAY_MS;
    } else {
      break;
    }
  }

  // Build Sunday-aligned weeks grid
  const startDow = new Date(firstMs).getUTCDay();
  const gridStartMs = firstMs - startDow * DAY_MS;
  const endDow = new Date(lastMs).getUTCDay();
  const gridEndMs = lastMs + (6 - endDow) * DAY_MS;

  const weeks: Array<Array<{ date: string; commits: number } | null>> = [];
  let currentWeek: Array<{ date: string; commits: number } | null> = [];
  for (let ms = gridStartMs; ms <= gridEndMs; ms += DAY_MS) {
    if (ms < firstMs || ms > lastMs) {
      currentWeek.push(null);
    } else {
      const date = formatDayUTC(ms);
      currentWeek.push({ date, commits: byDay.get(date) ?? 0 });
    }
    if (currentWeek.length === 7) {
      weeks.push(currentWeek);
      currentWeek = [];
    }
  }
  if (currentWeek.length > 0) {
    while (currentWeek.length < 7) currentWeek.push(null);
    weeks.push(currentWeek);
  }

  return { currentStreak, longestStreak, maxCommits, weeks };
}

function heatmapCellColor(commits: number, maxCommits: number): string {
  if (commits <= 0) return "var(--bg-elevated)";
  if (maxCommits <= 4) {
    if (commits === 1) return "#0e4429";
    if (commits === 2) return "#006d32";
    if (commits === 3) return "#26a641";
    return "#39d353";
  }
  const ratio = commits / maxCommits;
  if (ratio <= 0.25) return "#0e4429";
  if (ratio <= 0.5) return "#006d32";
  if (ratio <= 0.75) return "#26a641";
  return "#39d353";
}

const LANG_COLORS = ["#58a6ff", "#3fb950", "#d2a8ff", "#f0883e", "#f85149", "#79c0ff", "#e3b341", "#8b949e"];

function computeLanguageStats(repos: GitHubProfileRepo[]) {
  const counts = new Map<string, number>();
  let total = 0;
  for (const r of repos) {
    const lang = r.language?.trim();
    if (!lang) continue;
    counts.set(lang, (counts.get(lang) ?? 0) + 1);
    total += 1;
  }
  const sorted = Array.from(counts.entries())
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .map(([language, count], idx) => ({
      language,
      count,
      percentage: total > 0 ? Math.round((count / total) * 1000) / 10 : 0,
      color: LANG_COLORS[idx % LANG_COLORS.length],
    }));
  return { total, items: sorted };
}

export function ProfileView() {
  const t = useT();
  const {
    profiles,
    selectedProfileIds,
    profileDetails,
    syncingProfileIds,
    deviceFlow,
    deviceFlowBusy,
    settings,
    syncGitHubProfile,
    updateGitHubProfileToken,
    setSelfGitHubProfile,
    removeGitHubProfile,
    startGitHubDeviceFlow,
    refreshRepos,
    selectOnlyRepo,
    setToast,
  } = useAppStore();

  const [repoFilter, setRepoFilter] = useState<RepoFilter>("all");
  const [searchText, setSearchText] = useState("");
  const [trackingRepoUrl, setTrackingRepoUrl] = useState<string | null>(null);
  const [avatarFailed, setAvatarFailed] = useState(false);
  const [editingToken, setEditingToken] = useState(false);
  const [tokenDraft, setTokenDraft] = useState("");
  const [savingToken, setSavingToken] = useState(false);
  const [exportingPng, setExportingPng] = useState(false);
  const profileRef = useRef<HTMLDivElement>(null);

  const activeProfileId = selectedProfileIds[0];
  const profile = profiles.find((p) => p.id === activeProfileId);
  const detail = profile ? profileDetails[profile.id] : undefined;
  const syncing = profile ? Boolean(syncingProfileIds[profile.id]) : false;

  const activityOption = useMemo<EChartsOption>(() => {
    const sorted = [...(detail?.activity ?? [])].sort((a, b) => a.dayBucket.localeCompare(b.dayBucket));
    const isDark = settings.theme === "dark";
    const textMuted = isDark ? "#8b949e" : "#57606a";
    const borderCol = isDark ? "#30363d" : "#d0d7de";
    return {
      tooltip: {
        trigger: "axis",
        backgroundColor: isDark ? "#161b22" : "#ffffff",
        borderColor: borderCol,
        textStyle: { color: isDark ? "#c9d1d9" : "#24292f", fontSize: 12 },
      },
      grid: { top: 20, right: 16, bottom: 28, left: 40 },
      xAxis: {
        type: "category",
        data: sorted.map((d) => d.dayBucket),
        axisLine: { lineStyle: { color: borderCol } },
        axisLabel: { color: textMuted, fontSize: 10 },
      },
      yAxis: {
        type: "value",
        minInterval: 1,
        splitLine: { lineStyle: { color: borderCol, type: "dashed", opacity: 0.4 } },
        axisLabel: { color: textMuted, fontSize: 10 },
      },
      series: [
        {
          name: "Commits",
          type: "bar",
          data: sorted.map((d) => d.commits),
          itemStyle: { color: "#1f6feb", borderRadius: [3, 3, 0, 0] },
          barMaxWidth: 24,
        },
        {
          name: "Trend",
          type: "line",
          smooth: true,
          symbol: "circle",
          symbolSize: 4,
          data: sorted.map((d) => d.commits),
          lineStyle: { color: "#58a6ff", width: 2 },
          itemStyle: { color: "#58a6ff" },
        },
      ],
    };
  }, [detail?.activity, settings.theme]);

  const languages = useMemo(() => computeLanguageStats(detail?.repos ?? []), [detail?.repos]);

  const contributionStats = useMemo(
    () => computeContributionStats(detail?.activity ?? []),
    [detail?.activity]
  );

  const filteredRepos = useMemo(() => {
    const q = searchText.trim().toLowerCase();
    return (detail?.repos ?? []).filter((r) => {
      if (repoFilter === "sources" && r.isFork) return false;
      if (repoFilter === "forks" && !r.isFork) return false;
      if (repoFilter === "tracked" && r.trackedRepoId == null) return false;
      if (q) {
        const hay = `${r.repoName} ${r.fullName} ${r.description} ${r.language}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }, [detail?.repos, repoFilter, searchText]);

  const handleTrackRepo = async (repo: GitHubProfileRepo) => {
    if (!profile) return;
    setTrackingRepoUrl(repo.cloneUrl);
    try {
      const added = await api.trackGitHubProfileRepo(profile.id, repo.cloneUrl, repo.repoName);
      await refreshRepos();
      setToast(`Tracking ${repo.repoName}`);
      void api.syncRepo(added.id).catch((err) => setToast(String(err)));
    } catch (err) {
      setToast(String(err));
    } finally {
      setTrackingRepoUrl(null);
    }
  };

  const handleSaveToken = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!profile) return;
    setSavingToken(true);
    try {
      await updateGitHubProfileToken(profile.id, tokenDraft.trim());
      setEditingToken(false);
      setTokenDraft("");
    } finally {
      setSavingToken(false);
    }
  };

  const handleExportPng = async () => {
    if (!profile || !profileRef.current) return;
    setExportingPng(true);
    try {
      const dataUrl = await toPng(profileRef.current, {
        pixelRatio: 2,
        backgroundColor: settings.theme === "dark" ? "#0d1117" : "#ffffff",
      });
      const path = await api.savePNGFile(`${profile.login}-profile.png`, dataUrl);
      if (path) setToast(`${t("savedTo")} ${path}`);
    } catch (err) {
      setToast(String(err));
    } finally {
      setExportingPng(false);
    }
  };

  if (!profile) {
    return (
      <div className="h-full flex items-center justify-center text-sm text-[var(--text-muted)]">
        Select a GitHub profile from the sidebar.
      </div>
    );
  }

  const displayName = profile.displayName || profile.login;
  const blogHref =
    profile.blog && !/^https?:\/\//i.test(profile.blog) ? `https://${profile.blog}` : profile.blog;
  const filterCounts = {
    all: detail?.repos.length ?? 0,
    sources: (detail?.repos ?? []).filter((r) => !r.isFork).length,
    forks: (detail?.repos ?? []).filter((r) => r.isFork).length,
    tracked: (detail?.repos ?? []).filter((r) => r.trackedRepoId != null).length,
  };

  return (
    <div ref={profileRef} className="space-y-5">
      {/* Header Card */}
      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-5">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="flex items-start gap-4 min-w-0">
            {profile.avatarUrl && !avatarFailed ? (
              <img
                src={profile.avatarUrl}
                alt={displayName}
                onError={() => setAvatarFailed(true)}
                className="w-16 h-16 rounded-full border border-[var(--border-default)] object-cover shrink-0"
              />
            ) : (
              <div className="w-16 h-16 rounded-full border border-[var(--border-default)] bg-[#1f6feb]/20 text-[#58a6ff] flex items-center justify-center text-lg font-semibold shrink-0">
                {getInitials(displayName)}
              </div>
            )}

            <div className="min-w-0 space-y-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <h1 className="text-lg font-semibold truncate">{displayName}</h1>
                <span className="text-sm text-[var(--text-muted)]">@{profile.login}</span>
                {profile.isSelf ? (
                  <span className="px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded-full bg-[#238636]/20 text-[#3fb950] border border-[#238636]/50">
                    {t("me")}
                  </span>
                ) : (
                  <button
                    type="button"
                    onClick={() => void setSelfGitHubProfile(profile.id)}
                    className="inline-flex items-center gap-1 px-2 py-0.5 text-[11px] rounded-full border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:border-[#58a6ff] cursor-pointer"
                  >
                    <Star className="w-3 h-3" /> {t("setAsMyProfile")}
                  </button>
                )}
                {profile.hasToken && (
                  <span className="inline-flex items-center gap-1 px-2 py-0.5 text-[10px] font-medium rounded-full bg-[#1f6feb]/15 text-[#58a6ff] border border-[#1f6feb]/40">
                    <KeyRound className="w-2.5 h-2.5" /> {t("tokenConnected")}
                  </span>
                )}
              </div>

              {profile.bio && <p className="text-xs text-[var(--text-primary)] max-w-2xl">{profile.bio}</p>}

              <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-[var(--text-muted)]">
                {profile.company && (
                  <span className="inline-flex items-center gap-1">
                    <Building2 className="w-3.5 h-3.5" /> {profile.company}
                  </span>
                )}
                {profile.location && (
                  <span className="inline-flex items-center gap-1">
                    <MapPin className="w-3.5 h-3.5" /> {profile.location}
                  </span>
                )}
                {profile.blog && (
                  <a
                    href={blogHref}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-1 text-[#58a6ff] hover:underline"
                  >
                    <LinkIcon className="w-3.5 h-3.5" /> {profile.blog}
                  </a>
                )}
                <span>{t("syncedLabel")} {formatRelativeSync(profile.lastSyncedAt)}</span>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            {profile.htmlUrl && (
              <a
                href={profile.htmlUrl}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff]"
              >
                <ExternalLink className="w-3.5 h-3.5" /> GitHub
              </a>
            )}
            {!profile.hasToken && (
              <button
                type="button"
                disabled={deviceFlowBusy}
                onClick={() => void startGitHubDeviceFlow()}
                className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1.5 rounded-md bg-[#238636] text-white hover:bg-[#238636]/90 disabled:opacity-50 cursor-pointer"
              >
                <Github className="w-3.5 h-3.5" /> {t("signInWithGitHub")}
              </button>
            )}
            <button
              type="button"
              onClick={() => {
                setEditingToken((v) => !v);
                setTokenDraft("");
              }}
              className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff] cursor-pointer"
            >
              <KeyRound className="w-3.5 h-3.5" /> {profile.hasToken ? t("updateToken") : t("connectToken")}
            </button>
            <button
              type="button"
              onClick={() => void handleExportPng()}
              disabled={exportingPng}
              className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff] disabled:opacity-60 cursor-pointer"
            >
              <ImageIcon className="w-3.5 h-3.5" /> {t("exportPng")}
            </button>
            <button
              type="button"
              onClick={() => void syncGitHubProfile(profile.id)}
              disabled={syncing}
              className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff] disabled:opacity-60 cursor-pointer"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${syncing ? "animate-spin" : ""}`} /> {t("refresh")}
            </button>
            <button
              type="button"
              onClick={() => void removeGitHubProfile(profile.id)}
              className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md border border-[var(--border-default)] text-[#f85149] hover:border-[#f85149]/70 hover:bg-[#f85149]/10 cursor-pointer"
            >
              <Trash2 className="w-3.5 h-3.5" /> {t("remove")}
            </button>
          </div>
        </div>

        {editingToken && (
          <form
            onSubmit={(e) => void handleSaveToken(e)}
            className="mt-4 pt-3 border-t border-[var(--border-default)] space-y-1.5"
          >
            <div className="flex flex-wrap items-center gap-2">
              <input
                type="password"
                value={tokenDraft}
                onChange={(e) => setTokenDraft(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Escape") {
                    setEditingToken(false);
                    setTokenDraft("");
                  }
                }}
                placeholder={t("tokenPlaceholder")}
                aria-label={t("tokenPlaceholder")}
                autoFocus
                className="flex-1 min-w-[200px] text-xs px-2.5 py-1.5 rounded-md bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
              />
              <button
                type="submit"
                disabled={savingToken}
                className="text-xs font-medium px-3 py-1.5 rounded-md bg-[#238636] text-white hover:bg-[#238636]/90 disabled:opacity-50 cursor-pointer"
              >
                {t("save")}
              </button>
              <button
                type="button"
                onClick={() => {
                  setEditingToken(false);
                  setTokenDraft("");
                }}
                className="text-xs px-3 py-1.5 rounded-md border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
              >
                {t("cancel")}
              </button>
            </div>
            <p className="text-[11px] text-[var(--text-muted)]">{t("tokenHint")}</p>
          </form>
        )}
      </section>

      {deviceFlow && <DeviceFlowCard />}

      {profile.lastError && (
        <div className="rounded-lg border border-[#f85149]/60 bg-[#f85149]/10 px-4 py-3 flex items-center gap-2 text-xs text-[#f85149]">
          <AlertTriangle className="w-4 h-4 shrink-0" />
          <span>{profile.lastError}</span>
        </div>
      )}

      {/* KPI Row */}
      <section className="grid grid-cols-2 md:grid-cols-5 gap-3">
        <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">{t("publicRepos")}</div>
          <div className="mt-1 text-xl font-semibold">{formatCount(profile.publicRepos)}</div>
        </div>
        <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">{t("totalStars")}</div>
          <div className="mt-1 text-xl font-semibold">{formatCount(detail?.totalStars ?? 0)}</div>
        </div>
        <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">{t("followersFollowing")}</div>
          <div className="mt-1 text-xl font-semibold">
            {formatCount(profile.followers)} / {formatCount(profile.following)}
          </div>
        </div>
        <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">{t("recentCommitsGithub")}</div>
          <div className="mt-1 text-xl font-semibold text-[#58a6ff]">{formatCount(detail?.recentCommits ?? 0)}</div>
        </div>
        <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">{t("localTrackedCommits")}</div>
          <div className="mt-1 text-xl font-semibold text-[#3fb950]">{formatCount(detail?.localCommits ?? 0)}</div>
        </div>
      </section>

      {/* Activity Chart & Languages */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <section className="lg:col-span-2 rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="text-sm font-semibold">{t("recentActivity")}</h2>
            {detail && detail.activity.length > 0 && (
              <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                <span className="px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)]">
                  Current streak:{" "}
                  <strong className="text-[var(--text-primary)]">{contributionStats.currentStreak}d</strong>
                </span>
                <span className="px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)]">
                  Longest streak:{" "}
                  <strong className="text-[var(--text-primary)]">{contributionStats.longestStreak}d</strong>
                </span>
              </div>
            )}
          </div>
          {detail && detail.activity.length > 14 && (
            <div className="overflow-x-auto pb-1">
              <div
                data-testid="contribution-heatmap"
                className="inline-grid grid-flow-col gap-1"
                style={{ gridTemplateRows: "repeat(7, minmax(0, 1fr))" }}
              >
                {contributionStats.weeks.map((week, wIdx) =>
                  week.map((cell, dIdx) =>
                    cell ? (
                      <div
                        key={`${wIdx}-${dIdx}`}
                        title={`${cell.date}: ${cell.commits} contributions`}
                        className="w-2.5 h-2.5 rounded-[2px]"
                        style={{ backgroundColor: heatmapCellColor(cell.commits, contributionStats.maxCommits) }}
                      />
                    ) : (
                      <div key={`${wIdx}-${dIdx}`} className="w-2.5 h-2.5" />
                    )
                  )
                )}
              </div>
            </div>
          )}
          {detail && detail.activity.length > 0 ? (
            <EChartBox option={activityOption} className="w-full h-56" />
          ) : (
            <div className="h-56 flex items-center justify-center text-xs text-[var(--text-muted)]">
              {t("noRecentActivity")}
            </div>
          )}
        </section>

        <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-3">
          <h2 className="text-sm font-semibold">{t("languages")}</h2>
          {languages.items.length === 0 ? (
            <div className="text-xs text-[var(--text-muted)] py-8 text-center">{t("noLanguages")}</div>
          ) : (
            <>
              <div className="h-2.5 w-full rounded-full overflow-hidden flex bg-[var(--bg-elevated)]">
                {languages.items.map((l) => (
                  <div
                    key={l.language}
                    style={{ width: `${l.percentage}%`, backgroundColor: l.color }}
                    title={`${l.language}: ${l.percentage}%`}
                  />
                ))}
              </div>
              <div className="flex flex-wrap gap-1.5">
                {languages.items.slice(0, 10).map((l) => (
                  <span
                    key={l.language}
                    className="inline-flex items-center gap-1.5 text-[11px] px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)]/60"
                  >
                    <span className="w-2 h-2 rounded-full" style={{ backgroundColor: l.color }} />
                    <span>{l.language}</span>
                    <span className="text-[var(--text-muted)]">{l.percentage}%</span>
                  </span>
                ))}
              </div>
            </>
          )}
        </section>
      </div>

      {/* Repositories List */}
      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-1.5">
            <h2 className="text-sm font-semibold mr-2">{t("repositories")}</h2>
            {(["all", "sources", "forks", "tracked"] as RepoFilter[]).map((f) => {
              const active = repoFilter === f;
              const label =
                f === "all" ? t("all") : f === "sources" ? t("sources") : f === "forks" ? t("forks") : t("tracked");
              return (
                <button
                  key={f}
                  type="button"
                  onClick={() => setRepoFilter(f)}
                  className={`text-xs px-2.5 py-1 rounded-full border cursor-pointer ${
                    active
                      ? "border-[#1f6feb] bg-[#1f6feb]/20 text-[#58a6ff]"
                      : "border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                  }`}
                >
                  {label} ({filterCounts[f]})
                </button>
              );
            })}
          </div>

          <div className="relative w-56">
            <Search className="w-3.5 h-3.5 text-[var(--text-muted)] absolute left-2.5 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              placeholder={t("filterReposPlaceholder")}
              className="w-full text-xs pl-8 pr-2.5 py-1.5 rounded-md bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
            />
          </div>
        </div>

        {filteredRepos.length === 0 ? (
          <div className="py-8 text-center text-xs text-[var(--text-muted)]">{t("noReposFound")}</div>
        ) : (
          <div className="divide-y divide-[var(--border-default)]">
            {filteredRepos.map((r) => (
              <div key={r.fullName || r.repoName} className="py-3 flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    {r.htmlUrl ? (
                      <a
                        href={r.htmlUrl}
                        target="_blank"
                        rel="noreferrer"
                        className="text-sm font-medium text-[#58a6ff] hover:underline truncate"
                      >
                        {r.fullName || r.repoName}
                      </a>
                    ) : (
                      <span className="text-sm font-medium truncate">{r.fullName || r.repoName}</span>
                    )}
                    {r.isPrivate && (
                      <span className="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.5 rounded-full border border-[var(--border-default)] text-[var(--text-muted)]">
                        <Lock className="w-2.5 h-2.5" /> {t("privateBadge")}
                      </span>
                    )}
                    {r.isFork && (
                      <span className="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.5 rounded-full border border-[var(--border-default)] text-[var(--text-muted)]">
                        <GitFork className="w-2.5 h-2.5" /> {t("forkBadge")}
                      </span>
                    )}
                  </div>

                  {r.description && <p className="text-xs text-[var(--text-muted)] line-clamp-2">{r.description}</p>}

                  <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-[var(--text-muted)]">
                    {r.language && <span>{r.language}</span>}
                    <span className="inline-flex items-center gap-1">
                      <Star className="w-3 h-3" /> {formatCount(r.stars)}
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <GitFork className="w-3 h-3" /> {formatCount(r.forks)}
                    </span>
                    {r.pushedAt && <span>Pushed {formatShortDate(r.pushedAt)}</span>}
                  </div>
                </div>

                <div className="shrink-0">
                  {r.trackedRepoId != null ? (
                    <button
                      type="button"
                      onClick={() => selectOnlyRepo(r.trackedRepoId!)}
                      className="text-xs font-medium px-3 py-1.5 rounded-md border border-[#238636]/70 bg-[#238636]/20 text-[#3fb950] hover:bg-[#238636]/30 cursor-pointer"
                    >
                      {t("tracked")} ({r.localCommits})
                    </button>
                  ) : (
                    <button
                      type="button"
                      disabled={trackingRepoUrl === r.cloneUrl}
                      onClick={() => void handleTrackRepo(r)}
                      className="text-xs font-medium px-3 py-1.5 rounded-md bg-[#1f6feb] text-white hover:bg-[#1f6feb]/90 disabled:opacity-60 cursor-pointer"
                    >
                      {trackingRepoUrl === r.cloneUrl ? "Tracking..." : t("track")}
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
