import { useEffect, useMemo, useRef, useState } from "react";
import type { EChartsOption } from "echarts";
import { toPng } from "html-to-image";
import {
  AlertTriangle,
  Building2,
  ChevronDown,
  ChevronRight,
  ExternalLink,
  GitFork,
  Image as ImageIcon,
  KeyRound,
  Link as LinkIcon,
  Loader2,
  Lock,
  MapPin,
  RefreshCw,
  Search,
  Sparkles,
  Star,
  Trash2,
  X,
} from "lucide-react";
import { api } from "../../api/client";
import type { CloneMode, GitHubProfileActivity, GitHubProfileRepo, YearActivityPayload } from "../../api/types";
import { usePlural, useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatCount, formatRelativeSync, formatShortDate, getInitials } from "../../utils/format";
import { openExternalUrl, getPatCreationUrl } from "../../utils/openExternal";
import { isDarkTheme } from "../../utils/themes";
import { prefersReducedMotion } from "../../utils/motion";
import { EChartBox } from "../charts/EChartBox";
import { DateRangePicker } from "../common/DateRangePicker";
import { WrappedModal } from "../modals/WrappedModal";
import { DeviceFlowCard } from "./DeviceFlowCard";
import { GitHubIcon } from "../common/GitHubIcon";

type OwnershipFilter = "all" | "mine" | "other";
type RepoFilter = "all" | "sources" | "forks" | "private" | "tracked";
type RepoSort = "stars" | "pushed" | "name" | "forks";

const DAY_MS = 86_400_000;

function parseDayUTC(dayBucket: string): number {
  const [y, m, d] = dayBucket.split("-").map(Number);
  return Date.UTC(y, (m || 1) - 1, d || 1);
}

function formatDayUTC(ms: number): string {
  return new Date(ms).toISOString().slice(0, 10);
}

