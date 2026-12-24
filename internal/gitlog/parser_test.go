package gitlog

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/gitexec"
)

func TestResolveRenamePathAndExtension(t *testing.T) {
	cases := map[string]string{
		"cmd/main.go":                 "cmd/main.go",
		"old.go => new.go":            "new.go",
		"pkg/{old => new}/service.go": "pkg/new/service.go",
		"src/{a/b => c}/index.ts":     "src/c/index.ts",
		"src/{ => sub}/file.py":       "src/sub/file.py",
		"src/{sub => }/file.py":       "src/file.py",
		"{sub => }/file.go":           "file.go",
		"{ => sub}/file.go":           "sub/file.go",
	}
	for in, want := range cases {
		if got := ResolveRenamePath(in); got != want {
			t.Errorf("ResolveRenamePath(%q) = %q, want %q", in, got, want)
		}
	}

	extCases := map[string]string{
		"main.go":    ".go",
		"App.TSX":    ".tsx",
		"Makefile":   "(none)",
		".gitignore": ".gitignore",
		"dir/README": "(none)",
	}
	for in, want := range extCases {
		if got := ExtractExtension(in); got != want {
			t.Errorf("ExtractExtension(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStreamRepoLogRealGitRepo(t *testing.T) {
	runner := gitexec.NewRunner("")
	dir := t.TempDir()
	ctx := context.Background()

	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, dir, "", args...); err != nil {
			t.Fatalf("git %v failed: %v", args, err)
		}
	}

	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Alice")
	mustGit("config", "user.email", "alice@example.com")

	// Commit 1: text + binary file
	_ = os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "logo.bin"), []byte{0x00, 0x01, 0x02, 0x00, 0xff}, 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "initial commit")

	// Commit 2: rename file
	mustGit("mv", "main.go", "app.go")
	mustGit("commit", "-m", "rename main to app")

	// Branch + merge commit
	mustGit("checkout", "-b", "feat")
	_ = os.WriteFile(filepath.Join(dir, "feat.ts"), []byte("export const x = 1;\nexport const y = 2;\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "add feat")

	mustGit("checkout", "main")
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Hi\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "add readme")

	mustGit("merge", "--no-ff", "feat", "-m", "merge feat")

	var commits []ParsedCommit
	err := StreamRepoLog(ctx, runner, dir, "--all", func(c ParsedCommit) error {
		commits = append(commits, c)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamRepoLog failed: %v", err)
	}
	if len(commits) != 5 {
		t.Fatalf("expected 5 commits, got %d", len(commits))
	}

	var foundMerge, foundBinary, foundRename bool
	for _, c := range commits {
		if c.IsMerge && c.ParentCount == 2 {
			foundMerge = true
		}
		for _, f := range c.Files {
			if f.Path == "logo.bin" && f.IsBinary && f.Additions == 0 && f.Deletions == 0 {
				foundBinary = true
			}
			if c.Subject == "rename main to app" && f.Path == "app.go" && f.Extension == ".go" {
				foundRename = true
			}
		}
	}
	if !foundMerge || !foundBinary || !foundRename {
		t.Fatalf("flags mismatch: merge=%v binary=%v rename=%v", foundMerge, foundBinary, foundRename)
	}
}

func TestStreamRepoLogEmptyRepo(t *testing.T) {
	runner := gitexec.NewRunner("")
	dir := t.TempDir()
	ctx := context.Background()

	if _, err := runner.Run(ctx, dir, "", "init"); err != nil {
		t.Fatalf("git init failed: %v", err)
	}

	for _, revSpec := range []string{"", "--all"} {
		var commits []ParsedCommit
		err := StreamRepoLog(ctx, runner, dir, revSpec, func(c ParsedCommit) error {
			commits = append(commits, c)
			return nil
		})
		if err != nil {
			t.Fatalf("StreamRepoLog(revSpec=%q) on empty repo returned error: %v", revSpec, err)
		}
		if len(commits) != 0 {
			t.Fatalf("StreamRepoLog(revSpec=%q) on empty repo returned %d commits, want 0", revSpec, len(commits))
		}
	}
}

func TestStreamRepoLogNonASCIIPaths(t *testing.T) {
	runner := gitexec.NewRunner("")
	dir := t.TempDir()
	ctx := context.Background()

	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, dir, "", args...); err != nil {
			t.Fatalf("git %v failed: %v", args, err)
		}
	}

	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Alice")
	mustGit("config", "user.email", "alice@example.com")

	if err := os.WriteFile(filepath.Join(dir, "документ.md"), []byte("# Привет\n"), 0o644); err != nil {
		t.Fatalf("write non-ASCII file: %v", err)
	}
	mustGit("add", ".")
	mustGit("commit", "-m", "add cyrillic doc")

	var commits []ParsedCommit
	err := StreamRepoLog(ctx, runner, dir, "--all", func(c ParsedCommit) error {
		commits = append(commits, c)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamRepoLog failed: %v", err)
	}
	if len(commits) != 1 || len(commits[0].Files) != 1 {
		t.Fatalf("expected 1 commit with 1 file, got %+v", commits)
	}
	got := commits[0].Files[0]
	if got.Path != "документ.md" || got.Extension != ".md" {
		t.Fatalf("got Path=%q Extension=%q, want Path=%q Extension=%q", got.Path, got.Extension, "документ.md", ".md")
	}
}

