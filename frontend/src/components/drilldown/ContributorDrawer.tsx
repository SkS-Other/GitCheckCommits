import { useEffect, useState } from "react";
import { X, ChevronDown, ChevronRight, Search } from "lucide-react";
import { api } from "../../api/client";
import type { ContributorDetailResponse } from "../../api/types";
import { isCommitsOnlySelection, useAppStore } from "../../store/useAppStore";
import { usePlural, useT } from "../../i18n";
import { formatCount, formatShortDate } from "../../utils/format";
import { isDarkTheme } from "../../utils/themes";
import { AuthorAvatar } from "../common/AuthorAvatar";
import { LanguageChart } from "../charts/LanguageChart";
import { useEscapeKey } from "../modals/useEscapeKey";

export function ContributorDrawer() {
  const t = useT();
  const plural = usePlural();
  const { activeAuthorKey, setActiveAuthorKey, buildQuery, settings, repos, selectedRepoIds, setToast } = useAppStore();
  const queryKey = JSON.stringify(buildQuery());
  const excludeMerges = useAppStore((s) => s.excludeMerges);
  const commitsOnly = isCommitsOnlySelection(repos ?? [], selectedRepoIds ?? []);
  const [tab, setTab] = useState<"commits" | "files" | "languages">("commits");
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState<{ authorKey: string | null; text: string }>({
    authorKey: null,
    text: "",
  });
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  const [detail, setDetail] = useState<ContributorDetailResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEscapeKey(!!activeAuthorKey, () => setActiveAuthorKey(null));

  useEffect(() => {
    setTab("commits");
    setSearch("");
    setDebouncedSearch({ authorKey: activeAuthorKey, text: "" });
    setExpanded({});
    setDetail(null);
    setError(null);
  }, [activeAuthorKey]);

  useEffect(() => {
    if (!activeAuthorKey) return;
    const timer = window.setTimeout(() => {
      setDebouncedSearch({ authorKey: activeAuthorKey, text: search });
    }, 150);
    return () => window.clearTimeout(timer);
  }, [activeAuthorKey, search]);

  const effectiveSearch = debouncedSearch.authorKey === activeAuthorKey ? debouncedSearch.text : "";

  useEffect(() => {
    if (!activeAuthorKey) {
      setDetail(null);
      setError(null);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError(null);
    api
      .getContributorDetail({ ...buildQuery(), authorKey: activeAuthorKey, searchText: effectiveSearch })
      .then((res) => {
        if (!cancelled) {
          setDetail(res);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          const msg = String(err);
          setError(msg);
          setLoading(false);
          setToast(msg);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [activeAuthorKey, effectiveSearch, queryKey, buildQuery, setToast]);

  if (!activeAuthorKey) return null;

  return (
    <div className="fixed inset-0 z-40 flex justify-end bg-black/50" onClick={() => setActiveAuthorKey(null)}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-2xl h-full bg-[var(--bg-canvas)] border-l border-[var(--border-default)] flex flex-col shadow-2xl"
      >
        <div className="p-4 border-b border-[var(--border-default)] flex items-start justify-between gap-3">
          {detail ? (
            <div className="flex items-center gap-3">
              <AuthorAvatar
                displayName={detail.summary.displayName}
                avatarColor={detail.summary.avatarColor}
                candidates={detail.summary.avatarCandidates}
                onlineEnabled={settings.avatarsOnlineEnabled}
                sizeClass="w-10 h-10"
                textSizeClass="text-sm"
              />
              <div>
                <h2 className="text-base font-semibold">{detail.summary.displayName}</h2>
                <div className="text-xs text-[var(--text-muted)]">{detail.summary.primaryEmail}</div>
                <div className="text-xs flex gap-3 mt-1">
                  <span>{plural("commitsCountPlural", detail.summary.commits)}</span>
                  {!commitsOnly && (
                    <>
                      <span className="text-[var(--stat-add)]">{formatCount(detail.summary.additions)} ++</span>
                      <span className="text-[var(--stat-del)]">{formatCount(detail.summary.deletions)} --</span>
                    </>
                  )}
                </div>
                {detail.summary.repoBreakdown.length > 1 && (
                  <div className="flex flex-wrap gap-1 mt-2">
                    {detail.summary.repoBreakdown.map((rb) => (
                      <span
                        key={rb.repoId}
                        className="text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-surface)] border border-[var(--border-default)] text-[var(--text-muted)]"
                      >
                        {rb.repoName}: {rb.commits} {t("commitsLower")}
                        {!commitsOnly ? ` (+${formatCount(rb.additions)} / -${formatCount(rb.deletions)})` : ""}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </div>
          ) : error ? (
            <div className="text-sm text-[#f85149]">{t("failedToLoadContributor")}</div>
          ) : (
            <div className="text-sm text-[var(--text-muted)]">{t("loadingContributor")}</div>
          )}
          <button
            onClick={() => setActiveAuthorKey(null)}
            aria-label={t("close")}
            className="p-1.5 rounded hover:bg-[var(--bg-elevated)]"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="px-4 border-b border-[var(--border-default)] flex gap-4 text-xs">
          {(["commits", "files", "languages"] as const).map((tabKey) => (
            <button
              key={tabKey}
              onClick={() => setTab(tabKey)}
              className={`py-2.5 border-b-2 font-medium ${
                tab === tabKey ? "border-[#1f6feb] text-[var(--text-primary)]" : "border-transparent text-[var(--text-muted)]"
              }`}
            >
              {tabKey === "commits" ? t("tabCommits") : tabKey === "files" ? t("tabFiles") : t("tabLanguages")}
            </button>
          ))}
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {tab === "commits" && (
            <div className="relative">
              <Search className="w-3.5 h-3.5 absolute left-2.5 top-2 text-[var(--text-muted)]" />
              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder={t("searchCommitPlaceholder")}
                className="w-full pl-8 pr-3 py-1.5 text-xs rounded-md bg-[var(--bg-surface)] border border-[var(--border-default)]"
              />
            </div>
          )}

          {loading && <div className="text-xs text-[var(--text-muted)]">{t("loading")}</div>}

          {!loading && error && (
            <div className="p-3 rounded-md border border-[#f85149]/60 bg-[#f85149]/10 text-xs text-[#f85149]">
              {error}
            </div>
          )}

          {!loading && detail && tab === "commits" && (
            <div className="divide-y divide-[var(--border-default)] border border-[var(--border-default)] rounded-md">
              {detail.commits.map((c) => {
                  const key = `${c.repoId}:${c.sha}`;
                  const isOpen = !!expanded[key];
                  return (
                    <div key={key} className="p-2.5 text-xs">
                      <div
                        onClick={() => setExpanded((e) => ({ ...e, [key]: !e[key] }))}
                        className="flex items-start justify-between gap-2 cursor-pointer"
                      >
                        <div className="flex items-start gap-1.5 min-w-0">
                          {isOpen ? <ChevronDown className="w-3.5 h-3.5 mt-0.5 shrink-0" /> : <ChevronRight className="w-3.5 h-3.5 mt-0.5 shrink-0" />}
                          <div className="min-w-0">
                            <div className="font-medium break-words">{c.subject}</div>
                            <div className="text-[11px] text-[var(--text-muted)] mt-0.5 flex flex-wrap gap-2">
                              <span className="font-mono">{c.shortSha}</span>
                              <span>{c.repoName}</span>
                              <span>{formatShortDate(c.authoredAt)}</span>
                            </div>
                          </div>
                        </div>
                        {!commitsOnly && (
                          c.isMerge && !excludeMerges ? (
                            <span
                              title={t("mergeStatsHint")}
                              className="shrink-0 px-1.5 py-0.5 rounded border border-[var(--border-default)] bg-[var(--bg-surface)] text-[10px] text-[var(--text-muted)]"
                            >
                              {t("merge")}
                            </span>
                          ) : (
                            <div className="flex gap-2 shrink-0 font-mono">
                              <span className="text-[var(--stat-add)]">+{c.additions}</span>
                              <span className="text-[var(--stat-del)]">-{c.deletions}</span>
                            </div>
                          )
                        )}
                      </div>

                      {isOpen && (
                        <div className="mt-2 ml-5 space-y-1 border-t border-[var(--border-default)] pt-2">
                          {c.files.length === 0 ? (
                            <div className="text-[11px] text-[var(--text-muted)]">
                              {commitsOnly ? "File stats are not downloaded in Commits Only mode." : c.isMerge ? t("mergeStatsHint") : "No file changes recorded."}
                            </div>
                          ) : (
                            c.files.map((f, idx) => (
                              <div key={idx} className={`flex justify-between gap-2 text-[11px] ${f.isNoisy ? "opacity-50 line-through" : ""}`}>
                                <span className="font-mono truncate">{f.filePath}</span>
                                <span className="shrink-0 font-mono">
                                  {f.isBinary ? (
                                    <span className="text-[var(--text-muted)]">{t("binary")}</span>
                                  ) : (
                                    <>
                                      <span className="text-[var(--stat-add)] mr-1.5">+{f.additions}</span>
                                      <span className="text-[var(--stat-del)]">-{f.deletions}</span>
                                    </>
                                  )}
                                </span>
                              </div>
                            ))
                          )}
                        </div>
                      )}
                    </div>
                  );
                })}
            </div>
          )}

          {!loading && detail && tab === "files" && (
            commitsOnly ? (
              <div className="p-4 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] text-xs text-[var(--text-muted)]">
                File and directory breakdowns are unavailable in <b>Commits Only</b> mode because file blobs are not downloaded.
              </div>
            ) : (
              <div className="space-y-5 text-xs">
              <div>
                <h3 className="font-semibold mb-2">{t("topDirectories")}</h3>
                <div className="space-y-1.5">
                  {detail.topDirectories.map((d) => (
                    <div key={d.path} className="flex items-center justify-between px-2.5 py-1.5 rounded bg-[var(--bg-surface)] border border-[var(--border-default)]">
                      <span className="font-mono truncate">{d.path}</span>
                      <div className="flex gap-3 shrink-0">
                        <span className="text-[var(--text-muted)]">{d.commits} {t("commitsLower")}</span>
                        <span className="text-[var(--stat-add)]">+{formatCount(d.additions)}</span>
                        <span className="text-[var(--stat-del)]">-{formatCount(d.deletions)}</span>
                      </div>
                    </div>
                  ))}
                </div>
              </div>

              <div>
                <h3 className="font-semibold mb-2">{t("topFiles")}</h3>
                <div className="space-y-1">
                  {detail.topFiles.map((f) => (
                    <div key={f.path} className="flex items-center justify-between px-2.5 py-1.5 rounded border border-[var(--border-default)]">
                      <span className="font-mono truncate">{f.path}</span>
                      <div className="flex gap-3 shrink-0">
                        <span className="text-[var(--text-muted)]">{f.commits}x</span>
                        <span className="text-[var(--stat-add)]">+{formatCount(f.additions)}</span>
                        <span className="text-[var(--stat-del)]">-{formatCount(f.deletions)}</span>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
            )
          )}

          {!loading && detail && tab === "languages" && (
            commitsOnly ? (
              <div className="p-4 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] text-xs text-[var(--text-muted)]">
                Language statistics are unavailable in <b>Commits Only</b> mode because file extensions and line counts are not downloaded.
              </div>
            ) : (
              <div className="space-y-4 text-xs">
              <LanguageChart langs={detail.languages} isDark={isDarkTheme(settings.theme, settings.customTheme)} />
              <div className="divide-y divide-[var(--border-default)] border border-[var(--border-default)] rounded-md">
                {detail.languages.map((l) => (
                  <div key={l.extension} className="px-3 py-2 flex items-center justify-between">
                    <div>
                      <span className="font-medium">{l.language}</span>{" "}
                      <span className="text-[var(--text-muted)] font-mono">({l.extension})</span>
                    </div>
                    <div className="flex gap-3">
                      <span className="font-semibold">{l.percentage}%</span>
                      <span className="text-[var(--stat-add)]">+{formatCount(l.additions)}</span>
                      <span className="text-[var(--stat-del)]">-{formatCount(l.deletions)}</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
            )
          )}
        </div>
      </div>
    </div>
  );
}
