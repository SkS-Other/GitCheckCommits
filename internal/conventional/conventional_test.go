package conventional

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		subject string
		ok      bool
		typ     string
		scope   string
		breakng bool
	}{
		{"feat(auth): add login", true, "feat", "auth", false},
		{"fix: handle crash", true, "fix", "", false},
		{"refactor(core)!: drop old api", true, "refactor", "core", true},
		{"chore(deps): bump vite", true, "chore", "deps", false},
		{"feat: ", false, "", "", false},
		{"feat add login", false, "", "", false},
		{"Merge branch main", false, "", "", false},
		{"WIP: temporary", false, "", "", false},
	}
	for _, tc := range cases {
		got, ok := Parse(tc.subject)
		if ok != tc.ok {
			t.Fatalf("Parse(%q) ok=%v, want %v", tc.subject, ok, tc.ok)
		}
		if ok && (got.Type != tc.typ || got.Scope != tc.scope || got.Breaking != tc.breakng) {
			t.Fatalf("Parse(%q) = %+v, want type=%s scope=%s breaking=%v", tc.subject, got, tc.typ, tc.scope, tc.breakng)
		}
	}
}
