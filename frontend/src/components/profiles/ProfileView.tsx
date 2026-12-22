import { useMemo, useState } from "react";
import type { EChartsOption } from "echarts";
import {
  AlertTriangle,
  Building2,
  ExternalLink,
  GitFork,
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
import type { GitHubProfileRepo } from "../../api/types";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatCount, formatRelativeSync, formatShortDate, getInitials } from "../../utils/format";
import { EChartBox } from "../charts/EChartBox";

type RepoFilter = "all" | "sources" | "forks" | "tracked";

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
    settings,
    syncGitHubProfile,
    updateGitHubProfileToken,
    setSelfGitHubProfile,
    removeGitHubProfile,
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
    <div className="space-y-5">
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
        <section className="lg:col-span-2 rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-2">
          <h2 className="text-sm font-semibold">{t("recentActivity")}</h2>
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
