import { act, fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useAppStore } from "../../store/useAppStore";
import { SupportModal } from "./SupportModal";

describe("SupportModal", () => {
  beforeEach(() => {
    useAppStore.setState({
      settings: {
        theme: "dark",
        avatarsOnlineEnabled: false,
        gitBinaryPath: "",
        autoCheckUpdates: true,
        language: "en",
      },
    });
  });

  it("does not render when closed", () => {
    render(<SupportModal open={false} onClose={() => {}} />);
    expect(screen.queryByText("Support GitCheckCommits")).toBeNull();
  });

  it("renders GitHub Star link and wallet addresses", () => {
    render(<SupportModal open={true} onClose={() => {}} />);

    const starLink = screen.getByRole("link", { name: /Star on GitHub/i });
    expect(starLink.getAttribute("href")).toBe("https://github.com/krl76/GitCheckCommits");
    expect(starLink.getAttribute("target")).toBe("_blank");

    expect(screen.getByText("TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2")).toBeTruthy();
    expect(screen.getByText("UQB0h_Gs3HIf4EeXoZ-GnGuSddBvXbDjEMRC2-UjHy3uSwde")).toBeTruthy();
  });

  it("copies wallet address and shows Copied feedback", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });

    render(<SupportModal open={true} onClose={() => {}} />);

    const copyBtn = screen.getByRole("button", { name: /Copy address USDT \(TRC-20\) \/ TRX/i });
    await act(async () => {
      fireEvent.click(copyBtn);
    });

    expect(writeText).toHaveBeenCalledWith("TAptNkqTNKFEdSrQs1h95PRCKcUWHnxuy2");
    expect(await screen.findByText("Copied")).toBeTruthy();
  });

  it("calls onClose on Escape key", () => {
    const onClose = vi.fn();
    render(<SupportModal open={true} onClose={onClose} />);

    fireEvent.keyDown(document, { key: "Escape" });
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
