export function DashboardSkeleton() {
  return (
    <div data-testid="dashboard-skeleton" aria-busy="true" className="space-y-5 animate-pulse">
      <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-canvas)] p-4 space-y-3">
        <div className="h-4 w-40 rounded bg-[var(--bg-elevated)]" />
        <div className="h-3 w-64 rounded bg-[var(--bg-elevated)]" />
        <div className="h-[220px] rounded bg-[var(--bg-surface)]" />
      </div>
      <div className="rounded-lg border border-[var(--border-default)] bg-[var(--bg-canvas)] p-4 space-y-3">
        <div className="h-4 w-36 rounded bg-[var(--bg-elevated)]" />
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {[0, 1, 2].map((i) => (
            <div key={i} className="rounded-lg border border-[var(--border-default)] p-3 space-y-2">
              <div className="flex items-center gap-2">
                <div className="w-8 h-8 rounded-full bg-[var(--bg-elevated)]" />
                <div className="h-3 w-28 rounded bg-[var(--bg-elevated)]" />
              </div>
              <div className="h-[120px] rounded bg-[var(--bg-surface)]" />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
