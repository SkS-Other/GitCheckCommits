import { useEffect, useMemo, useRef, useState } from "react";
import { Calendar, ChevronLeft, ChevronRight, X } from "lucide-react";
import { useT } from "../../i18n";

export interface DateRangePickerProps {
  from: string;
  to: string;
  onChange: (from: string, to: string) => void;
  minDate?: string;
  maxDate?: string;
  locale?: string;
}

const DAY_MS = 86_400_000;

function toISODateUTC(year: number, month: number, day: number): string {
  const m = String(month + 1).padStart(2, "0");
  const d = String(day).padStart(2, "0");
  return `${year}-${m}-${d}`;
}

function parseISODateUTC(value: string): { year: number; month: number; day: number } | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
  if (!match) return null;
  return {
    year: Number(match[1]),
    month: Number(match[2]) - 1,
    day: Number(match[3]),
  };
}

function getTodayISO(): string {
  const now = new Date();
  return toISODateUTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate());
}

function shiftDaysISO(baseISO: string, deltaDays: number): string {
  const parsed = parseISODateUTC(baseISO);
  if (!parsed) return baseISO;
  const ms = Date.UTC(parsed.year, parsed.month, parsed.day) + deltaDays * DAY_MS;
  return new Date(ms).toISOString().slice(0, 10);
}

function formatTriggerDate(iso: string, locale: string): string {
  const parsed = parseISODateUTC(iso);
  if (!parsed) return iso;
  try {
    return new Intl.DateTimeFormat(locale, {
      day: "numeric",
      month: "short",
      year: "numeric",
      timeZone: "UTC",
    }).format(new Date(Date.UTC(parsed.year, parsed.month, parsed.day)));
  } catch {
    return iso;
  }
}

function formatMonthYear(year: number, month: number, locale: string): string {
  try {
    return new Intl.DateTimeFormat(locale, {
      month: "long",
      year: "numeric",
      timeZone: "UTC",
    }).format(new Date(Date.UTC(year, month, 1)));
  } catch {
    return `${year}-${String(month + 1).padStart(2, "0")}`;
  }
}

