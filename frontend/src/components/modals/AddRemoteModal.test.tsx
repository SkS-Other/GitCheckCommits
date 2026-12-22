import { act, fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

vi.mock("../../api/client", () => ({
  api: {
    probeRemoteRepo: vi.fn(),
    addRemoteRepo: vi.fn(),
    syncRepo: vi.fn().mockResolvedValue(undefined),
  },
}));

import { api } from "../../api/client";
import { useAppStore } from "../../store/useAppStore";
import { AddRemoteModal } from "./AddRemoteModal";

describe("AddRemoteModal", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useAppStore.setState({
      settings: { theme: "dark", avatarsOnlineEnabled: true, gitBinaryPath: "" },
      refreshRepos: vi.fn().mockResolvedValue(undefined),
      selectOnlyRepo: vi.fn(),
      setToast: vi.fn(),
    });
  });

  it("probes remote URL on input, shows avatar and repo name, and adds in commits_only mode", async () => {
    vi.useFakeTimers();
    try {
      vi.mocked(api.probeRemoteRepo).mockResolvedValue({
        reachable: true,
        sanitizedUrl: "https://github.com/White-whales-Team/Tonix",
        name: "Tonix",
        ownerName: "White-whales-Team",
        ownerAvatarUrl: "https://github.com/White-whales-Team.png?size=64",
        defaultBranch: "main",
        branchCount: 3,
        error: "",
      });
      vi.mocked(api.addRemoteRepo).mockResolvedValue({
        id: 12,
        name: "Tonix",
        sourceType: "remote",
        sourceLocation: "https://github.com/White-whales-Team/Tonix",
        cachePath: "/cache/tonix.git",
        cloneMode: "commits_only",
        defaultBranch: "main",
        hasToken: false,
        lastSyncedAt: null,
        lastError: "",
        createdAt: 1700000000,
      });

      const onClose = vi.fn();
      render(<AddRemoteModal open={true} onClose={onClose} />);

      const urlInput = screen.getByPlaceholderText(/github\.com\/owner\/repo/i);
      fireEvent.change(urlInput, { target: { value: "https://github.com/White-whales-Team/Tonix" } });

      await act(async () => {
        vi.advanceTimersByTime(500);
        await Promise.resolve();
      });

      expect(api.probeRemoteRepo).toHaveBeenCalledWith("https://github.com/White-whales-Team/Tonix", "");
      expect(screen.getByText("Tonix")).toBeTruthy();
      expect(screen.getByText("White-whales-Team/Tonix")).toBeTruthy();
      expect(screen.getByText(/Accessible • main • 3 branches/)).toBeTruthy();
      const avatarImg = screen.getByAltText("White-whales-Team") as HTMLImageElement;
      expect(avatarImg.src).toContain("https://github.com/White-whales-Team.png?size=64");

      fireEvent.click(screen.getByRole("button", { name: /Commits Only \(Fast\)/i }));

      await act(async () => {
        fireEvent.click(screen.getByRole("button", { name: "Add & Index Commits" }));
        await Promise.resolve();
      });

      expect(api.addRemoteRepo).toHaveBeenCalledWith(
        "https://github.com/White-whales-Team/Tonix",
        "",
        "",
        "commits_only"
      );
      expect(api.syncRepo).toHaveBeenCalledWith(12);
      expect(onClose).toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });

  it("blocks adding when probe reports inaccessible repository", async () => {
    vi.useFakeTimers();
    try {
      vi.mocked(api.probeRemoteRepo).mockResolvedValue({
        reachable: false,
        sanitizedUrl: "https://github.com/org/missing",
        name: "missing",
        ownerName: "org",
        ownerAvatarUrl: "",
        defaultBranch: "",
        branchCount: 0,
        error: "git error: repository not found",
      });

      render(<AddRemoteModal open={true} onClose={vi.fn()} />);
      const urlInput = screen.getByPlaceholderText(/github\.com\/owner\/repo/i);
      fireEvent.change(urlInput, { target: { value: "https://github.com/org/missing" } });

      await act(async () => {
        vi.advanceTimersByTime(500);
        await Promise.resolve();
      });

      expect(screen.getByText("Repository not found or access denied")).toBeTruthy();

      await act(async () => {
        fireEvent.click(screen.getByRole("button", { name: "Clone & Index" }));
        await Promise.resolve();
      });

      expect(api.addRemoteRepo).not.toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });
});
