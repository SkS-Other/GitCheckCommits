import { describe, expect, it } from "vitest";
import { prefersReducedMotion } from "./motion";

describe("prefersReducedMotion", () => {
  it("reflects matchMedia result", () => {
    const original = window.matchMedia;
    try {
      window.matchMedia = ((query: string) => ({ matches: query.includes("reduce"), media: query })) as typeof window.matchMedia;
      expect(prefersReducedMotion()).toBe(true);
      window.matchMedia = ((query: string) => ({ matches: false, media: query })) as typeof window.matchMedia;
      expect(prefersReducedMotion()).toBe(false);
    } finally {
      window.matchMedia = original;
    }
  });
});