function formatTooltipDate(dayBucket: string, locale = "en-US"): string {
  const ms = parseDayUTC(dayBucket);
  return new Intl.DateTimeFormat(locale, {
    weekday: "short",
    month: "short",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(ms));
}

function formatCompactRange(from: string, to: string): string {
  const f = from.split("-");
  const t = to.split("-");
  if (f.length !== 3 || t.length !== 3) return `${from} – ${to}`;
  if (from === to) {
    return `${f[2]}.${f[1]}.${f[0]}`;
  }
  if (f[0] === t[0]) {
    return `${f[2]}.${f[1]} – ${t[2]}.${t[1]}.${t[0]}`;
  }
  return `${f[2]}.${f[1]}.${f[0]} – ${t[2]}.${t[1]}.${t[0]}`;
}

function formatStreakRange(start: string | null, end: string | null, locale: string): string | undefined {
  if (!start || !end) return undefined;
  const fmt = new Intl.DateTimeFormat(locale, {
    month: "short",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  });
  const startLabel = fmt.format(new Date(parseDayUTC(start)));
  if (start === end) return startLabel;
  const endLabel = fmt.format(new Date(parseDayUTC(end)));
  return `${startLabel} → ${endLabel}`;
}

function repoPushedDay(pushedAt: number | null | undefined): string | null {
  if (!pushedAt || pushedAt <= 0) return null;
  return formatDayUTC(pushedAt * 1000);
}

function repoOwner(repo: GitHubProfileRepo): string {
  const full = repo.fullName || "";
  if (!full.includes("/")) return "";
  return full.split("/")[0].trim().toLowerCase();
}

function getCssVar(name: string, fallback: string): string {
  if (typeof window === "undefined" || typeof document === "undefined") return fallback;
  const val = window.getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  return val || fallback;
}

interface ContributionStats {
  currentStreak: number;
  currentStreakStart: string | null;
  currentStreakEnd: string | null;
  longestStreak: number;
  longestStreakStart: string | null;
  longestStreakEnd: string | null;
  maxCommits: number;
  weeks: Array<Array<{ date: string; commits: number } | null>>;
}

function computeContributionStats(activity: GitHubProfileActivity[]): ContributionStats {
  if (activity.length === 0) {
    return {
      currentStreak: 0,
      currentStreakStart: null,
      currentStreakEnd: null,
      longestStreak: 0,
      longestStreakStart: null,
      longestStreakEnd: null,
      maxCommits: 0,
      weeks: [],
    };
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
  let longestStreakStart: string | null = null;
  let longestStreakEnd: string | null = null;
  let running = 0;
  let runningStart: string | null = null;
  let prevActiveMs: number | null = null;
  for (const day of sortedDays) {
    const commits = byDay.get(day) ?? 0;
    const ms = parseDayUTC(day);
    if (commits > 0) {
      if (prevActiveMs !== null && ms - prevActiveMs === DAY_MS) {
        running += 1;
      } else {
        running = 1;
        runningStart = day;
      }
      if (running > longestStreak) {
        longestStreak = running;
        longestStreakStart = runningStart;
        longestStreakEnd = day;
      }
      prevActiveMs = ms;
    } else {
      running = 0;
      runningStart = null;
      prevActiveMs = null;
    }
  }

  let currentStreak = 0;
  let currentStreakStart: string | null = null;
  let currentStreakEnd: string | null = null;
  let cursorMs = lastMs;
  if ((byDay.get(formatDayUTC(cursorMs)) ?? 0) === 0) {
    cursorMs -= DAY_MS;
  }
  while (cursorMs >= firstMs) {
    const day = formatDayUTC(cursorMs);
    if ((byDay.get(day) ?? 0) > 0) {
      currentStreak += 1;
      if (currentStreakEnd === null) currentStreakEnd = day;
      currentStreakStart = day;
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

  return {
    currentStreak,
    currentStreakStart,
    currentStreakEnd,
    longestStreak,
    longestStreakStart,
    longestStreakEnd,
    maxCommits,
    weeks,
  };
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
  const plural = usePlural();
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
    startGitLabDeviceFlow,
    refreshRepos,
    selectOnlyRepo,
    setToast,
  } = useAppStore();
  const locale = settings.language || "en";

  const [ownershipFilter, setOwnershipFilter] = useState<OwnershipFilter>("all");
  const [repoFilter, setRepoFilter] = useState<RepoFilter>("all");
  const [sortBy, setSortBy] = useState<RepoSort>("pushed");
  const [selectedLanguage, setSelectedLanguage] = useState<string | null>(null);
  const [hoveredLangState, setHoveredLangState] = useState<{ card: "period" | "all"; language: string } | null>(null);
  const [expandedLangCards, setExpandedLangCards] = useState<Record<"period" | "all", boolean>>({
    period: false,
    all: false,
  });
  const [selectedYear, setSelectedYear] = useState<string>("all");
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [selectedDay, setSelectedDay] = useState<string | null>(null);
  const [hoveredCell, setHoveredCell] = useState<{ date: string; commits: number; x: number; y: number } | null>(null);
  const [searchText, setSearchText] = useState("");
  const [trackingRepoUrl, setTrackingRepoUrl] = useState<string | null>(null);
  const [trackMenuRepoUrl, setTrackMenuRepoUrl] = useState<string | null>(null);
  const [avatarFailed, setAvatarFailed] = useState(false);
  const [avatarDataUrl, setAvatarDataUrl] = useState<string | null>(null);
  const [editingToken, setEditingToken] = useState(false);
  const [tokenDraft, setTokenDraft] = useState("");
  const [savingToken, setSavingToken] = useState(false);
  const [exportingPng, setExportingPng] = useState(false);
  const [yearCache, setYearCache] = useState<Record<string, YearActivityPayload>>({});
  const [loadingYearKey, setLoadingYearKey] = useState<string | null>(null);
  const [rangeCache, setRangeCache] = useState<Record<string, YearActivityPayload>>({});
  const [loadingRangeKey, setLoadingRangeKey] = useState<string | null>(null);
  const [topReposOpen, setTopReposOpen] = useState(true);
  const [wrappedOpen, setWrappedOpen] = useState(false);
  const profileRef = useRef<HTMLDivElement>(null);
  const trackMenuRef = useRef<HTMLDivElement>(null);
  const inFlightYearRef = useRef<Set<string>>(new Set());
  const inFlightRangeRef = useRef<Set<string>>(new Set());

  const activeProfileId = selectedProfileIds[0];
  const profile = profiles.find((p) => p.id === activeProfileId);
  const detail = profile ? profileDetails[profile.id] : undefined;
  const syncing = profile ? Boolean(syncingProfileIds[profile.id]) : false;

  useEffect(() => {
    setAvatarFailed(false);
    setAvatarDataUrl(null);
    if (!profile?.avatarUrl) return;
    if (typeof api.fetchImageDataURL !== "function") return;
    let cancelled = false;
    void api
      .fetchImageDataURL(profile.avatarUrl)
      .then((dataUrl) => {
        if (!cancelled && dataUrl) setAvatarDataUrl(dataUrl);
      })
      .catch(() => {
        // Fall back silently to remote avatarUrl
      });
    return () => {
      cancelled = true;
    };
  }, [profile?.avatarUrl]);

  useEffect(() => {
    if (!trackMenuRepoUrl) return;
    const onPointerDown = (e: MouseEvent) => {
      if (trackMenuRef.current && !trackMenuRef.current.contains(e.target as Node)) {
        setTrackMenuRepoUrl(null);
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setTrackMenuRepoUrl(null);
    };
    window.addEventListener("mousedown", onPointerDown);
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("mousedown", onPointerDown);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [trackMenuRepoUrl]);

  const hasCustomRange = Boolean(dateFrom && dateTo);
  const activeRangeKey =
    profile && hasCustomRange ? `${profile.id}:${dateFrom}:${dateTo}` : null;
  const activeRangeData = activeRangeKey ? rangeCache[activeRangeKey] : undefined;

  const activeYearKey = profile && selectedYear !== "all" ? `${profile.id}:${selectedYear}` : null;
  const activeYearData = activeYearKey ? yearCache[activeYearKey] : undefined;

  const activePeriodData = hasCustomRange ? activeRangeData : activeYearData;
  const activePeriodLabel = hasCustomRange ? formatCompactRange(dateFrom, dateTo) : selectedYear;

  useEffect(() => {
    if (!profile || !profile.hasToken || !hasCustomRange || !activeRangeKey) return;
    if (rangeCache[activeRangeKey] || inFlightRangeRef.current.has(activeRangeKey)) return;
    if (typeof api.fetchGitHubRangeActivity !== "function") return;
    inFlightRangeRef.current.add(activeRangeKey);
    setLoadingRangeKey(activeRangeKey);
    void api
      .fetchGitHubRangeActivity(profile.id, dateFrom, dateTo)
      .then((payload) => {
        setRangeCache((prev) => ({ ...prev, [activeRangeKey]: payload }));
      })
      .catch((err) => {
        setToast(String(err));
      })
      .finally(() => {
        inFlightRangeRef.current.delete(activeRangeKey);
        setLoadingRangeKey((curr) => (curr === activeRangeKey ? null : curr));
      });
  }, [profile, hasCustomRange, activeRangeKey, dateFrom, dateTo, rangeCache, setToast]);

  const wrappedYear =
    selectedYear !== "all" ? Number(selectedYear) : new Date().getUTCFullYear();
  const prevYear = wrappedYear - 1;
  const wrappedYearKey = profile ? `${profile.id}:${wrappedYear}` : null;
  const prevYearKey = profile ? `${profile.id}:${prevYear}` : null;
  const wrappedYearData = wrappedYearKey ? yearCache[wrappedYearKey] : undefined;
  const prevYearTotal = prevYearKey ? (yearCache[prevYearKey]?.total ?? null) : null;

  useEffect(() => {
    if (!wrappedOpen || !profile || !profile.hasToken) return;
    if (wrappedYearKey && !yearCache[wrappedYearKey] && !inFlightYearRef.current.has(wrappedYearKey)) {
      inFlightYearRef.current.add(wrappedYearKey);
      setLoadingYearKey(wrappedYearKey);
      void api
        .fetchGitHubYearActivity(profile.id, wrappedYear)
        .then((payload) => {
          setYearCache((prev) => ({ ...prev, [wrappedYearKey]: payload }));
        })
        .catch((err) => {
          setToast(String(err));
        })
        .finally(() => {
          inFlightYearRef.current.delete(wrappedYearKey);
          setLoadingYearKey((curr) => (curr === wrappedYearKey ? null : curr));
        });
    }
    if (prevYearKey && !yearCache[prevYearKey] && !inFlightYearRef.current.has(prevYearKey)) {
      inFlightYearRef.current.add(prevYearKey);
      void api
        .fetchGitHubYearActivity(profile.id, prevYear)
        .then((payload) => {
          setYearCache((prev) => ({ ...prev, [prevYearKey]: payload }));
        })
        .catch(() => {
          // Best-effort previous year fetch for Wrapped comparison
        })
        .finally(() => {
          inFlightYearRef.current.delete(prevYearKey);
        });
    }
  }, [wrappedOpen, profile, wrappedYear, prevYear, wrappedYearKey, prevYearKey, yearCache, setToast]);

  const availableYears = useMemo(() => {
    const counts = new Map<string, Set<string>>();
    for (const item of detail?.activity ?? []) {
      if (item.dayBucket.length >= 4) {
        const yr = item.dayBucket.slice(0, 4);
        let set = counts.get(yr);
        if (!set) {
          set = new Set<string>();
          counts.set(yr, set);
        }
        set.add(item.dayBucket);
      }
    }
    const currentYr = new Date().getUTCFullYear();
    const createdYr =
      profile?.githubCreatedAt && profile.githubCreatedAt > 0
        ? new Date(profile.githubCreatedAt * 1000).getUTCFullYear()
        : currentYr - 2;
    const startYr = Math.max(currentYr - 14, Math.min(currentYr - 2, createdYr));
    const yearSet = new Set<string>([...counts.keys()]);
    for (let y = currentYr; y >= startYr; y -= 1) {
      yearSet.add(String(y));
    }
    return Array.from(yearSet)
      .map((year) => {
        const dayCount = counts.get(year)?.size ?? 0;
        const cached = profile ? yearCache[`${profile.id}:${year}`] : undefined;
        const isPartial = !profile?.hasToken && !cached && dayCount > 0 && dayCount < 15;
        return { year, dayCount, isPartial };
      })
      .sort((a, b) => b.year.localeCompare(a.year));
  }, [detail?.activity, profile, yearCache]);

  const filteredActivity = useMemo(() => {
    if (hasCustomRange && activeRangeData) {
      return activeRangeData.activity;
    }
    if (selectedYear !== "all" && activeYearData) {
      return activeYearData.activity;
    }
    const items = detail?.activity ?? [];
    return items.filter((item) => {
      if (selectedYear !== "all" && !item.dayBucket.startsWith(`${selectedYear}-`)) {
        return false;
      }
      if (dateFrom && item.dayBucket < dateFrom) return false;
      if (dateTo && item.dayBucket > dateTo) return false;
      return true;
    });
  }, [detail?.activity, hasCustomRange, activeRangeData, activeYearData, selectedYear, dateFrom, dateTo]);

  const filteredActivityTotal = useMemo(
    () =>
      activePeriodData
        ? activePeriodData.total
        : filteredActivity.reduce((sum, a) => sum + a.commits, 0),
    [activePeriodData, filteredActivity]
  );

  const commitsByDay = useMemo(() => {
    const map = new Map<string, number>();
    const source = activePeriodData ? activePeriodData.activity : (detail?.activity ?? []);
    for (const item of source) {
      map.set(item.dayBucket, (map.get(item.dayBucket) ?? 0) + item.commits);
    }
    return map;
  }, [detail?.activity, activePeriodData]);

  const reposByPushedDay = useMemo(() => {
    const map = new Map<string, GitHubProfileRepo[]>();
    for (const r of detail?.repos ?? []) {
      const day = repoPushedDay(r.pushedAt);
      if (!day) continue;
      const list = map.get(day);
      if (list) list.push(r);
      else map.set(day, [r]);
    }
    return map;
  }, [detail?.repos]);

  const activityOption = useMemo<EChartsOption>(() => {
    const sorted = [...filteredActivity].sort((a, b) => a.dayBucket.localeCompare(b.dayBucket));
    const isDark = isDarkTheme(settings.theme, settings.customTheme);
    const bgSurface = getCssVar("--bg-surface", isDark ? "#161b22" : "#f6f8fa");
    const textPrimary = getCssVar("--text-primary", isDark ? "#e6edf3" : "#1f2328");
    const textMuted = getCssVar("--text-muted", isDark ? "#8b949e" : "#656d76");
    const borderCol = getCssVar("--border-default", isDark ? "#30363d" : "#d0d7de");
    const accentBar = getCssVar("--accent-bar", isDark ? "#1f6feb" : "#0969da");
    const accentHover = getCssVar("--accent-bar-hover", isDark ? "#388bfd" : "#218bff");

    return {
      animationDuration: prefersReducedMotion() ? 0 : 220,
      tooltip: {
        trigger: "axis",
        axisPointer: { type: "shadow" },
        backgroundColor: bgSurface,
        borderColor: borderCol,
        borderWidth: 1,
        textStyle: { color: textPrimary, fontSize: 12 },
        formatter: (params: unknown) => {
          const list = Array.isArray(params) ? params : [params];
          const first = list[0] as { name?: string; value?: number } | undefined;
          if (!first?.name) return "";
          const commits = Number(first.value ?? 0);
          return `<div style="font-size:11px;color:${textMuted};margin-bottom:2px;">${first.name}</div><div>Commits: <strong style="color:${textPrimary};">${commits}</strong></div>`;
        },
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
          data: sorted.map((d) => ({
            value: d.commits,
            itemStyle: {
              color: d.dayBucket === selectedDay ? accentHover : accentBar,
              borderRadius: [3, 3, 0, 0],
            },
          })),
          barMaxWidth: 24,
        },
        {
          name: "Trend",
          type: "line",
          smooth: true,
          symbol: "circle",
          symbolSize: 4,
          tooltip: { show: false },
          data: sorted.map((d) => d.commits),
          lineStyle: { color: accentHover, width: 2 },
          itemStyle: { color: accentHover },
        },
      ],
    };
  }, [filteredActivity, settings.theme, settings.customTheme, selectedDay]);

  const languages = useMemo(() => computeLanguageStats(detail?.repos ?? []), [detail?.repos]);

  const repoMetaByFullName = useMemo(() => {
    const map = new Map<string, GitHubProfileRepo>();
    for (const r of detail?.repos ?? []) {
      if (r.fullName) {
        map.set(r.fullName.toLowerCase(), r);
      }
    }
    return map;
  }, [detail?.repos]);

  const activeTopRepos = useMemo(
    () => activePeriodData?.topRepos ?? [],
    [activePeriodData]
  );

  const yearLanguages = useMemo(() => {
    if ((selectedYear === "all" && !hasCustomRange) || !activeTopRepos.length) return [];
    const counts = new Map<string, number>();
    let total = 0;
    for (const tr of activeTopRepos) {
      const lang =
        tr.language?.trim() ||
        repoMetaByFullName.get(tr.fullName.toLowerCase())?.language?.trim() ||
        "";
      if (!lang || tr.commits <= 0) continue;
      counts.set(lang, (counts.get(lang) ?? 0) + tr.commits);
      total += tr.commits;
    }
    return Array.from(counts.entries())
      .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
      .map(([language, count], idx) => ({
        language,
        count,
        percentage: total > 0 ? Math.round((count / total) * 1000) / 10 : 0,
        color: LANG_COLORS[idx % LANG_COLORS.length],
      }));
  }, [selectedYear, hasCustomRange, activeTopRepos, repoMetaByFullName]);

  const selectedLanguageRepos = useMemo(() => {
    if (!selectedLanguage) return [];
    if (activeTopRepos.length > 0) {
      return activeTopRepos
        .filter((tr) => {
          const lang =
            tr.language?.trim() ||
            repoMetaByFullName.get(tr.fullName.toLowerCase())?.language?.trim() ||
            "";
          return lang === selectedLanguage;
        })
        .map((tr) => {
          const meta = repoMetaByFullName.get(tr.fullName.toLowerCase());
          const fallbackUrl =
            profile?.provider === "gitlab"
              ? `${profile.baseUrl || "https://gitlab.com"}/${tr.fullName}`
              : `https://github.com/${tr.fullName}`;
          return {
            fullName: tr.fullName,
            commits: tr.commits,
            isPrivate: tr.isPrivate || Boolean(meta?.isPrivate),
            htmlUrl: meta?.htmlUrl || fallbackUrl,
          };
        })
        .sort((a, b) => b.commits - a.commits || a.fullName.localeCompare(b.fullName));
    }
    return [];
  }, [selectedLanguage, activeTopRepos, repoMetaByFullName, profile?.provider, profile?.baseUrl]);

  const renderLanguageCard = (
    cardId: "period" | "all",
    title: string,
    items: typeof languages.items,
    unitLabel: (count: number) => string,
    matchingRepos: typeof selectedLanguageRepos = []
  ) => {
    const hoveredForCard = hoveredLangState?.card === cardId ? hoveredLangState.language : null;
    const focusTarget = hoveredForCard ?? selectedLanguage;
    const preview = focusTarget ? (items.find((l) => l.language === focusTarget) ?? null) : null;
    const isExpanded = expandedLangCards[cardId];
    const visibleItems = isExpanded ? items : items.slice(0, 10);
    const hiddenCount = items.length - visibleItems.length;
    return (
      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-3">
        <div className="flex items-center justify-between gap-2 min-w-0">
          <h2 className="text-sm font-semibold truncate" title={title}>{title}</h2>
          {selectedLanguage && (
            <button
              type="button"
              onClick={() => setSelectedLanguage(null)}
              title={t("clearFilter")}
              aria-label={t("clearFilter")}
              className="inline-flex items-center justify-center p-1 rounded text-[#58a6ff] hover:bg-[var(--bg-elevated)] shrink-0 cursor-pointer"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
        {items.length === 0 ? (
          <div className="text-xs text-[var(--text-muted)] py-8 text-center">{t("noLanguages")}</div>
        ) : (
          <>
            <div
              className="h-3 w-full rounded-full overflow-hidden flex bg-[var(--bg-elevated)]"
              onMouseLeave={() => setHoveredLangState((prev) => (prev?.card === cardId ? null : prev))}
            >
              {items.map((l) => {
                const isActive = selectedLanguage === l.language;
                const focusLang = hoveredForCard ?? selectedLanguage;
                const isDimmed = Boolean(focusLang && focusLang !== l.language);
                return (
                  <button
                    type="button"
                    key={l.language}
                    aria-label={`Filter by ${l.language}`}
                    aria-pressed={isActive}
                    onClick={() => toggleLanguage(l.language)}
                    onMouseEnter={() => setHoveredLangState({ card: cardId, language: l.language })}
                    style={{ width: `${l.percentage}%`, backgroundColor: l.color }}
                    className={`h-full cursor-pointer transition-opacity ${
                      isDimmed ? "opacity-35" : "opacity-100"
                    } ${isActive ? "ring-2 ring-inset ring-white/80" : ""}`}
                  />
                );
              })}
            </div>
            <div
              className={`h-7 flex items-center gap-2 text-xs px-2 rounded-md border transition-colors ${
                preview
                  ? "text-[var(--text-primary)] bg-[var(--bg-elevated)]/60 border-[var(--border-default)]"
                  : "text-[var(--text-muted)]/60 bg-transparent border-transparent"
              }`}
            >
              {preview ? (
                <>
                  <span
                    className="w-2.5 h-2.5 rounded-full shrink-0"
                    style={{ backgroundColor: preview.color }}
                  />
                  <span className="truncate">
                    <strong>{preview.language}</strong> — {formatCount(preview.count)}{" "}
                    {unitLabel(preview.count)} ({preview.percentage}%)
                  </span>
                </>
              ) : (
                <span className="truncate text-[11px]">—</span>
              )}
            </div>
            <div
              className="flex flex-wrap gap-1.5"
              onMouseLeave={() => setHoveredLangState((prev) => (prev?.card === cardId ? null : prev))}
            >
              {visibleItems.map((l) => {
                const isActive = selectedLanguage === l.language;
                const focusLang = hoveredForCard ?? selectedLanguage;
                const isDimmed = Boolean(focusLang && focusLang !== l.language);
                return (
                  <button
                    type="button"
                    key={l.language}
                    aria-pressed={isActive}
                    onClick={() => toggleLanguage(l.language)}
                    onMouseEnter={() => setHoveredLangState({ card: cardId, language: l.language })}
                    className={`inline-flex items-center gap-1.5 text-[11px] px-2 py-0.5 rounded-full border cursor-pointer transition-all ${
                      isActive
                        ? "border-[#1f6feb] bg-[#1f6feb]/20 text-[#58a6ff] ring-1 ring-[#1f6feb]"
                        : "border-[var(--border-default)] bg-[var(--bg-elevated)]/60 hover:border-[#58a6ff]"
                    } ${isDimmed && !isActive ? "opacity-60" : "opacity-100"}`}
                  >
                    <span className="w-2 h-2 rounded-full" style={{ backgroundColor: l.color }} />
                    <span>{l.language}</span>
                    <span className="text-[var(--text-muted)]">{l.percentage}%</span>
                  </button>
                );
              })}
              {hiddenCount > 0 && (
                <button
                  type="button"
                  onClick={() =>
                    setExpandedLangCards((prev) => ({ ...prev, [cardId]: true }))
                  }
                  className="inline-flex items-center text-[11px] px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)]/60 text-[#58a6ff] hover:border-[#58a6ff] cursor-pointer"
                >
                  +{hiddenCount}
                </button>
              )}
              {isExpanded && items.length > 10 && (
                <button
                  type="button"
                  onClick={() =>
                    setExpandedLangCards((prev) => ({ ...prev, [cardId]: false }))
                  }
                  aria-label="Collapse languages"
                  className="inline-flex items-center text-[11px] px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)]/60 text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:border-[#58a6ff] cursor-pointer"
                >
                  −
                </button>
              )}
            </div>
            {selectedLanguage && matchingRepos.length > 0 && (
              <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)]/70 p-2 space-y-1.5">
                <div className="text-[10px] uppercase tracking-wider text-[var(--text-muted)] px-1">
                  {t("commitsInRepos")} {selectedLanguage} ({matchingRepos.length})
                </div>
                <div className="max-h-40 overflow-y-auto divide-y divide-[var(--border-default)]/60">
                  {matchingRepos.map((repo) => (
                    <div
                      key={repo.fullName}
                      className="flex items-center justify-between gap-2 px-1 py-1 text-[11px]"
                    >
                      <button
                        type="button"
                        onClick={() => repo.htmlUrl && openExternalUrl(repo.htmlUrl)}
                        className="inline-flex items-center gap-1.5 min-w-0 text-left font-mono text-[#58a6ff] hover:underline cursor-pointer"
                      >
                        {repo.isPrivate && (
                          <Lock className="w-3 h-3 text-[var(--text-muted)] shrink-0" />
                        )}
                        <span className="truncate">{repo.fullName}</span>
                      </button>
                      <span className="font-mono text-[var(--text-muted)] whitespace-nowrap shrink-0 tabular-nums">
                        {formatCount(repo.commits)}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </>
        )}
      </section>
    );
  };

  const contributionStats = useMemo(
    () => computeContributionStats(filteredActivity),
    [filteredActivity]
  );

  const wrappedActivity = wrappedYearData ? wrappedYearData.activity : filteredActivity;
  const wrappedTotal = wrappedYearData ? wrappedYearData.total : filteredActivityTotal;
  const wrappedContributionStats = useMemo(
    () =>
      wrappedYearData
        ? computeContributionStats(wrappedYearData.activity)
        : contributionStats,
    [wrappedYearData, contributionStats]
  );

  const profileLoginLower = (profile?.login ?? "").toLowerCase();

  const ownershipCounts = useMemo(() => {
    const repos = detail?.repos ?? [];
    let mine = 0;
    let other = 0;
    for (const r of repos) {
      const owner = repoOwner(r);
      if (!owner || owner === profileLoginLower) mine += 1;
      else other += 1;
    }
    return { all: repos.length, mine, other };
  }, [detail?.repos, profileLoginLower]);

  const ownershipScopedRepos = useMemo(() => {
    const repos = detail?.repos ?? [];
    if (ownershipFilter === "all") return repos;
    return repos.filter((r) => {
      const owner = repoOwner(r);
      const isMine = !owner || owner === profileLoginLower;
      return ownershipFilter === "mine" ? isMine : !isMine;
    });
  }, [detail?.repos, ownershipFilter, profileLoginLower]);

  const periodRepoSet = useMemo(() => {
    if ((selectedYear === "all" && !hasCustomRange) || activeTopRepos.length === 0) {
      return null;
    }
    return new Set(activeTopRepos.map((tr) => tr.fullName.toLowerCase()));
  }, [selectedYear, hasCustomRange, activeTopRepos]);

  const filteredRepos = useMemo(() => {
    const q = searchText.trim().toLowerCase();
    const list = ownershipScopedRepos.filter((r) => {
      if (periodRepoSet && !periodRepoSet.has((r.fullName || "").toLowerCase())) return false;
      if (repoFilter === "sources" && r.isFork) return false;
      if (repoFilter === "forks" && !r.isFork) return false;
      if (repoFilter === "private" && !r.isPrivate) return false;
      if (repoFilter === "tracked" && r.trackedRepoId == null) return false;
      if (selectedLanguage && (r.language?.trim() || "") !== selectedLanguage) return false;
      if (q) {
        const hay = `${r.repoName} ${r.fullName} ${r.description} ${r.language}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    return [...list].sort((a, b) => {
      if (sortBy === "pushed") return (b.pushedAt ?? 0) - (a.pushedAt ?? 0);
      if (sortBy === "name") return (a.fullName || a.repoName).localeCompare(b.fullName || b.repoName);
      if (sortBy === "forks") return b.forks - a.forks || b.stars - a.stars;
      return b.stars - a.stars || b.forks - a.forks;
    });
  }, [ownershipScopedRepos, periodRepoSet, repoFilter, selectedLanguage, searchText, sortBy]);

  const toggleLanguage = (lang: string) => {
    setSelectedLanguage((prev) => (prev === lang ? null : lang));
  };

  const toggleSelectedDay = (day: string) => {
    setSelectedDay((prev) => (prev === day ? null : day));
  };

  const handleChartClick = (params: unknown) => {
    const p = params as { name?: string } | undefined;
    if (p?.name) {
      toggleSelectedDay(p.name);
    }
  };

  const handleTrackRepo = async (repo: GitHubProfileRepo, cloneMode: CloneMode = "full") => {
    if (!profile) return;
    setTrackMenuRepoUrl(null);
    setTrackingRepoUrl(repo.cloneUrl);
    try {
      const added = await api.trackGitHubProfileRepo(profile.id, repo.cloneUrl, repo.repoName, cloneMode);
      await refreshRepos();
      selectOnlyRepo(added.id);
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

  const handleSelectYear = (year: string) => {
    setSelectedYear(year);
    setDateFrom("");
    setDateTo("");
    setSelectedDay(null);
    if (year === "all" || !profile || !profile.hasToken) return;
    const key = `${profile.id}:${year}`;
    if (yearCache[key]) return;
    setLoadingYearKey(key);
    void api
      .fetchGitHubYearActivity(profile.id, Number(year))
      .then((payload) => {
        setYearCache((prev) => ({ ...prev, [key]: payload }));
      })
      .catch((err) => {
        setToast(String(err));
      })
      .finally(() => {
        setLoadingYearKey((curr) => (curr === key ? null : curr));
      });
  };

  const handleExportPng = async () => {
    if (!profile || !profileRef.current) return;
    setExportingPng(true);
    try {
      const bgCanvas = getCssVar("--bg-canvas", isDarkTheme(settings.theme, settings.customTheme) ? "#0d1117" : "#ffffff");
      const dataUrl = await toPng(profileRef.current, {
        pixelRatio: 2,
        backgroundColor: bgCanvas,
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
        {t("selectProfileHint")}
      </div>
    );
  }

  const displayName = profile.displayName || profile.login;
  const isGitLab = profile.provider === "gitlab";
  const providerLabel = isGitLab ? "GitLab" : "GitHub";
  const avatarSrc = avatarDataUrl || profile.avatarUrl;
  const blogHref =
    profile.blog && !/^https?:\/\//i.test(profile.blog) ? `https://${profile.blog}` : profile.blog;
  const filterCounts = {
    all: ownershipScopedRepos.length,
    sources: ownershipScopedRepos.filter((r) => !r.isFork).length,
    forks: ownershipScopedRepos.filter((r) => r.isFork).length,
    private: ownershipScopedRepos.filter((r) => r.isPrivate).length,
    tracked: ownershipScopedRepos.filter((r) => r.trackedRepoId != null).length,
  };
  const selectedDayCommits = selectedDay ? (commitsByDay.get(selectedDay) ?? 0) : 0;
  const selectedDayRepos = selectedDay ? (reposByPushedDay.get(selectedDay) ?? []) : [];
  const hoveredCellRepos = hoveredCell ? (reposByPushedDay.get(hoveredCell.date) ?? []) : [];

  return (
    <div className="space-y-5">
      <div ref={profileRef} data-testid="profile-summary-snapshot" className="space-y-5">
      {/* Header Card */}
      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-5">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="flex items-start gap-4 min-w-0">
            {avatarSrc && !avatarFailed ? (
              <img
                src={avatarSrc}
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
                {profile.provider === "gitlab" && (
                  <span className="px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded-full bg-[#fc6d26]/20 text-[#fc6d26] border border-[#fc6d26]/40">
                    GitLab
                  </span>
                )}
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
                    onClick={(e) => {
                      e.preventDefault();
                      openExternalUrl(blogHref);
                    }}
                    className="inline-flex items-center gap-1 text-[#58a6ff] hover:underline"
                  >
                    <LinkIcon className="w-3.5 h-3.5" /> {profile.blog}
                  </a>
                )}
                <span>{t("syncedLabel")} {formatRelativeSync(profile.lastSyncedAt, t("neverSynced"))}</span>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            {profile.htmlUrl && (
              <a
                href={profile.htmlUrl}
                target="_blank"
                rel="noreferrer"
                onClick={(e) => {
                  e.preventDefault();
                  openExternalUrl(profile.htmlUrl);
                }}
                className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#58a6ff]"
              >
                <ExternalLink className="w-3.5 h-3.5" /> {profile.provider === "gitlab" ? "GitLab" : "GitHub"}
              </a>
            )}
            {!profile.hasToken && (
              profile.provider === "gitlab" ? (
                <button
                  type="button"
                  disabled={deviceFlowBusy}
                  onClick={() => void startGitLabDeviceFlow()}
                  className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1.5 rounded-md bg-[#fc6d26] hover:bg-[#e24329] text-white disabled:opacity-50 cursor-pointer"
                >
                  {t("signInWithGitLab")}
                </button>
              ) : (
                <button
                  type="button"
                  disabled={deviceFlowBusy}
                  onClick={() => void startGitHubDeviceFlow()}
                  className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1.5 rounded-md bg-[#238636] text-white hover:bg-[#238636]/90 disabled:opacity-50 cursor-pointer"
                >
                  <GitHubIcon className="w-3.5 h-3.5" /> {t("signInWithGitHub")}
                </button>
              )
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
              onClick={() => setWrappedOpen(true)}
              className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1.5 rounded-md border border-[#8957e5]/60 bg-[#8957e5]/15 text-[#d2a8ff] hover:bg-[#8957e5]/25 cursor-pointer"
            >
              <Sparkles className="w-3.5 h-3.5" /> {t("wrappedBtn")}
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
                placeholder={profile.provider === "gitlab" ? t("gitlabPatPlaceholder") : t("tokenPlaceholder")}
                aria-label={profile.provider === "gitlab" ? t("gitlabPatPlaceholder") : t("tokenPlaceholder")}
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
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="text-[11px] text-[var(--text-muted)]">{t("tokenHint")}</p>
              <button
                type="button"
                onClick={() =>
                  openExternalUrl(
                    getPatCreationUrl(
                      profile.provider === "gitlab" ? "gitlab" : "github",
                      profile.baseUrl || profile.htmlUrl
                    )
                  )
                }
                className="inline-flex items-center gap-1 text-[11px] text-[#58a6ff] hover:underline shrink-0 cursor-pointer"
              >
                <span>{t("getTokenLink")}</span>
                <ExternalLink className="w-3 h-3" />
              </button>
            </div>
          </form>
        )}
      </section>

      {deviceFlow && <DeviceFlowCard />}

      {profile.lastError && (
        <div className="rounded-lg border border-[#f85149]/60 bg-[#f85149]/10 px-4 py-3 flex flex-wrap items-center justify-between gap-2 text-xs text-[#f85149]">
          <div className="flex items-center gap-2 min-w-0">
            <AlertTriangle className="w-4 h-4 shrink-0" />
            <span>{profile.lastError}</span>
          </div>
          {/401|invalid|expired/i.test(profile.lastError) && (
            profile.provider === "gitlab" ? (
              <button
                type="button"
                disabled={deviceFlowBusy}
                onClick={() => void startGitLabDeviceFlow()}
                className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1 rounded-md bg-[#fc6d26] hover:bg-[#e24329] text-white disabled:opacity-50 shrink-0 cursor-pointer"
              >
                {t("signInWithGitLab")}
              </button>
            ) : (
              <button
                type="button"
                disabled={deviceFlowBusy}
                onClick={() => void startGitHubDeviceFlow()}
                className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1 rounded-md bg-[#238636] text-white hover:bg-[#238636]/90 disabled:opacity-50 shrink-0 cursor-pointer"
              >
                <GitHubIcon className="w-3.5 h-3.5" /> {t("signInWithGitHub")}
              </button>
            )
          )}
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
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
            {t("recentCommitsGithub").replace(/GitHub/i, providerLabel)}
          </div>
          <div className="mt-1 text-xl font-semibold text-[#58a6ff]">{formatCount(detail?.recentCommits ?? 0)}</div>
        </div>
        <div
          className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-3.5"
          title={t("localTrackedCommitsTooltip")}
        >
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">{t("localTrackedCommits")}</div>
          <div className="mt-1 text-xl font-semibold text-[#3fb950]">{formatCount(detail?.localCommits ?? 0)}</div>
        </div>
      </section>

      {/* Activity Chart & Languages */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <section className="lg:col-span-2 rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="text-sm font-semibold">{t("recentActivity")}</h2>
              {detail && (
                <div className="flex flex-wrap items-center gap-1 text-[11px]">
                  <button
                    type="button"
                    onClick={() => handleSelectYear("all")}
                    className={`px-2 py-0.5 rounded-full border cursor-pointer transition-colors ${
                      selectedYear === "all" && !dateFrom && !dateTo
                        ? "border-[#1f6feb] bg-[#1f6feb]/20 text-[#58a6ff]"
                        : "border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                    }`}
                  >
                    {t("allYears")}
                  </button>
                  {availableYears.map(({ year, isPartial }) => (
                    <button
                      key={year}
                      type="button"
                      title={isPartial ? t("partialYearTooltip").replace(/GitHub/i, providerLabel) : undefined}
                      onClick={() => handleSelectYear(year)}
                      className={`px-2 py-0.5 rounded-full border cursor-pointer transition-colors ${
                        selectedYear === year
                          ? "border-[#1f6feb] bg-[#1f6feb]/20 text-[#58a6ff]"
                          : "border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                      }`}
                    >
                      {isPartial ? `${year}*` : year}
                    </button>
                  ))}
                  {((loadingYearKey === activeYearKey && activeYearKey) ||
                    (loadingRangeKey === activeRangeKey && activeRangeKey)) && (
                    <span className="inline-flex items-center gap-1 text-[11px] text-[#58a6ff] ml-1">
                      <Loader2 className="w-3 h-3 animate-spin" /> {t("loadingYearActivity").replace(/GitHub/i, providerLabel)}
                    </span>
                  )}
                </div>
              )}
            </div>
            {detail && detail.activity.length > 0 && (
              <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                <span
                  data-testid="activity-total-pill"
                  className="px-2 py-0.5 rounded-full border border-[#1f6feb]/50 bg-[#1f6feb]/15 text-[#58a6ff] font-medium"
                >
                  {plural("commitsCountPlural", filteredActivityTotal)}
                </span>
                <span
                  title={formatStreakRange(
                    contributionStats.currentStreakStart,
                    contributionStats.currentStreakEnd,
                    locale
                  )}
                  className="px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)]"
                >
                  {t("currentStreakLabel")}:{" "}
                  <strong className="text-[var(--text-primary)]">{contributionStats.currentStreak}d</strong>
                </span>
                <span
                  title={formatStreakRange(
                    contributionStats.longestStreakStart,
                    contributionStats.longestStreakEnd,
                    locale
                  )}
                  className="px-2 py-0.5 rounded-full border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-muted)]"
                >
                  {t("longestStreakLabel")}:{" "}
                  <strong className="text-[var(--text-primary)]">{contributionStats.longestStreak}d</strong>
                </span>
              </div>
            )}
          </div>

          {detail && detail.activity.length > 0 && (
            <div className="flex flex-wrap items-center gap-2 text-[11px] text-[var(--text-muted)]">
              <DateRangePicker
                from={dateFrom}
                to={dateTo}
                onChange={(f, to) => {
                  setDateFrom(f);
                  setDateTo(to);
                  if (f || to) setSelectedYear("all");
                }}
                locale={locale}
              />
            </div>
          )}

          {filteredActivity.length > 14 && (
            <div className="overflow-x-auto pb-1">
              <div
                data-testid="contribution-heatmap"
                className="inline-grid grid-flow-col gap-1"
                style={{ gridTemplateRows: "repeat(7, minmax(0, 1fr))" }}
                onMouseLeave={() => setHoveredCell(null)}
              >
                {contributionStats.weeks.map((week, wIdx) =>
                  week.map((cell, dIdx) =>
                    cell ? (
                      <button
                        type="button"
                        key={`${wIdx}-${dIdx}`}
                        aria-label={`${cell.date}: ${cell.commits} contributions`}
                        onMouseEnter={(e) =>
                          setHoveredCell({
                            date: cell.date,
                            commits: cell.commits,
                            x: e.clientX,
                            y: e.clientY,
                          })
                        }
                        onMouseMove={(e) =>
                          setHoveredCell({
                            date: cell.date,
                            commits: cell.commits,
                            x: e.clientX,
                            y: e.clientY,
                          })
                        }
                        onClick={() => toggleSelectedDay(cell.date)}
                        className={`w-2.5 h-2.5 rounded-[2px] cursor-pointer transition-transform hover:scale-125 ${
                          selectedDay === cell.date
                            ? "ring-1 ring-[#58a6ff] ring-offset-1 ring-offset-[var(--bg-surface)]"
                            : ""
                        }`}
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
          {filteredActivity.length > 0 ? (
            <EChartBox option={activityOption} className="w-full h-56" onClick={handleChartClick} />
          ) : (
            <div className="h-56 flex items-center justify-center text-xs text-[var(--text-muted)]">
              {t("noRecentActivity")}
            </div>
          )}

          {activePeriodData && activePeriodData.topRepos.length > 0 && (
            <div
              data-testid="year-top-repos"
              className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)] px-3 py-2"
            >
              <button
                type="button"
                aria-expanded={topReposOpen}
                onClick={() => setTopReposOpen((v) => !v)}
                className="w-full flex items-center justify-between gap-2 text-[11px] cursor-pointer hover:text-[#58a6ff]"
              >
                <span className="inline-flex items-center gap-1.5 font-semibold text-[var(--text-primary)]">
                  {topReposOpen ? (
                    <ChevronDown className="w-3.5 h-3.5 text-[var(--text-muted)]" />
                  ) : (
                    <ChevronRight className="w-3.5 h-3.5 text-[var(--text-muted)]" />
                  )}
                  {t("topReposYear")} ({activePeriodLabel})
                </span>
                <span className="font-mono text-[var(--text-muted)]">
                  {formatCount(activePeriodData.total)} {t("totalContributions").toLowerCase()}
                </span>
              </button>
              {topReposOpen && (
                <div className="flex flex-wrap gap-1.5 mt-2">
                  {activePeriodData.topRepos.map((repo) => (
                    <div
                      key={repo.fullName}
                      className="inline-flex items-center gap-1.5 px-2 py-1 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] text-[11px]"
                    >
                      {repo.isPrivate && <Lock className="w-3 h-3 text-[var(--text-muted)] shrink-0" />}
                      <span className="font-mono text-[#58a6ff]">{repo.fullName}</span>
                      <span className="font-mono text-[var(--text-muted)]">
                        {formatCount(repo.commits)}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {selectedDay && (
            <div
              data-testid="selected-day-strip"
              className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-[#1f6feb]/40 bg-[#1f6feb]/10 px-3 py-2 text-xs"
            >
              <div className="flex flex-wrap items-center gap-2 min-w-0">
                <span className="font-semibold text-[var(--text-primary)]">
                  {formatTooltipDate(selectedDay, locale)}
                </span>
                <span className="text-[var(--text-muted)]">·</span>
                <span className="text-[#58a6ff] font-medium font-mono">
                  {plural("commitsCountPlural", selectedDayCommits)}
                </span>
                {selectedDayRepos.length > 0 && (
                  <>
                    <span className="text-[var(--text-muted)]">·</span>
                    <div className="flex flex-wrap items-center gap-1">
                      {selectedDayRepos.slice(0, 4).map((r) => (
                        <span
                          key={r.fullName || r.repoName}
                          className="font-mono text-[11px] px-1.5 py-0.5 rounded bg-[var(--bg-elevated)] border border-[var(--border-default)] text-[var(--text-primary)]"
                        >
                          {r.repoName}
                        </span>
                      ))}
                      {selectedDayRepos.length > 4 && (
                        <span className="text-[11px] text-[var(--text-muted)]">
                          +{selectedDayRepos.length - 4}
                        </span>
                      )}
                    </div>
                  </>
                )}
              </div>
              <button
                type="button"
                aria-label={t("clearSelectedDay")}
                onClick={() => setSelectedDay(null)}
                className="p-0.5 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] cursor-pointer"
              >
                <X className="w-3.5 h-3.5" />
              </button>
            </div>
          )}
        </section>

        <div className="flex flex-col gap-4">
          {(selectedYear !== "all" || hasCustomRange) && yearLanguages.length > 0 ? (
            <>
              {renderLanguageCard(
                "period",
                `${t("languages")} (${activePeriodLabel})`,
                yearLanguages,
                (count) => (count === 1 ? t("commitSingular") : t("commitsLower")),
                selectedLanguageRepos
              )}
              {renderLanguageCard(
                "all",
                `${t("languages")} (${t("allReposLabel")})`,
                languages.items,
                (count) => (count === 1 ? t("repoSingular") : t("reposLower")),
                []
              )}
            </>
          ) : (
            renderLanguageCard(
              "all",
              t("languages"),
              languages.items,
              (count) => (count === 1 ? t("repoSingular") : t("reposLower")),
              selectedLanguageRepos
            )
          )}
        </div>
      </div>
      </div>

      {/* Repositories List */}
      <section className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-sm font-semibold mr-1">{t("repositories")}</h2>
            {/* Ownership Filter Pills */}
            <div className="inline-flex items-center rounded-full border border-[var(--border-default)] bg-[var(--bg-canvas)] p-0.5">
              {(["all", "mine", "other"] as OwnershipFilter[]).map((o) => {
                const active = ownershipFilter === o;
                const label = o === "all" ? t("all") : o === "mine" ? t("mine") : t("otherRepos");
                return (
                  <button
                    key={o}
                    type="button"
                    onClick={() => setOwnershipFilter(o)}
                    className={`text-[11px] px-2 py-0.5 rounded-full cursor-pointer transition-colors ${
                      active
                        ? "bg-[#1f6feb]/20 text-[#58a6ff] font-medium"
                        : "text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                    }`}
                  >
                    {label} ({ownershipCounts[o]})
                  </button>
                );
              })}
            </div>

            {/* Type/Visibility Filter Pills */}
            {(["all", "sources", "forks", "private", "tracked"] as RepoFilter[]).map((f) => {
              const active = repoFilter === f;
              const label =
                f === "all"
                  ? t("all")
                  : f === "sources"
                  ? t("sources")
                  : f === "forks"
                  ? t("forks")
                  : f === "private"
                  ? t("privateOnly")
                  : t("tracked");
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

            {selectedLanguage && (
              <button
                type="button"
                onClick={() => setSelectedLanguage(null)}
                className="inline-flex items-center gap-1 text-xs px-2.5 py-1 rounded-full border border-[#1f6feb] bg-[#1f6feb]/15 text-[#58a6ff] cursor-pointer hover:bg-[#1f6feb]/25"
              >
                <span>{selectedLanguage}</span>
                <X className="w-3 h-3" />
              </button>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <select
              aria-label={t("sortBy")}
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value as RepoSort)}
              className="text-xs px-2 py-1.5 rounded-md bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
            >
              <option value="stars">{t("sortStars")}</option>
              <option value="pushed">{t("sortPushed")}</option>
              <option value="name">{t("sortName")}</option>
              <option value="forks">{t("sortForks")}</option>
            </select>

            <div className="relative w-52">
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
                        onClick={(e) => {
                          e.preventDefault();
                          openExternalUrl(r.htmlUrl);
                        }}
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
                    {r.pushedAt && <span>{t("pushedLabel")} {formatShortDate(r.pushedAt)}</span>}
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
                    <div className="relative" ref={trackMenuRepoUrl === r.cloneUrl ? trackMenuRef : undefined}>
                      <button
                        type="button"
                        disabled={trackingRepoUrl === r.cloneUrl}
                        aria-haspopup="menu"
                        aria-expanded={trackMenuRepoUrl === r.cloneUrl}
                        onClick={() =>
                          setTrackMenuRepoUrl((prev) => (prev === r.cloneUrl ? null : r.cloneUrl))
                        }
                        className="inline-flex items-center gap-1 text-xs font-medium px-3 py-1.5 rounded-md bg-[#1f6feb] text-white hover:bg-[#1f6feb]/90 disabled:opacity-60 cursor-pointer"
                      >
                        {trackingRepoUrl === r.cloneUrl ? t("trackingBtn") : t("track")}
                        {trackingRepoUrl !== r.cloneUrl && <ChevronDown className="w-3 h-3 opacity-80" />}
                      </button>

                      {trackMenuRepoUrl === r.cloneUrl && (
                        <div
                          role="menu"
                          className="absolute right-0 mt-1.5 w-64 rounded-lg border border-[var(--border-default)] bg-[var(--bg-surface)] shadow-xl p-1 z-30 space-y-0.5"
                        >
                          <button
                            type="button"
                            role="menuitem"
                            onClick={() => void handleTrackRepo(r, "full")}
                            className="w-full text-left px-2.5 py-2 rounded-md hover:bg-[var(--bg-elevated)] cursor-pointer transition-colors"
                          >
                            <div className="text-xs font-medium text-[var(--text-primary)]">
                              {t("trackFullTitle")}
                            </div>
                            <div className="text-[10px] text-[var(--text-muted)] leading-snug mt-0.5">
                              {t("trackFullDesc")}
                            </div>
                          </button>
                          <button
                            type="button"
                            role="menuitem"
                            onClick={() => void handleTrackRepo(r, "commits_only")}
                            className="w-full text-left px-2.5 py-2 rounded-md hover:bg-[var(--bg-elevated)] cursor-pointer transition-colors"
                          >
                            <div className="text-xs font-medium text-[var(--text-primary)]">
                              {t("trackCommitsOnlyTitle")}
                            </div>
                            <div className="text-[10px] text-[var(--text-muted)] leading-snug mt-0.5">
                              {t("trackCommitsOnlyDesc")}
                            </div>
                          </button>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      {hoveredCell && (
        <div
          role="tooltip"
          className="fixed z-50 pointer-events-none max-w-[260px] rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] px-2.5 py-2 text-[11px] shadow-lg"
          style={{
            left: Math.min(
              typeof window !== "undefined" ? window.innerWidth - 270 : hoveredCell.x + 12,
              Math.max(8, hoveredCell.x + 12)
            ),
            top: Math.max(8, hoveredCell.y - 12),
            transform: "translateY(-100%)",
          }}
        >
          <div className="font-semibold text-[var(--text-primary)]">{formatTooltipDate(hoveredCell.date, locale)}</div>
          <div className="text-[var(--text-muted)] mt-0.5">
            <strong className="text-[var(--text-primary)] font-mono">{hoveredCell.commits}</strong>{" "}
            {hoveredCell.commits === 1 ? t("contributionSingular") : t("contributionsLower")}
          </div>
          {hoveredCellRepos.length > 0 && (
            <div className="mt-1.5 pt-1 border-t border-[var(--border-default)] space-y-0.5">
              {hoveredCellRepos.slice(0, 4).map((r) => (
                <div key={r.fullName || r.repoName} className="font-mono text-[10px] text-[#58a6ff] truncate">
                  {r.repoName}
                </div>
              ))}
              {hoveredCellRepos.length > 4 && (
                <div className="text-[10px] text-[var(--text-muted)]">+{hoveredCellRepos.length - 4} {t("moreCount")}</div>
              )}
            </div>
          )}
        </div>
      )}

      <WrappedModal
        open={wrappedOpen}
        onClose={() => setWrappedOpen(false)}
        profile={profile}
        year={wrappedYear}
        prevYear={prevYear}
        prevYearTotal={prevYearTotal}
        activity={wrappedActivity}
        repos={detail?.repos ?? []}
        topRepos={wrappedYearData?.topRepos}
        totalContributions={wrappedTotal}
        longestStreak={wrappedContributionStats.longestStreak}
        languages={languages.items}
      />
    </div>
  );
}
