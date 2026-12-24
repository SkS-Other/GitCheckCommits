import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

vi.mock("../charts/ContributorMiniChart", () => ({
  ContributorMiniChart: ({ series }: { series: number[] }) => (
    <div data-testid="mini-chart" data-points={series.length} />
  ),
}));

import type { ContributorSummary, DashboardResponse } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { ContributorGrid } from "./ContributorGrid";

function makeContributor(index: number): ContributorSummary {
  const rank = index + 1;
  return {
    key: `author-${rank}`,
    groupId: rank,
    rank,
    displayName: `Developer ${rank}`,
    primaryEmail: `dev${rank}@example.com`,
    avatarColor: "#1f6feb",
    commits: 100 - index,
    additions: 1000 + rank * 10,
    deletions: 200 + rank * 5,
    series: [1, 2, 3],
    repoBreakdown: [],
  };
}

function makeDashboard(contributors: ContributorSummary[]): DashboardResponse {
  return {
    resolvedGranularity: "week",
    minTimestamp: 1700000000,
    maxTimestamp: 1700604800,
    windowStart: 1700000000,
    windowEnd: 1700604800,
    totalCommits: contributors.reduce((sum, c) => sum + c.commits, 0),
    totalAdditions: contributors.reduce((sum, c) => sum + c.additions, 0),
    totalDeletions: contributors.reduce((sum, c) => sum + c.deletions, 0),
    fullTimeline: [{ timestamp: 1700000000, commits: 10, additions: 100, deletions: 20 }],
    windowBuckets: [{ timestamp: 1700000000, commits: 10, additions: 100, deletions: 20 }],
    sharedMaxY: 10,
    contributors,
    noiseImpact: { excludedFiles: 0, excludedAdditions: 0, excludedDeletions: 0, activeRulesCount: 0 },
  };
}

describe("ContributorGrid", () => {
  beforeEach(() => {
    useAppStore.setState({
      selectedRepoIds: [1],
      searchAuthor: "",
      metric: "commits",
      settings: { theme: "dark", avatarsOnlineEnabled: false, gitBinaryPath: "" },
      dashboard: null,
    });
  });

  it("renders ranking badges and ++/-- stats for contributors", () => {
    const contributors = [
      { ...makeContributor(0), displayName: "Alice", commits: 42, additions: 1250, deletions: 310 },
      { ...makeContributor(1), displayName: "Bob", commits: 15, additions: 400, deletions: 95 },
    ];
    useAppStore.setState({ dashboard: makeDashboard(contributors) });

    render(<ContributorGrid onOpenAliases={vi.fn()} />);

    expect(screen.getByText("#1")).toBeTruthy();
    expect(screen.getByText("#2")).toBeTruthy();
    expect(screen.getByText("Alice")).toBeTruthy();
    expect(screen.getByText("Bob")).toBeTruthy();
    expect(screen.getByText("42 commits")).toBeTruthy();
    expect(screen.getByText("1,250 ++")).toBeTruthy();
    expect(screen.getByText("310 --")).toBeTruthy();
    expect(screen.getByText("15 commits")).toBeTruthy();
    expect(screen.getByText("400 ++")).toBeTruthy();
    expect(screen.getByText("95 --")).toBeTruthy();
    expect(screen.getByText("1,650 ++")).toBeTruthy();
    expect(screen.getByText("405 --")).toBeTruthy();
    expect(screen.getAllByTestId("mini-chart")).toHaveLength(2);
  });

  it("paginates contributor cards with Show more button", () => {
    const contributors = Array.from({ length: 35 }, (_, i) => makeContributor(i));
    useAppStore.setState({ dashboard: makeDashboard(contributors) });

    render(<ContributorGrid onOpenAliases={vi.fn()} />);

    expect(screen.getByText("#1")).toBeTruthy();
    expect(screen.getByText("#30")).toBeTruthy();
    expect(screen.queryByText("#31")).toBeNull();
    expect(screen.getAllByTestId("mini-chart")).toHaveLength(30);

    const showMoreBtn = screen.getByRole("button", { name: "Show more (5 remaining)" });
    fireEvent.click(showMoreBtn);

    expect(screen.getByText("#31")).toBeTruthy();
    expect(screen.getByText("#35")).toBeTruthy();
    expect(screen.getAllByTestId("mini-chart")).toHaveLength(35);
    expect(screen.queryByRole("button", { name: /Show more/ })).toBeNull();
  });

  it("renders empty state when no contributors match", () => {
    useAppStore.setState({ dashboard: makeDashboard([]) });

    render(<ContributorGrid onOpenAliases={vi.fn()} />);

    expect(screen.getByText("No contributions found in the selected range or filters.")).toBeTruthy();
  });

  it("closes card overflow menu on outside click and Escape", () => {
    const contributors = [{ ...makeContributor(0), displayName: "Alice" }];
    useAppStore.setState({ dashboard: makeDashboard(contributors) });

    render(<ContributorGrid onOpenAliases={vi.fn()} />);

    const menuButton = screen.getByTitle("Card actions");

    // Open and close via outside pointerdown
    fireEvent.click(menuButton);
    expect(screen.getByText("View details")).toBeTruthy();
    fireEvent.pointerDown(document.body);
    expect(screen.queryByText("View details")).toBeNull();

    // Open and close via Escape
    fireEvent.click(menuButton);
    expect(screen.getByText("Export card PNG")).toBeTruthy();
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByText("Export card PNG")).toBeNull();
  });
});
