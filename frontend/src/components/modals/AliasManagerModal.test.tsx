import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { vi } from "vitest";

const { mockListAliases, mockSaveAliasGroup } = vi.hoisted(() => ({
  mockListAliases: vi.fn(),
  mockSaveAliasGroup: vi.fn(),
}));

vi.mock("../../api/client", () => ({
  api: {
    listAliases: mockListAliases,
    saveAliasGroup: mockSaveAliasGroup,
    deleteAliasGroup: vi.fn(),
    importMailmap: vi.fn(),
    listRepos: vi.fn().mockResolvedValue([]),
    listRepoGroups: vi.fn().mockResolvedValue([]),
    listWorkspaces: vi.fn().mockResolvedValue([]),
    listBranches: vi.fn().mockResolvedValue([]),
    listGitHubProfiles: vi.fn().mockResolvedValue([]),
    getDashboard: vi.fn().mockResolvedValue(null),
  },
}));

import { AliasManagerModal } from "./AliasManagerModal";

describe("AliasManagerModal", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockSaveAliasGroup.mockResolvedValue({ id: 1 });
  });

  it("uses highest-commit author display name instead of raw email when merging with empty name input", async () => {
    mockListAliases.mockResolvedValue({
      groups: [],
      suggestions: [],
      ungrouped: [
        { emailNorm: "neyro.yt@gmail.com", latestName: "seaG7", commitCount: 469 },
        { emailNorm: "alt@example.com", latestName: "seaG7", commitCount: 70 },
      ],
    });

    render(<AliasManagerModal open={true} onClose={vi.fn()} />);

    const checkboxes = await screen.findAllByRole("checkbox");
    fireEvent.click(checkboxes[0]);
    fireEvent.click(checkboxes[1]);

    const mergeBtn = screen.getByRole("button", { name: /Merge 2/i });
    fireEvent.click(mergeBtn);

    await waitFor(() => {
      expect(mockSaveAliasGroup).toHaveBeenCalledWith(
        expect.objectContaining({
          canonicalName: "seaG7",
          canonicalEmail: "neyro.yt@gmail.com",
          memberEmails: ["neyro.yt@gmail.com", "alt@example.com"],
        })
      );
    });
  });

  it("allows renaming an existing merged group inline", async () => {
    mockListAliases.mockResolvedValue({
      groups: [
        {
          id: 5,
          canonicalName: "neyro.yt@gmail.com",
          canonicalEmail: "neyro.yt@gmail.com",
          avatarColor: "#8957e5",
          memberEmails: ["neyro.yt@gmail.com", "alt@example.com"],
        },
      ],
      suggestions: [],
      ungrouped: [],
    });

    render(<AliasManagerModal open={true} onClose={vi.fn()} />);

    const renameBtn = await screen.findByTitle("Rename group");
    fireEvent.click(renameBtn);

    const input = screen.getByPlaceholderText("Display name") as HTMLInputElement;
    fireEvent.change(input, { target: { value: "seaG7" } });
    fireEvent.click(screen.getByTitle("Save name"));

    await waitFor(() => {
      expect(mockSaveAliasGroup).toHaveBeenCalledWith(
        expect.objectContaining({
          id: 5,
          canonicalName: "seaG7",
        })
      );
    });
  });

  it("allows adding a custom email to an existing group inline", async () => {
    mockListAliases.mockResolvedValue({
      groups: [
        {
          id: 1,
          canonicalName: "krl76",
          canonicalEmail: "k.kornilov2005@yandex.ru",
          avatarColor: "#1f6feb",
          memberEmails: ["k.kornilov2005@yandex.ru"],
        },
      ],
      suggestions: [],
      ungrouped: [],
    });

    render(<AliasManagerModal open={true} onClose={vi.fn()} />);

    const addBtn = await screen.findByRole("button", { name: /Add email/i });
    fireEvent.click(addBtn);

    const input = screen.getByLabelText("Add email to krl76");
    fireEvent.change(input, { target: { value: "  New.Alias@Example.COM " } });
    fireEvent.click(screen.getByRole("button", { name: "Add" }));

    await waitFor(() => {
      expect(mockSaveAliasGroup).toHaveBeenCalledWith(
        expect.objectContaining({
          id: 1,
          canonicalName: "krl76",
          memberEmails: ["k.kornilov2005@yandex.ru", "new.alias@example.com"],
        })
      );
    });
  });

  it("allows removing an email chip from a group but disables removing the last email", async () => {
    mockListAliases.mockResolvedValue({
      groups: [
        {
          id: 2,
          canonicalName: "krl76",
          canonicalEmail: "a@example.com",
          avatarColor: "#1f6feb",
          memberEmails: ["a@example.com", "b@example.com"],
        },
        {
          id: 3,
          canonicalName: "solo",
          canonicalEmail: "solo@example.com",
          avatarColor: "#238636",
          memberEmails: ["solo@example.com"],
        },
      ],
      suggestions: [],
      ungrouped: [],
    });

    render(<AliasManagerModal open={true} onClose={vi.fn()} />);

    const soloRemove = (await screen.findByLabelText("Remove solo@example.com from solo")) as HTMLButtonElement;
    expect(soloRemove.disabled).toBe(true);

    const removeB = screen.getByLabelText("Remove b@example.com from krl76") as HTMLButtonElement;
    expect(removeB.disabled).toBe(false);
    fireEvent.click(removeB);

    await waitFor(() => {
      expect(mockSaveAliasGroup).toHaveBeenCalledWith(
        expect.objectContaining({
          id: 2,
          canonicalName: "krl76",
          canonicalEmail: "a@example.com",
          memberEmails: ["a@example.com"],
        })
      );
    });
  });

  it("adds an ungrouped author to an existing group via drag-and-drop", async () => {
    mockListAliases.mockResolvedValue({
      groups: [
        {
          id: 7,
          canonicalName: "krl76",
          canonicalEmail: "a@example.com",
          avatarColor: "#1f6feb",
          memberEmails: ["a@example.com"],
        },
      ],
      suggestions: [],
      ungrouped: [
        { emailNorm: "dragged@example.com", latestName: "krl76 alt", commitCount: 12 },
      ],
    });

    render(<AliasManagerModal open={true} onClose={vi.fn()} />);

    const authorRow = await screen.findByTestId("ungrouped-author-dragged@example.com");
    const groupCard = screen.getByTestId("alias-group-card-7");

    fireEvent.dragStart(authorRow);
    fireEvent.dragOver(groupCard);
    fireEvent.drop(groupCard);

    await waitFor(() => {
      expect(mockSaveAliasGroup).toHaveBeenCalledWith(
        expect.objectContaining({
          id: 7,
          canonicalName: "krl76",
          memberEmails: ["a@example.com", "dragged@example.com"],
        })
      );
    });
  });

  it("adds selected ungrouped authors to an existing group", async () => {
    mockListAliases.mockResolvedValue({
      groups: [
        {
          id: 9,
          canonicalName: "ShutovKS",
          canonicalEmail: "i@shutovks.ru",
          avatarColor: "#238636",
          memberEmails: ["i@shutovks.ru"],
        },
      ],
      suggestions: [],
      ungrouped: [
        { emailNorm: "bot@shutovks.ru", latestName: "Bot", commitCount: 5 },
      ],
    });

    render(<AliasManagerModal open={true} onClose={vi.fn()} />);

    const checkbox = await screen.findByRole("checkbox");
    fireEvent.click(checkbox);

    fireEvent.click(screen.getByRole("button", { name: /Add to group/i }));

    await waitFor(() => {
      expect(mockSaveAliasGroup).toHaveBeenCalledWith(
        expect.objectContaining({
          id: 9,
          canonicalName: "ShutovKS",
          memberEmails: ["i@shutovks.ru", "bot@shutovks.ru"],
        })
      );
    });
  });
});
