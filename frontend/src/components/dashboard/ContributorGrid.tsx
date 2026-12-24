import { useEffect, useState } from "react";
import { Search } from "lucide-react";
import { isCommitsOnlySelection, useAppStore } from "../../store/useAppStore";
import { usePlural, useT } from "../../i18n";
import { formatCount } from "../../utils/format";
import { isDarkTheme } from "../../utils/themes";
import { ContributorCard } from "./ContributorCard";

const PAGE_SIZE = 30;

export function ContributorGrid({ onOpenAliases }: { onOpenAliases: () => void }) {
  const t = useT();
  const plural = usePlural();
  const [visibleCount, setVisibleCount] = useState(PAGE_SIZE);
  const {
    dashboard,
    metric,
    settings,
    repos,
    selectedRepoIds,
    searchAuthor,
    setSearchAuthor,
    setActiveAuthorKey,
  } = useAppStore();

  useEffect(() => {
    setVisibleCount(PAGE_SIZE);
  }, [selectedRepoIds, searchAuthor]);

  if (!dashboard) return null;

  const commitsOnly = isCommitsOnlySelection(repos, selectedRepoIds);
  const shown = dashboard.contributors.slice(0, visibleCount);
  const remaining = dashboard.contributors.length - shown.length;

  return (
    <section className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="text-xs text-[var(--text-muted)] flex flex-wrap items-center gap-3">
          <span>
            <b className="text-[var(--text-primary)]">{plural("contributorsCountPlural", dashboard.contributors.length)}</b>
          </span>
          <span>
            <b className="text-[var(--text-primary)]">{plural("commitsCountPlural", dashboard.totalCommits)}</b>
          </span>
          {!commitsOnly ? (
            <>
              <span className="text-[var(--stat-add)] font-medium">{formatCount(dashboard.totalAdditions)} ++</span>
              <span className="text-[var(--stat-del)] font-medium">{formatCount(dashboard.totalDeletions)} --</span>
            </>
          ) : (
            <span className="px-1.5 py-0.5 rounded bg-[var(--bg-surface)] border border-[var(--border-default)] text-[11px]">
              {t("commitsOnlyLabel")}
            </span>
          )}
        </div>

        <div className="relative">
          <Search className="w-3.5 h-3.5 absolute left-2.5 top-2 text-[var(--text-muted)]" />
          <input
            value={searchAuthor}
            onChange={(e) => setSearchAuthor(e.target.value)}
            placeholder={t("filterContributorsPlaceholder")}
            className="pl-8 pr-3 py-1 text-xs rounded-md bg-[var(--bg-surface)] border border-[var(--border-default)] w-full sm:w-56"
          />
        </div>
      </div>

      {shown.length === 0 ? (
        <div className="rounded-lg border border-dashed border-[var(--border-default)] p-10 text-center text-sm text-[var(--text-muted)] space-y-3">
          <div>{t("noContributionsFound")}</div>
          {searchAuthor.trim() !== "" && (
            <button
              type="button"
              onClick={() => setSearchAuthor("")}
              className="px-3 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] hover:bg-[var(--bg-elevated)] text-xs"
            >
              {t("clearLabel")}
            </button>
          )}
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {shown.map((c) => (
            <ContributorCard
              key={c.key}
              contributor={c}
              buckets={dashboard.windowBuckets}
              sharedMaxY={dashboard.sharedMaxY}
              metric={metric}
              isDark={isDarkTheme(settings.theme, settings.customTheme)}
              avatarsOnline={settings.avatarsOnlineEnabled}
              multiRepo={selectedRepoIds.length > 1}
              commitsOnly={commitsOnly}
              onSelect={() => setActiveAuthorKey(c.key)}
              onMergeAlias={onOpenAliases}
            />
          ))}
        </div>
      )}

      {remaining > 0 && (
        <div className="text-center pt-2">
          <button
            onClick={() => setVisibleCount((v) => v + PAGE_SIZE)}
            className="px-4 py-1.5 text-xs rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] hover:bg-[var(--bg-elevated)]"
          >
            {t("showMore")} ({remaining} {t("remaining")})
          </button>
        </div>
      )}
    </section>
  );
}