export function DateRangePicker({
  from,
  to,
  onChange,
  minDate,
  maxDate,
  locale = "en",
}: DateRangePickerProps) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [draftFrom, setDraftFrom] = useState<string>("");
  const [hoverDate, setHoverDate] = useState<string>("");
  const rootRef = useRef<HTMLDivElement>(null);

  const todayISO = useMemo(() => getTodayISO(), []);

  const initialView = useMemo(() => {
    const anchor = parseISODateUTC(to || from || todayISO);
    if (anchor) return { year: anchor.year, month: anchor.month };
    const now = new Date();
    return { year: now.getUTCFullYear(), month: now.getUTCMonth() };
  }, [from, to, todayISO]);

  const [viewYear, setViewYear] = useState(initialView.year);
  const [viewMonth, setViewMonth] = useState(initialView.month);

  useEffect(() => {
    if (open) {
      const anchor = parseISODateUTC(to || from || todayISO);
      if (anchor) {
        setViewYear(anchor.year);
        setViewMonth(anchor.month);
      }
      setDraftFrom("");
      setHoverDate("");
    }
  }, [open, from, to, todayISO]);

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
      }
    };
    window.addEventListener("mousedown", onPointerDown);
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("mousedown", onPointerDown);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const weekdayLabels = useMemo(() => {
    // Monday-first: 2024-01-01 is a Monday (UTC)
    const fmt = new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" });
    return Array.from({ length: 7 }, (_, i) => {
      const label = fmt.format(new Date(Date.UTC(2024, 0, 1 + i)));
      return label.replace(/\.$/, "");
    });
  }, [locale]);

  const calendarCells = useMemo(() => {
    const firstOfMonth = new Date(Date.UTC(viewYear, viewMonth, 1));
    const daysInMonth = new Date(Date.UTC(viewYear, viewMonth + 1, 0)).getUTCDate();
    // Monday-first offset (0 = Mon, ..., 6 = Sun)
    const mondayOffset = (firstOfMonth.getUTCDay() + 6) % 7;

    const cells: Array<{ iso: string; day: number } | null> = [];
    for (let i = 0; i < mondayOffset; i += 1) cells.push(null);
    for (let d = 1; d <= daysInMonth; d += 1) {
      cells.push({ iso: toISODateUTC(viewYear, viewMonth, d), day: d });
    }
    while (cells.length % 7 !== 0) cells.push(null);
    return cells;
  }, [viewYear, viewMonth]);

  const activeStart = draftFrom || from;
  const activeEnd = draftFrom ? hoverDate : to;
  const rangeStart =
    activeStart && activeEnd ? (activeStart <= activeEnd ? activeStart : activeEnd) : activeStart;
  const rangeEnd =
    activeStart && activeEnd ? (activeStart <= activeEnd ? activeEnd : activeStart) : "";

  const isDisabled = (iso: string) => {
    if (minDate && iso < minDate) return true;
    if (maxDate && iso > maxDate) return true;
    return false;
  };

  const handleDayClick = (iso: string) => {
    if (isDisabled(iso)) return;
    if (!draftFrom) {
      setDraftFrom(iso);
      setHoverDate(iso);
      return;
    }
    const nextFrom = draftFrom <= iso ? draftFrom : iso;
    const nextTo = draftFrom <= iso ? iso : draftFrom;
    setDraftFrom("");
    setHoverDate("");
    onChange(nextFrom, nextTo);
    setOpen(false);
  };

  const applyPreset = (preset: "30d" | "90d" | "thisYear" | "lastYear") => {
    const nowYear = new Date().getUTCFullYear();
    let nextFrom = "";
    let nextTo = todayISO;
    if (preset === "30d") {
      nextFrom = shiftDaysISO(todayISO, -29);
    } else if (preset === "90d") {
      nextFrom = shiftDaysISO(todayISO, -89);
    } else if (preset === "thisYear") {
      nextFrom = `${nowYear}-01-01`;
      nextTo = todayISO;
    } else {
      nextFrom = `${nowYear - 1}-01-01`;
      nextTo = `${nowYear - 1}-12-31`;
    }
    setDraftFrom("");
    setHoverDate("");
    onChange(nextFrom, nextTo);
    setOpen(false);
  };

  const handlePrevMonth = () => {
    if (viewMonth === 0) {
      setViewYear((y) => y - 1);
      setViewMonth(11);
    } else {
      setViewMonth((m) => m - 1);
    }
  };

  const handleNextMonth = () => {
    if (viewMonth === 11) {
      setViewYear((y) => y + 1);
      setViewMonth(0);
    } else {
      setViewMonth((m) => m + 1);
    }
  };

  const handleClear = (e: React.MouseEvent) => {
    e.stopPropagation();
    setDraftFrom("");
    setHoverDate("");
    onChange("", "");
  };

  const hasValue = Boolean(from || to);
  const triggerText = hasValue
    ? `${from ? formatTriggerDate(from, locale) : "…"} → ${to ? formatTriggerDate(to, locale) : "…"}`
    : t("selectDateRange");

  return (
    <div ref={rootRef} className="relative inline-flex items-center">
      <button
        type="button"
        aria-haspopup="dialog"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
        className="inline-flex items-center gap-1.5 text-[11px] px-2.5 py-1 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[var(--text-primary)] hover:border-[#58a6ff] transition-colors cursor-pointer whitespace-nowrap"
      >
        <Calendar className="w-3.5 h-3.5 text-[var(--text-muted)] shrink-0" />
        <span className={hasValue ? "text-[var(--text-primary)]" : "text-[var(--text-muted)]"}>
          {triggerText}
        </span>
        {hasValue && (
          <span
            role="button"
            tabIndex={0}
            aria-label={t("clearLabel")}
            onClick={handleClear}
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                e.stopPropagation();
                setDraftFrom("");
                setHoverDate("");
                onChange("", "");
              }
            }}
            className="ml-0.5 p-0.5 rounded hover:bg-[var(--bg-surface)] text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
          >
            <X className="w-3 h-3" />
          </span>
        )}
      </button>

      {open && (
        <div
          role="dialog"
          aria-label={t("selectDateRange")}
          className="absolute left-0 top-full mt-1.5 z-50 rounded-xl border border-[var(--border-default)] bg-[var(--bg-surface)] shadow-2xl overflow-hidden flex flex-col sm:flex-row"
        >
          {/* Presets column */}
          <div className="flex sm:flex-col gap-1 p-2 border-b sm:border-b-0 sm:border-r border-[var(--border-default)] bg-[var(--bg-canvas)]/40 sm:w-32 shrink-0 overflow-x-auto">
            {(
              [
                { id: "30d", label: t("preset30d") },
                { id: "90d", label: t("preset90d") },
                { id: "thisYear", label: t("presetThisYear") },
                { id: "lastYear", label: t("presetLastYear") },
              ] as const
            ).map((p) => (
              <button
                key={p.id}
                type="button"
                onClick={() => applyPreset(p.id)}
                className="text-left text-[11px] px-2.5 py-1.5 rounded-md text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition-colors whitespace-nowrap cursor-pointer"
              >
                {p.label}
              </button>
            ))}
          </div>

          {/* Calendar grid */}
          <div className="p-3 w-[252px] shrink-0 space-y-2.5">
            <div className="flex items-center justify-between gap-2">
              <button
                type="button"
                aria-label={t("previousMonth")}
                onClick={handlePrevMonth}
                className="p-1 rounded-md text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] cursor-pointer"
              >
                <ChevronLeft className="w-4 h-4" />
              </button>
              <span className="text-xs font-semibold text-[var(--text-primary)] capitalize">
                {formatMonthYear(viewYear, viewMonth, locale)}
              </span>
              <button
                type="button"
                aria-label={t("nextMonth")}
                onClick={handleNextMonth}
                className="p-1 rounded-md text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] cursor-pointer"
              >
                <ChevronRight className="w-4 h-4" />
              </button>
            </div>

            <div className="grid grid-cols-7 gap-0.5 text-center">
              {weekdayLabels.map((lbl, idx) => (
                <div
                  key={`${lbl}-${idx}`}
                  className="text-[10px] font-medium text-[var(--text-muted)] py-0.5 capitalize"
                >
                  {lbl}
                </div>
              ))}
            </div>

            <div
              className="grid grid-cols-7 gap-0.5"
              onMouseLeave={() => {
                if (draftFrom) setHoverDate(draftFrom);
              }}
            >
              {calendarCells.map((cell, idx) => {
                if (!cell) return <div key={`empty-${idx}`} className="h-7 w-7" />;
                const disabled = isDisabled(cell.iso);
                const isStart = Boolean(rangeStart && cell.iso === rangeStart);
                const isEnd = Boolean(rangeEnd && cell.iso === rangeEnd);
                const isSelected = isStart || isEnd;
                const isInRange = Boolean(
                  rangeStart && rangeEnd && cell.iso > rangeStart && cell.iso < rangeEnd
                );
                const isToday = cell.iso === todayISO;

                return (
                  <button
                    key={cell.iso}
                    type="button"
                    disabled={disabled}
                    aria-label={cell.iso}
                    aria-pressed={isSelected}
                    onMouseEnter={() => {
                      if (draftFrom && !disabled) setHoverDate(cell.iso);
                    }}
                    onClick={() => handleDayClick(cell.iso)}
                    className={`h-7 w-7 mx-auto rounded-md text-[11px] tabular-nums transition-colors cursor-pointer disabled:opacity-35 disabled:cursor-not-allowed ${
                      isSelected
                        ? "bg-[#1f6feb] text-white font-semibold"
                        : isInRange
                        ? "bg-[#1f6feb]/15 text-[var(--text-primary)]"
                        : "text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
                    } ${isToday && !isSelected ? "ring-1 ring-[#1f6feb]/60" : ""}`}
                  >
                    {cell.day}
                  </button>
                );
              })}
            </div>

            <div className="pt-2 border-t border-[var(--border-default)] flex items-center justify-between">
              <span className="text-[10px] text-[var(--text-muted)] truncate">
                {draftFrom
                  ? `${formatTriggerDate(draftFrom, locale)} → …`
                  : hasValue
                  ? triggerText
                  : ""}
              </span>
              <button
                type="button"
                onClick={() => {
                  setDraftFrom("");
                  setHoverDate("");
                  onChange("", "");
                  setOpen(false);
                }}
                className="text-[11px] text-[var(--text-muted)] hover:text-[var(--text-primary)] px-2 py-0.5 rounded hover:bg-[var(--bg-elevated)] cursor-pointer shrink-0"
              >
                {t("clearLabel")}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
