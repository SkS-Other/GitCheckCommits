import { describe, it, expect, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import { UpdateProgressBar } from "./UpdateProgressBar";
import { useAppStore } from "../../store/useAppStore";

describe("UpdateProgressBar", () => {
  beforeEach(() => {
    useAppStore.setState((s) => ({
      settings: { ...s.settings, language: "ru" },
    }));
  });

  it("shows connecting state with indeterminate slider before first byte arrives", () => {
    render(
      <UpdateProgressBar
        progress={{ stage: "downloading", downloaded: 0, total: 0, percent: 0, message: "" }}
      />
    );

    expect(screen.getByText("Подключение...")).toBeTruthy();
    expect(screen.getByText("...")).toBeTruthy();
    const bar = screen.getByRole("progressbar");
    expect(bar.getAttribute("aria-valuenow")).toBeNull();
    const inner = bar.firstElementChild as HTMLElement;
    expect(inner.className).toContain("update-indeterminate");
    expect(inner.style.width).toBe("");
  });

  it("shows determinate MB and percentage once total size is known", () => {
    render(
      <UpdateProgressBar
        progress={{
          stage: "downloading",
          downloaded: 5 * 1024 * 1024,
          total: 20 * 1024 * 1024,
          percent: 25,
          message: "Downloading update...",
        }}
      />
    );

    expect(screen.getByText("Скачивание обновления...")).toBeTruthy();
    expect(screen.getByText("5.0 / 20.0 MB · 25%")).toBeTruthy();
    const bar = screen.getByRole("progressbar");
    expect(bar.getAttribute("aria-valuenow")).toBe("25");
    const inner = bar.firstElementChild as HTMLElement;
    expect(inner.style.width).toBe("25%");
    expect(inner.className).not.toContain("update-indeterminate");
  });

  it("shows downloaded MB with indeterminate slider when Content-Length is unknown", () => {
    render(
      <UpdateProgressBar
        progress={{
          stage: "downloading",
          downloaded: 3.5 * 1024 * 1024,
          total: 0,
          percent: 0,
          message: "Downloading update...",
        }}
      />
    );

    expect(screen.getByText("Скачивание обновления...")).toBeTruthy();
    expect(screen.getByText("3.5 MB")).toBeTruthy();
    const inner = screen.getByRole("progressbar").firstElementChild as HTMLElement;
    expect(inner.className).toContain("update-indeterminate");
  });
});
