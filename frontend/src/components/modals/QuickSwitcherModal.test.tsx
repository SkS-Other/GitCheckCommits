import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";
import type { GitHubProfile, Repository } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { QuickSwitcherModal } from "./QuickSwitcherModal";

function makeRepo(overrides: Partial<Repository> & Pick<Repository, "id" | "name">): Repository {
  return {
    sourceType: "local",
    sourceLocation: `/repos/${overrides.name}`,
    cachePath: `/cache/${overrides.name}`,
    defaultBranch: "main",
    hasToken: false,
    lastSyncedAt: 1700000000,
    lastError: "",
    createdAt: 1700000000,
    ...overrides,
  };
}

function makeProfile(overrides: Partial<GitHubProfile> & Pick<GitHubProfile, "id" | "login">): GitHubProfile {
  return {
    displayName: overrides.login,
    avatarUrl: "",
    bio: "",
    company: "",
    location: "",
    blog: "",
    htmlUrl: `https://github.com/${overrides.login}`,
    publicRepos: 5,
    followers: 10,
    following: 3,
    githubCreatedAt: 1600000000,
    isSelf: false,
    hasToken: false,
    lastSyncedAt: 1700000000,
    lastError: "",
    createdAt: 1700000000,
    ...overrides,
  };
}

describe("QuickSwitcherModal", () => {
  const selectOnlyRepo = vi.fn();
  const selectOnlyProfile = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    useAppStore.setState({
      repos: [
        makeRepo({ id: 1, name: "alpha-api", ownerName: "acme", sourceType: "remote" }),
        makeRepo({ id: 2, name: "beta-web", sourceType: "local" }),
      ],
      profiles: [
        makeProfile({ id: 10, login: "octocat", displayName: "The Octocat" }),
      ],
      selectOnlyRepo,
      selectOnlyProfile,
    });
  });

  it("renders nothing when open is false", () => {
    render(<QuickSwitcherModal open={false} onClose={() => {}} />);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("lists repos and profiles and filters live as the user types", () => {
    render(<QuickSwitcherModal open={true} onClose={() => {}} />);

    expect(screen.getByText("alpha-api")).toBeTruthy();
    expect(screen.getByText("beta-web")).toBeTruthy();
    expect(screen.getByText("The Octocat")).toBeTruthy();

    const input = screen.getByLabelText("Jump to repository or GitHub profile");
    fireEvent.change(input, { target: { value: "octo" } });

    expect(screen.queryByText("alpha-api")).toBeNull();
    expect(screen.queryByText("beta-web")).toBeNull();
    expect(screen.getByText("The Octocat")).toBeTruthy();

    fireEvent.change(input, { target: { value: "nonexistent-xyz" } });
    expect(screen.getByText("No repositories or profiles match your search.")).toBeTruthy();
  });

  it("supports arrow key navigation and Enter to select a repository", () => {
    const onClose = vi.fn();
    render(<QuickSwitcherModal open={true} onClose={onClose} />);

    const input = screen.getByLabelText("Jump to repository or GitHub profile");
    fireEvent.keyDown(input, { key: "ArrowDown" });
    fireEvent.keyDown(input, { key: "Enter" });

    expect(selectOnlyRepo).toHaveBeenCalledWith(2);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("selects a profile with ArrowUp wrap-around and Enter", () => {
    const onClose = vi.fn();
    render(<QuickSwitcherModal open={true} onClose={onClose} />);

    const input = screen.getByLabelText("Jump to repository or GitHub profile");
    fireEvent.keyDown(input, { key: "ArrowUp" });
    fireEvent.keyDown(input, { key: "Enter" });

    expect(selectOnlyProfile).toHaveBeenCalledWith(10);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("selects an item on click", () => {
    const onClose = vi.fn();
    render(<QuickSwitcherModal open={true} onClose={onClose} />);

    fireEvent.click(screen.getByText("alpha-api"));
    expect(selectOnlyRepo).toHaveBeenCalledWith(1);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("closes on Escape and backdrop click", () => {
    const onClose = vi.fn();
    render(<QuickSwitcherModal open={true} onClose={onClose} />);

    fireEvent.keyDown(document, { key: "Escape" });
    expect(onClose).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByTestId("quick-switcher-backdrop"));
    expect(onClose).toHaveBeenCalledTimes(2);
  });
});