func TestParseHeaderLineSplitNPreservesFieldSepInSubject(t *testing.T) {
	line := recordSep + "abc123" + fieldSep + "Alice" + fieldSep + "alice@example.com" + fieldSep + "1700000000" + fieldSep + "" + fieldSep + "part1" + fieldSep + "part2"
	c := parseHeaderLine(line)
	if c == nil {
		t.Fatal("expected parsed commit, got nil")
	}
	if c.Subject != "part1"+fieldSep+"part2" {
		t.Fatalf("Subject = %q, want %q", c.Subject, "part1"+fieldSep+"part2")
	}
}

func TestStreamRepoLogConfigRenameDetectionToggle(t *testing.T) {
	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=A", "GIT_AUTHOR_EMAIL=a@x.com", "GIT_COMMITTER_NAME=A", "GIT_COMMITTER_EMAIL=a@x.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "old.txt"), []byte("hello world\nline2\nline3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "init")
	run("mv", "old.txt", "new.txt")
	run("commit", "-q", "-m", "rename")
	runner := gitexec.NewRunner("")
	readFiles := func(detect bool) []ParsedFile {
		var files []ParsedFile
		err := StreamRepoLogConfig(context.Background(), runner, repo, "-1", LogStreamOptions{IncludeStats: true, DetectRenames: detect}, func(c ParsedCommit) error {
			files = append(files, c.Files...)
			return nil
		})
		if err != nil {
			t.Fatalf("stream: %v", err)
		}
		return files
	}
	if files := readFiles(true); len(files) != 1 || files[0].Path != "new.txt" {
		t.Fatalf("detect=true files = %+v, want one new.txt", files)
	}
	if files := readFiles(false); len(files) != 2 {
		t.Fatalf("detect=false files = %+v, want delete + add", files)
	}
}

func TestAuthorOffsetParsedFromStream(t *testing.T) {
	line := recordSep + "sha1" + fieldSep + "Alice" + fieldSep + "a@x.com" + fieldSep + "1700000000" + fieldSep + "" + fieldSep + "feat: add" + fieldSep + "2023-11-14 22:13:20 +0300\n"
	var got []ParsedCommit
	if err := ParseStream(strings.NewReader(line), func(c ParsedCommit) error { got = append(got, c); return nil }); err != nil {
		t.Fatalf("ParseStream: %v", err)
	}
	if len(got) != 1 || got[0].AuthorOffsetMin != 180 {
		t.Fatalf("unexpected parsed commits: %+v", got)
	}
}
