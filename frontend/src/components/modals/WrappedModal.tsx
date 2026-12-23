import { useMemo, useRef, useState } from "react";
import { toPng } from "html-to-image";
import { GitCommit, Image as ImageIcon, Loader2, Lock, Sparkles, Star, X } from "lucide-react";
import { api } from "../../api/client";
import type {
  GitHubProfile,
  GitHubProfileActivity,
  GitHubProfileRepo,
  YearRepoContribution,
} from "../../api/types";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatCount, getInitials } from "../../utils/format";
import { formatExportError } from "../../utils/exportPng";
import { useEscapeKey } from "./useEscapeKey";

interface WrappedModalProps {
  open: boolean;
  onClose: () => void;
  profile: GitHubProfile;
  year: number;
  activity: GitHubProfileActivity[];
  repos: GitHubProfileRepo[];
  topRepos?: YearRepoContribution[];
  totalContributions: number;
  longestStreak: number;
  languages: Array<{ language: string; percentage: number; color: string }>;
}

function formatPeakDate(dayBucket: string): string {
  const [y, m, d] = dayBucket.split("-").map(Number);
  if (!y || !m || !d) return dayBucket;
  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(y, m - 1, d)));
}

export function WrappedModal({
  open,
  onClose,
  profile,
  year,
  activity,
  repos,
  topRepos,
  totalContributions,
  longestStreak,
  languages,
}: WrappedModalProps) {
  const t = useT();
  const { setToast } = useAppStore();
  const language = useAppStore((s) => s.settings.language);
  const locale = language || "en";
  const posterRef = useRef<HTMLDivElement>(null);
  const [exporting, setExporting] = useState(false);
  const [avatarFailed, setAvatarFailed] = useState(false);

  useEscapeKey(open, onClose);

  const peakDay = useMemo(() => {
    let bestDay = "";
    let bestCount = 0;
    for (const a of activity) {
      if (a.commits > bestCount) {
        bestCount = a.commits;
        bestDay = a.dayBucket;
      }
    }
    return bestDay ? { date: bestDay, commits: bestCount } : null;
  }, [activity]);

  const yearStats = useMemo(() => {
    const byDay = new Map<string, number>();
    const byMonth = new Map<number, number>();
    const byWeekday = new Map<number, number>();

    for (const a of activity) {
      const commits = a.commits;
      byDay.set(a.dayBucket, (byDay.get(a.dayBucket) ?? 0) + commits);
      if (commits <= 0) continue;
      const [y, m, d] = a.dayBucket.split("-").map(Number);
      if (!y || !m || !d) continue;
      const monthIdx = m - 1;
      byMonth.set(monthIdx, (byMonth.get(monthIdx) ?? 0) + commits);
      const dow = new Date(Date.UTC(y, monthIdx, d)).getUTCDay();
      byWeekday.set(dow, (byWeekday.get(dow) ?? 0) + commits);
    }

    let activeDays = 0;
    for (const c of byDay.values()) {
      if (c > 0) activeDays += 1;
    }

    const isLeap = (year % 4 === 0 && year % 100 !== 0) || year % 400 === 0;
    const daysInYear = isLeap ? 366 : 365;

    let bestMonthIdx: number | null = null;
    let bestMonthCommits = 0;
    for (const [mIdx, count] of byMonth.entries()) {
      if (count > bestMonthCommits) {
        bestMonthCommits = count;
        bestMonthIdx = mIdx;
      }
    }
    const bestMonthLabel =
      bestMonthIdx !== null
        ? `${new Intl.DateTimeFormat(locale, { month: "short", timeZone: "UTC" }).format(
            new Date(Date.UTC(year, bestMonthIdx, 1))
          )} · ${formatCount(bestMonthCommits)}`
        : "—";

    let bestDow: number | null = null;
    let bestDowCommits = 0;
    for (const [dow, count] of byWeekday.entries()) {
      if (count > bestDowCommits) {
        bestDowCommits = count;
        bestDow = dow;
      }
    }
    // 2023-01-01 was a Sunday (UTC day 0)
    const favoriteWeekday =
      bestDow !== null
        ? new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" }).format(
            new Date(Date.UTC(2023, 0, 1 + bestDow))
          )
        : "—";

    const avgActiveDay = Math.round(totalContributions / Math.max(1, activeDays));

    return {
      activeDays,
      daysInYear,
      bestMonthLabel,
      favoriteWeekday,
      avgActiveDay,
    };
  }, [activity, year, locale, totalContributions]);

  const top3Languages = useMemo(() => languages.slice(0, 3), [languages]);

  const top3Repos = useMemo(() => {
    if (topRepos && topRepos.length > 0) {
      return [...topRepos]
        .sort((a, b) => b.commits - a.commits)
        .slice(0, 3)
        .map((r) => ({
          name: r.fullName,
          metric: formatCount(r.commits),
          isPrivate: r.isPrivate,
          isStars: false,
        }));
    }
    return [...repos]
      .sort((a, b) => b.stars - a.stars || b.forks - a.forks)
      .slice(0, 3)
      .map((r) => ({
        name: r.fullName || r.repoName,
        metric: formatCount(r.stars),
        isPrivate: r.isPrivate,
        isStars: true,
      }));
  }, [topRepos, repos]);

  if (!open) return null;

  const displayName = profile.displayName || profile.login;

  const handleExportPng = async () => {
    if (!posterRef.current || exporting) return;
    setExporting(true);
    try {
      const dataUrl = await toPng(posterRef.current, {
        width: 1200,
        height: 675,
        pixelRatio: 2,
        backgroundColor: "#0b1020",
        skipFonts: true,
        onImageErrorHandler: () => true,
      });
      const path = await api.savePNGFile(`${profile.login}-wrapped-${year}.png`, dataUrl);
      if (path) setToast(`${t("savedTo")} ${path}`);
    } catch (err) {
      setToast(formatExportError(err));
    } finally {
      setExporting(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4"
      onClick={onClose}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-[1000px] rounded-xl bg-[var(--bg-surface)] border border-[var(--border-default)] p-4 space-y-3 shadow-2xl"
      >
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Sparkles className="w-4 h-4 text-[#d2a8ff]" />
            <h2 className="text-sm font-semibold">
              GitHub {t("wrappedBtn")} {year}
            </h2>
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={exporting}
              onClick={() => void handleExportPng()}
              className="inline-flex items-center gap-1.5 text-xs font-medium px-3 py-1.5 rounded-md bg-[#1f6feb] text-white hover:bg-[#1f6feb]/90 disabled:opacity-60 cursor-pointer"
            >
              {exporting ? (
                <Loader2 className="w-3.5 h-3.5 animate-spin" />
              ) : (
                <ImageIcon className="w-3.5 h-3.5" />
              )}
              {t("exportPng")}
            </button>
            <button
              type="button"
              onClick={onClose}
              aria-label={t("close")}
              className="p-1.5 rounded hover:bg-[var(--bg-elevated)] cursor-pointer"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        {/* Responsive preview container scaling 1200x675 card */}
        <div className="overflow-x-auto rounded-lg border border-white/10 bg-[#070a14] flex justify-center">
          <div className="relative overflow-hidden" style={{ width: 960, height: 540 }}>
            <div
              ref={posterRef}
              data-testid="wrapped-poster-canvas"
              className="flex flex-col justify-between text-white select-none"
              style={{
                width: 1200,
                height: 675,
                transform: "scale(0.8)",
                transformOrigin: "top left",
                background:
                  "radial-gradient(circle at 12% 18%, rgba(56,139,253,0.35), transparent 44%), radial-gradient(circle at 86% 20%, rgba(163,113,247,0.32), transparent 42%), radial-gradient(circle at 70% 88%, rgba(46,160,67,0.28), transparent 46%), linear-gradient(135deg, #0b1020 0%, #0d1117 55%, #111827 100%)",
                padding: "44px 60px",
              }}
            >
              {/* Top Header */}
              <div className="flex items-center justify-between gap-6">
                <div className="flex items-center gap-6 min-w-0">
                  {profile.avatarUrl && !avatarFailed ? (
                    <img
                      src={profile.avatarUrl}
                      alt={displayName}
                      onError={() => setAvatarFailed(true)}
                      className="w-24 h-24 rounded-full border-2 border-white/25 object-cover shrink-0 shadow-xl"
                    />
                  ) : (
                    <div className="w-24 h-24 rounded-full border-2 border-white/25 bg-[#1f6feb]/30 text-[#79c0ff] flex items-center justify-center text-3xl font-bold shrink-0">
                      {getInitials(displayName)}
                    </div>
                  )}
                  <div className="min-w-0">
                    <div className="text-sm uppercase tracking-[0.22em] text-[#79c0ff] font-semibold">
                      GitHub {t("wrappedSubtitle")}
                    </div>
                    <div className="text-4xl font-bold tracking-tight truncate mt-1">{displayName}</div>
                    <div className="text-xl text-white/60 font-mono mt-0.5">@{profile.login}</div>
                  </div>
                </div>

                <div className="text-right shrink-0">
                  <div
                    className="text-7xl font-black tracking-tighter leading-none"
                    style={{
                      background: "linear-gradient(135deg, #79c0ff 0%, #d2a8ff 50%, #56d364 100%)",
                      WebkitBackgroundClip: "text",
                      WebkitTextFillColor: "transparent",
                    }}
                  >
                    {year}
                  </div>
                </div>
              </div>

              {/* Center Metrics */}
              <div className="grid grid-cols-3 gap-6">
                <div className="rounded-2xl border border-white/15 bg-white/[0.05] backdrop-blur-sm p-6">
                  <div className="text-xs uppercase tracking-[0.18em] text-white/60">
                    {t("totalContributions")}
                  </div>
                  <div className="text-5xl font-bold font-mono mt-2 text-[#56d364]">
                    {formatCount(totalContributions)}
                  </div>
                </div>

                <div className="rounded-2xl border border-white/15 bg-white/[0.05] backdrop-blur-sm p-6">
                  <div className="text-xs uppercase tracking-[0.18em] text-white/60">
                    {t("peakDayLabel")}
                  </div>
                  <div className="text-4xl font-bold font-mono mt-2 text-[#79c0ff]">
                    {peakDay ? formatCount(peakDay.commits) : "0"}
                  </div>
                  <div className="text-sm text-white/65 mt-1">
                    {peakDay ? formatPeakDate(peakDay.date) : "—"}
                  </div>
                </div>

                <div className="rounded-2xl border border-white/15 bg-white/[0.05] backdrop-blur-sm p-6">
                  <div className="text-xs uppercase tracking-[0.18em] text-white/60">
                    {t("longestStreakLabel")}
                  </div>
                  <div className="text-5xl font-bold font-mono mt-2 text-[#d2a8ff]">
                    {longestStreak}d
                  </div>
                </div>
              </div>

              {/* Compact 4-Column Mini Stats Strip */}
              <div className="grid grid-cols-4 gap-4" data-testid="wrapped-mini-stats">
                <div className="rounded-xl border border-white/12 bg-white/[0.04] px-4 py-3">
                  <div className="text-[11px] uppercase tracking-[0.16em] text-white/55">
                    {t("activeDaysLabel")}
                  </div>
                  <div className="text-xl font-bold font-mono mt-1 text-white">
                    {yearStats.activeDays}{" "}
                    <span className="text-sm font-normal text-white/50">
                      / {yearStats.daysInYear}
                    </span>
                  </div>
                </div>

                <div className="rounded-xl border border-white/12 bg-white/[0.04] px-4 py-3">
                  <div className="text-[11px] uppercase tracking-[0.16em] text-white/55">
                    {t("bestMonthLabel")}
                  </div>
                  <div className="text-xl font-bold font-mono mt-1 text-[#79c0ff] truncate">
                    {yearStats.bestMonthLabel}
                  </div>
                </div>

                <div className="rounded-xl border border-white/12 bg-white/[0.04] px-4 py-3">
                  <div className="text-[11px] uppercase tracking-[0.16em] text-white/55">
                    {t("favoriteWeekdayLabel")}
                  </div>
                  <div className="text-xl font-bold font-mono mt-1 text-[#d2a8ff]">
                    {yearStats.favoriteWeekday}
                  </div>
                </div>

                <div className="rounded-xl border border-white/12 bg-white/[0.04] px-4 py-3">
                  <div className="text-[11px] uppercase tracking-[0.16em] text-white/55">
                    {t("avgActiveDayLabel")}
                  </div>
                  <div className="text-xl font-bold font-mono mt-1 text-[#56d364]">
                    {formatCount(yearStats.avgActiveDay)}
                  </div>
                </div>
              </div>

              {/* Bottom: Top 3 Languages & Top 3 Repos */}
              <div className="grid grid-cols-2 gap-8">
                <div className="rounded-2xl border border-white/15 bg-white/[0.04] p-6 space-y-4">
                  <div className="text-xs uppercase tracking-[0.18em] text-white/60">
                    {t("topLanguagesLabel")}
                  </div>
                  {top3Languages.length === 0 ? (
                    <div className="text-sm text-white/50">{t("noLanguages")}</div>
                  ) : (
                    <>
                      <div className="h-4 w-full rounded-full overflow-hidden flex bg-white/10">
                        {top3Languages.map((l) => (
                          <div
                            key={l.language}
                            style={{ width: `${l.percentage}%`, backgroundColor: l.color }}
                            className="h-full"
                          />
                        ))}
                      </div>
                      <div className="flex items-center gap-6">
                        {top3Languages.map((l) => (
                          <div key={l.language} className="flex items-center gap-2 text-base">
                            <span
                              className="w-3 h-3 rounded-full shrink-0"
                              style={{ backgroundColor: l.color }}
                            />
                            <span className="font-semibold">{l.language}</span>
                            <span className="text-white/60 font-mono text-sm">{l.percentage}%</span>
                          </div>
                        ))}
                      </div>
                    </>
                  )}
                </div>

                <div className="rounded-2xl border border-white/15 bg-white/[0.04] p-6 space-y-3">
                  <div className="text-xs uppercase tracking-[0.18em] text-white/60">
                    {t("topReposYear")}
                  </div>
                  {top3Repos.length === 0 ? (
                    <div className="text-sm text-white/50">{t("noReposFound")}</div>
                  ) : (
                    <div className="space-y-2.5">
                      {top3Repos.map((r, i) => (
                        <div key={r.name} className="flex items-center justify-between gap-3 text-base">
                          <div className="flex items-center gap-2.5 min-w-0">
                            <span className="text-white/40 font-mono text-sm">#{i + 1}</span>
                            <span className="font-mono font-medium truncate">{r.name}</span>
                            {r.isPrivate && <Lock className="w-3.5 h-3.5 text-white/50 shrink-0" />}
                          </div>
                          <span
                            className={`inline-flex items-center gap-1 font-mono text-sm shrink-0 ${
                              r.isStars ? "text-[#e3b341]" : "text-[#56d364]"
                            }`}
                          >
                            {r.isStars ? (
                              <Star className="w-3.5 h-3.5" />
                            ) : (
                              <GitCommit className="w-3.5 h-3.5" />
                            )}
                            {r.metric}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </div>

              {/* Footer */}
              <div className="flex items-center justify-between text-xs text-white/45 font-mono">
                <span>{t("generatedWith")}</span>
                <span>github.com/{profile.login}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
