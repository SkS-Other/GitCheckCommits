package store

import (
	"context"
	"testing"
)

func TestUnifiedProfilesValidation(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	p1, err := st.UpsertGitHubProfile(ctx, GitHubProfile{Login: "gh-user"})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p1 failed: %v", err)
	}

	// Empty name rejected.
	if _, err := st.CreateUnifiedProfile(ctx, "", "", []int64{p1.ID, p1.ID + 1}); err == nil {
		t.Fatalf("expected error for empty display name, got nil")
	}
	if _, err := st.CreateUnifiedProfile(ctx, "   \t  ", "", []int64{p1.ID, p1.ID + 1}); err == nil {
		t.Fatalf("expected error for whitespace-only display name, got nil")
	}

	// Fewer than 2 members rejected.
	if _, err := st.CreateUnifiedProfile(ctx, "Solo", "", nil); err == nil {
		t.Fatalf("expected error for nil memberIDs, got nil")
	}
	if _, err := st.CreateUnifiedProfile(ctx, "Solo", "", []int64{}); err == nil {
		t.Fatalf("expected error for empty memberIDs, got nil")
	}
	if _, err := st.CreateUnifiedProfile(ctx, "Solo", "", []int64{p1.ID}); err == nil {
		t.Fatalf("expected error for single member, got nil")
	}
	// Duplicate IDs collapsing to 1 distinct member must be rejected.
	if _, err := st.CreateUnifiedProfile(ctx, "Dupes", "", []int64{p1.ID, p1.ID}); err == nil {
		t.Fatalf("expected error when deduplicated members < 2, got nil")
	}

	// Empty list returns non-nil slice.
	list, err := st.ListUnifiedProfiles(ctx)
	if err != nil {
		t.Fatalf("ListUnifiedProfiles failed: %v", err)
	}
	if list == nil || len(list) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", list)
	}
}

func TestUnifiedProfilesCreateListDedupAndOrder(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	p1, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider:  "github",
		Login:     "alice-gh",
		AvatarURL: "https://example.com/a.png",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p1 failed: %v", err)
	}
	p2, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider: "gitlab",
		Login:    "alice-gl",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p2 failed: %v", err)
	}
	p3, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider: "github",
		Login:    "bob-gh",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p3 failed: %v", err)
	}

	// Create with trimmed name and duplicate member IDs.
	zoe, err := st.CreateUnifiedProfile(ctx, "  Zoe Unified  ", "  https://example.com/z.png  ", []int64{p3.ID, p1.ID, p3.ID, p2.ID, p1.ID})
	if err != nil {
		t.Fatalf("CreateUnifiedProfile zoe failed: %v", err)
	}
	if zoe.ID == 0 || zoe.DisplayName != "Zoe Unified" || zoe.AvatarURL != "https://example.com/z.png" || zoe.CreatedAt == 0 {
		t.Fatalf("unexpected zoe unified profile: %+v", zoe)
	}
	if len(zoe.MemberIDs) != 3 {
		t.Fatalf("expected 3 deduplicated members, got %v", zoe.MemberIDs)
	}

	alice, err := st.CreateUnifiedProfile(ctx, "alice combined", "https://example.com/a.png", []int64{p1.ID, p2.ID})
	if err != nil {
		t.Fatalf("CreateUnifiedProfile alice failed: %v", err)
	}

	list, err := st.ListUnifiedProfiles(ctx)
	if err != nil {
		t.Fatalf("ListUnifiedProfiles failed: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 unified profiles, got %d", len(list))
	}
	// Ordered by display_name COLLATE NOCASE ASC: "alice combined" before "Zoe Unified".
	if list[0].ID != alice.ID || list[1].ID != zoe.ID {
		t.Fatalf("expected [alice combined, Zoe Unified], got [%s, %s]", list[0].DisplayName, list[1].DisplayName)
	}
	if len(list[0].MemberIDs) != 2 || list[0].MemberIDs[0] != p1.ID || list[0].MemberIDs[1] != p2.ID {
		t.Fatalf("unexpected alice member IDs: %v", list[0].MemberIDs)
	}
	if len(list[1].MemberIDs) != 3 {
		t.Fatalf("unexpected zoe member IDs: %v", list[1].MemberIDs)
	}
}

func TestUnifiedProfilesDeleteAndCascade(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	p1, err := st.UpsertGitHubProfile(ctx, GitHubProfile{Login: "m1"})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p1 failed: %v", err)
	}
	p2, err := st.UpsertGitHubProfile(ctx, GitHubProfile{Login: "m2"})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p2 failed: %v", err)
	}
	p3, err := st.UpsertGitHubProfile(ctx, GitHubProfile{Login: "m3"})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile p3 failed: %v", err)
	}

	u1, err := st.CreateUnifiedProfile(ctx, "Team One", "", []int64{p1.ID, p2.ID})
	if err != nil {
		t.Fatalf("CreateUnifiedProfile u1 failed: %v", err)
	}
	u2, err := st.CreateUnifiedProfile(ctx, "Team Two", "", []int64{p2.ID, p3.ID})
	if err != nil {
		t.Fatalf("CreateUnifiedProfile u2 failed: %v", err)
	}

	// Deleting unified profile keeps member github_profiles intact.
	if err := st.DeleteUnifiedProfile(ctx, u1.ID); err != nil {
		t.Fatalf("DeleteUnifiedProfile u1 failed: %v", err)
	}
	if _, err := st.GetGitHubProfile(ctx, p1.ID); err != nil {
		t.Fatalf("expected member p1 intact after deleting unified profile, got %v", err)
	}
	if _, err := st.GetGitHubProfile(ctx, p2.ID); err != nil {
		t.Fatalf("expected member p2 intact after deleting unified profile, got %v", err)
	}
	var u1Members int
	if err := st.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM unified_profile_members WHERE unified_id = ?`, u1.ID).Scan(&u1Members); err != nil {
		t.Fatalf("count u1 members failed: %v", err)
	}
	if u1Members != 0 {
		t.Fatalf("expected u1 members cascaded on unified delete, got %d", u1Members)
	}

	// Deleting a member github_profiles row cascades out of unified_profile_members.
	if err := st.DeleteGitHubProfile(ctx, p2.ID); err != nil {
		t.Fatalf("DeleteGitHubProfile p2 failed: %v", err)
	}
	list, err := st.ListUnifiedProfiles(ctx)
	if err != nil {
		t.Fatalf("ListUnifiedProfiles failed: %v", err)
	}
	if len(list) != 1 || list[0].ID != u2.ID {
		t.Fatalf("expected only u2 remaining, got %+v", list)
	}
	if list[0].MemberIDs == nil || len(list[0].MemberIDs) != 1 || list[0].MemberIDs[0] != p3.ID {
		t.Fatalf("expected p2 cascaded out leaving [p3], got %#v", list[0].MemberIDs)
	}
}
