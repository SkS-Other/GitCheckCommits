import { Download, Filter } from "lucide-react";
import { isCommitsOnlySelection, useAppStore } from "../../store/useAppStore";
import type { MetricType, PeriodPreset } from "../../api/types";
import { usePlural, useT } from "../../i18n";
import { RepoOwnerIcon } from "../common/AuthorAvatar";

export function FilterHeader({ onOpenExport, onOpenNoise }: { onOpenExport: () => void; onOpenNoise: () => void }) {
  const t = useT();
  const plural = usePlural();
  const {
    repos,
    selectedRepoIds,
    settings,
    branches,
    branchMode,
    branchName,
    periodPreset,
    metric,
    excludeMerges,
    firstParent,
    noiseFilterEnabled,
    dashboard,
    setBranchFilter,
    setPeriodPreset,
    setMetric,
    setExcludeMerges,
    setFirstParent,
    setNoiseFilterEnabled,
  } = useAppStore();

  const selectedRepos = repos.filter((r) => selectedRepoIds.includes(r.id));
  const singleRepo = selectedRepos.length === 1 ? selectedRepos[0] : null;
  const commitsOnly = isCommitsOnlySelection(repos, selectedRepoIds);

  const granLabel =
    dashboard?.resolvedGranularity === "day"
      ? t("granDay")
      : dashboard?.resolvedGranularity === "month"
      ? t("granMonth")
      : t("granWeek");
  const branchLabel = branchMode === "all" ? t("allBranches") : branchMode === "specific" ? branchName : t("defaultBranch");

  return (
    <header className="flex flex-wrap items-start justify-between gap-4 pb-4 border-b border-[var(--border-default)]">
      <div>
        <div className="flex flex-wrap items-center gap-3">
          <h1 className="text-2xl font-semibold tracking-tight">{t("contributors")}</h1>
          {singleRepo && (
            <span className="inline-flex items-center gap-2 px-2.5 py-1 rounded-full text-xs border border-[var(--border-default)] bg-[var(--bg-surface)]">
              <RepoOwnerIcon
                ownerName={singleRepo.ownerName}
                ownerAvatarUrl={singleRepo.ownerAvatarUrl}
                onlineEnabled={settings.avatarsOnlineEnabled}
                sizeClass="w-4 h-4"
              />
              <span className="font-medium">
                {singleRepo.ownerName ? (
                  <>
                    <span className="text-[var(--text-muted)]">{singleRepo.ownerName} / </span>
                    {singleRepo.name}
                  </>
                ) : (
                  singleRepo.name
                )}
              </span>
            </span>
          )}
          {selectedRepos.length > 1 && (
            <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs border border-[var(--border-default)] bg-[var(--bg-surface)] text-[var(--text-muted)]">
              {plural("reposSelectedPlural", selectedRepos.length)}
            </span>
          )}
        </div>
        <p className="text-xs text-[var(--text-muted)] mt-1">
          {t("contributionsPer")} {granLabel} {t("toBranch")} {branchLabel}
          {excludeMerges ? t("excludingMerges") : t("includingMerges")}
          {noiseFilterEnabled && dashboard?.noiseImpact?.activeRulesCount
            ? ` • ${dashboard.noiseImpact.activeRulesCount} ${t("noiseRulesActive")}`
            : ""}
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-2 text-xs">
        <select
          value={branchMode === "specific" ? `specific:${branchName}` : branchMode}
          onChange={(e) => {
            const v = e.target.value;
            if (v === "default" || v === "all") setBranchFilter(v);
            else setBranchFilter("specific", v.replace("specific:", ""));
          }}
          className="px-2.5 py-1.5 rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)]"
        >
          <option value="default">{t("branchDefault")}</option>
          <option value="all">{t("branchAll")}</option>
          {branches.map((b) => (
            <option key={b} value={`specific:${b}`}>
              {t("branchPrefix")} {b}
            </option>
          ))}
        </select>

        <select
          value={periodPreset}
          onChange={(e) => setPeriodPreset(e.target.value as PeriodPreset)}
          className="px-2.5 py-1.5 rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)]"
        >
          <option value="all">{t("periodAll")}</option>
          <option value="30d">{t("period30d")}</option>
          <option value="3m">{t("period3m")}</option>
          <option value="1y">{t("period1y")}</option>
          {periodPreset === "custom" && <option value="custom">{t("periodCustom")}</option>}
        </select>

        <select
          value={metric}
          onChange={(e) => setMetric(e.target.value as MetricType)}
          title={commitsOnly ? t("lineStatsUnavailableCommitsOnly") : undefined}
          className="px-2.5 py-1.5 rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)]"
        >
          <option value="commits">{t("metricCommits")}</option>
          <option value="additions" disabled={commitsOnly}>
            {t("metricAdditions")}{commitsOnly ? ` ${t("notApplicable")}` : ""}
          </option>
          <option value="deletions" disabled={commitsOnly}>
            {t("metricDeletions")}{commitsOnly ? ` ${t("notApplicable")}` : ""}
          </option>
        </select>

        <label className="flex items-center gap-1.5 px-2.5 py-1.5 rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)] cursor-pointer">
          <input
            type="checkbox"
            checked={excludeMerges}
            onChange={(e) => setExcludeMerges(e.target.checked)}
            className="accent-[#1f6feb]"
          />
          <span>{t("noMerges")}</span>
        </label>

        <label
          title={t("firstParentHint")}
          className="flex items-center gap-1.5 px-2.5 py-1.5 rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)] cursor-pointer"
        >
          <input
            type="checkbox"
            checked={firstParent}
            onChange={(e) => setFirstParent(e.target.checked)}
            className="accent-[#1f6feb]"
          />
          <span>{t("firstParentLabel")}</span>
        </label>

        {!commitsOnly && (
          <div className="flex items-center rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)]">
            <label className="flex items-center gap-1.5 px-2.5 py-1.5 cursor-pointer">
              <input
                type="checkbox"
                checked={noiseFilterEnabled}
                onChange={(e) => setNoiseFilterEnabled(e.target.checked)}
                className="accent-[#1f6feb]"
              />
              <span>{t("noiseFilter")}</span>
            </label>
            <button
              onClick={onOpenNoise}
              title={t("configureNoiseRules")}
              className="px-2 py-1.5 border-l border-[var(--border-default)] hover:bg-[var(--bg-surface)]"
            >
              <Filter className="w-3.5 h-3.5" />
            </button>
          </div>
        )}

        <button
          onClick={onOpenExport}
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-[#238636] hover:bg-[#2ea043] text-white font-medium"
        >
          <Download className="w-3.5 h-3.5" /> {t("exportBtn")}
        </button>
      </div>
    </header>
  );
}
