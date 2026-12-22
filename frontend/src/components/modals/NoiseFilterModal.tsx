import { useEffect, useState } from "react";
import { X, Plus, Trash2, RotateCcw } from "lucide-react";
import { api } from "../../api/client";
import type { NoiseRule } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { formatCount } from "../../utils/format";
import { useEscapeKey } from "./useEscapeKey";

export function NoiseFilterModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const t = useT();
  const [rules, setRules] = useState<NoiseRule[]>([]);
  const [newPattern, setNewPattern] = useState("");
  const { dashboard, hideNoiseOnlyCommits, setHideNoiseOnlyCommits, refreshDashboard, setToast } = useAppStore();

  useEscapeKey(open, onClose);

  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    api
      .listNoiseRules()
      .then((res) => {
        if (!cancelled) setRules(res);
      })
      .catch((err) => {
        if (!cancelled) setToast(String(err));
      });
    return () => {
      cancelled = true;
    };
  }, [open, setToast]);

  if (!open) return null;

  const saveAndApply = async (next: NoiseRule[]) => {
    const prev = rules;
    setRules(next);
    try {
      await api.saveNoiseRules(next);
      await refreshDashboard();
    } catch (err) {
      setRules(prev);
      setToast(String(err));
    }
  };

  const handleReset = async () => {
    try {
      const reset = await api.resetNoiseRulesToDefault();
      setRules(reset);
      await refreshDashboard();
    } catch (err) {
      setToast(String(err));
    }
  };

  const addPattern = () => {
    const p = newPattern.trim();
    if (!p) return;
    setNewPattern("");
    void saveAndApply([...rules, { id: 0, pattern: p, category: "custom", enabled: true, isPreset: false }]);
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-xl max-h-[85vh] rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] flex flex-col"
      >
        <div className="p-4 border-b border-[var(--border-default)] flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("noiseFilterRulesTitle")}</h2>
          <div className="flex items-center gap-2">
            <button
              onClick={() => void handleReset()}
              className="text-xs px-2 py-1 rounded border border-[var(--border-default)] flex items-center gap-1"
            >
              <RotateCcw className="w-3 h-3" /> {t("resetPresets")}
            </button>
            <button onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        <div className="p-4 space-y-4 overflow-y-auto text-xs">
          {dashboard && (
            <div className="p-2.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-muted)]">
              {t("currentWindowImpact")} <b>{formatCount(dashboard.noiseImpact.excludedFiles)}</b> {t("fileChangesExcluded")} (
              <span className="text-[var(--stat-add)]">+{formatCount(dashboard.noiseImpact.excludedAdditions)}</span> /{" "}
              <span className="text-[var(--stat-del)]">-{formatCount(dashboard.noiseImpact.excludedDeletions)}</span>)
            </div>
          )}

          <label className="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              checked={hideNoiseOnlyCommits}
              onChange={(e) => setHideNoiseOnlyCommits(e.target.checked)}
              className="accent-[#1f6feb]"
            />
            <span>{t("hideNoiseOnlyCommits")}</span>
          </label>

          <div className="flex gap-2">
            <input
              value={newPattern}
              onChange={(e) => setNewPattern(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && addPattern()}
              placeholder={t("addGlobPatternPlaceholder")}
              className="flex-1 px-2.5 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] font-mono"
            />
            <button onClick={addPattern} className="px-3 py-1.5 rounded bg-[#238636] text-white flex items-center gap-1">
              <Plus className="w-3.5 h-3.5" /> {t("add")}
            </button>
          </div>

          <div className="divide-y divide-[var(--border-default)] border border-[var(--border-default)] rounded">
            {rules.map((r, idx) => (
              <div key={`${r.pattern}-${idx}`} className="px-2.5 py-1.5 flex items-center justify-between gap-2">
                <label className="flex items-center gap-2 cursor-pointer min-w-0">
                  <input
                    type="checkbox"
                    checked={r.enabled}
                    onChange={() => {
                      const next = rules.map((item, i) => (i === idx ? { ...item, enabled: !item.enabled } : item));
                      void saveAndApply(next);
                    }}
                    className="accent-[#1f6feb]"
                  />
                  <span className="font-mono truncate">{r.pattern}</span>
                  <span className="text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-elevated)] text-[var(--text-muted)]">{r.category}</span>
                </label>
                {!r.isPreset && (
                  <button
                    onClick={() => void saveAndApply(rules.filter((_, i) => i !== idx))}
                    className="text-[#f85149] p-1"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
