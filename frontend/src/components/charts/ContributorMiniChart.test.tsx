import { render, screen } from "@testing-library/react";
import { ContributorMiniChart } from "./ContributorMiniChart";

describe("ContributorMiniChart", () => {
  it("renders lightweight svg bars with shared scale", () => {
    const { container } = render(
      <ContributorMiniChart
        buckets={[
          { timestamp: 1700000000, commits: 1, additions: 1, deletions: 0 },
          { timestamp: 1700086400, commits: 2, additions: 2, deletions: 0 },
        ]}
        series={[1, 4]}
        sharedMaxY={4}
        metric="commits"
        isDark
      />
    );
    expect(screen.getByRole("img", { name: "commits" })).toBeTruthy();
    const rects = container.querySelectorAll("rect");
    expect(rects).toHaveLength(2);
    expect(Number(rects[1].getAttribute("height"))).toBeGreaterThan(Number(rects[0].getAttribute("height")));
  });
});
