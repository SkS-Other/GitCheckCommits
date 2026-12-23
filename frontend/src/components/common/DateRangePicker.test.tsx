import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { DateRangePicker } from "./DateRangePicker";

describe("DateRangePicker", () => {
  it("opens popover and closes on Escape", () => {
    const onChange = vi.fn();
    render(<DateRangePicker from="" to="" onChange={onChange} locale="en" />);

    const trigger = screen.getByRole("button", { name: /select date range/i });
    expect(screen.queryByRole("dialog")).toBeNull();

    fireEvent.click(trigger);
    expect(screen.getByRole("dialog")).toBeTruthy();

    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("picks a preset and calls onChange with ISO range", () => {
    const onChange = vi.fn();
    render(<DateRangePicker from="" to="" onChange={onChange} locale="en" />);

    fireEvent.click(screen.getByRole("button", { name: /select date range/i }));
    fireEvent.click(screen.getByRole("button", { name: /last 30 days/i }));

    expect(onChange).toHaveBeenCalledTimes(1);
    const [from, to] = onChange.mock.calls[0] as [string, string];
    expect(from).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(to).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(from < to).toBe(true);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("clears the active range via inline clear button and popover Clear button", () => {
    const onChange = vi.fn();
    render(
      <DateRangePicker from="2026-01-24" to="2026-12-31" onChange={onChange} locale="en" />
    );

    const inlineClear = screen.getByRole("button", { name: /^clear$/i });
    fireEvent.click(inlineClear);
    expect(onChange).toHaveBeenCalledWith("", "");

    onChange.mockClear();
    fireEvent.click(screen.getByRole("button", { name: /jan 24, 2026/i }));
    const dialog = screen.getByRole("dialog");
    expect(dialog).toBeTruthy();

    const footerClear = screen
      .getAllByRole("button", { name: /^clear$/i })
      .find((el) => dialog.contains(el));
    expect(footerClear).toBeTruthy();
    fireEvent.click(footerClear!);
    expect(onChange).toHaveBeenCalledWith("", "");
  });
});
