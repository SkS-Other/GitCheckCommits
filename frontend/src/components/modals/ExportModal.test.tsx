import { act, fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

const { toPngMock } = vi.hoisted(() => ({
  toPngMock: vi.fn(),
}));

vi.mock("html-to-image", () => ({
  toPng: toPngMock,
}));

vi.mock("../../api/client", () => ({
  api: {
    exportCSV: vi.fn(),
    exportJSON: vi.fn(),
    exportHTML: vi.fn(),
    exportXLSX: vi.fn(),
    savePNGFile: vi.fn(),
  },
}));

import { api } from "../../api/client";
import { useAppStore } from "../../store/useAppStore";
import { ExportModal } from "./ExportModal";

describe("ExportModal", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useAppStore.setState({
      settings: { theme: "dark", avatarsOnlineEnabled: true, gitBinaryPath: "" },
      setToast: vi.fn(),
      buildQuery: vi.fn().mockReturnValue({
        repoIds: [1],
        branchMode: "default",
        branchName: "",
        excludeMerges: true,
        fromUnix: null,
        toUnix: null,
        metric: "commits",
        granularity: "auto",
        noiseFilterEnabled: true,
        hideNoiseOnlyCommits: false,
        searchAuthor: "",
      }),
    });
  });

  it("exports full dashboard PNG with CORS-safe options and saves file", async () => {
    toPngMock.mockResolvedValue("data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAoAAAAKCAYAAACNMs+9");
    vi.mocked(api.savePNGFile).mockResolvedValue("/tmp/contributors-dashboard.png");

    const dashboardEl = document.createElement("div");
    Object.defineProperty(dashboardEl, "clientWidth", { value: 1200 });
    Object.defineProperty(dashboardEl, "clientHeight", { value: 800 });

    const onClose = vi.fn();
    render(
      <ExportModal
        open={true}
        onClose={onClose}
        getDashboardEl={() => dashboardEl}
        getOverviewChart={() => null}
      />
    );

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /PNG — Full Contributors Dashboard/i }));
      await Promise.resolve();
    });

    expect(toPngMock).toHaveBeenCalledWith(
      dashboardEl,
      expect.objectContaining({
        backgroundColor: "#0d1117",
        skipFonts: true,
        pixelRatio: 2,
        imagePlaceholder: expect.stringMatching(/^data:image\/png;base64,/),
        onImageErrorHandler: expect.any(Function),
      })
    );
    expect(api.savePNGFile).toHaveBeenCalledWith(
      "contributors-dashboard.png",
      "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAoAAAAKCAYAAACNMs+9"
    );
    expect(onClose).toHaveBeenCalled();
  });

  it("displays readable error inside modal if image rendering fails", async () => {
    toPngMock.mockRejectedValue(new Event("error"));

    const dashboardEl = document.createElement("div");
    Object.defineProperty(dashboardEl, "clientWidth", { value: 1000 });
    Object.defineProperty(dashboardEl, "clientHeight", { value: 600 });

    const onClose = vi.fn();
    render(
      <ExportModal
        open={true}
        onClose={onClose}
        getDashboardEl={() => dashboardEl}
        getOverviewChart={() => null}
      />
    );

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /PNG — Full Contributors Dashboard/i }));
      await Promise.resolve();
    });

    expect(screen.getByText(/Failed to render image \(error\)/)).toBeTruthy();
    expect(onClose).not.toHaveBeenCalled();
  });
});
