package gitlog

import (
	"bufio"
	"context"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/gitexec"
)

const (
	recordSep = "\x1e"
	fieldSep  = "\x1f"
	logFormat = "%x1e%H%x1f%aN%x1f%aE%x1f%at%x1f%P%x1f%s%x1f%ai"
)

// ParsedFile represents a single file entry from `git log --numstat`.
type ParsedFile struct {
	Path      string
	Extension string
	Additions int
	Deletions int
	IsBinary  bool
}

// ParsedCommit represents a single parsed commit and its modified files.
type ParsedCommit struct {
	SHA             string
	AuthorName      string
	AuthorEmail     string
	AuthoredAt      int64
	AuthorOffsetMin int
	FirstParentSHA  string
	Subject         string
	ParentCount     int
	IsMerge         bool
	Files           []ParsedFile
}

// StreamRepoLog runs `git log --numstat` in repoPath for revSpec and invokes onCommit for each commit.
func StreamRepoLog(ctx context.Context, runner *gitexec.Runner, repoPath string, revSpec string, onCommit func(ParsedCommit) error) error {
	return StreamRepoLogWithOptions(ctx, runner, repoPath, revSpec, true, onCommit)
}

type LogStreamOptions struct {
	IncludeStats  bool
	DetectRenames bool
}

// StreamRepoLogWithOptions streams commit metadata (and optional numstat file stats when includeStats is true).
func StreamRepoLogWithOptions(ctx context.Context, runner *gitexec.Runner, repoPath string, revSpec string, includeStats bool, onCommit func(ParsedCommit) error) error {
	return StreamRepoLogConfig(ctx, runner, repoPath, revSpec, LogStreamOptions{IncludeStats: includeStats, DetectRenames: true}, onCommit)
}

func StreamRepoLogConfig(ctx context.Context, runner *gitexec.Runner, repoPath string, revSpec string, opts LogStreamOptions, onCommit func(ParsedCommit) error) error {
	args := []string{"-c", "core.quotePath=false", "log"}
	if strings.TrimSpace(revSpec) != "" {
		args = append(args, revSpec)
	}
	if opts.IncludeStats {
		if opts.DetectRenames {
			args = append(args, "--numstat", "-M")
		} else {
			args = append(args, "--numstat", "--no-renames")
		}
	}
	args = append(args,
		"--date=unix",
		"--format="+logFormat,
		"--",
	)

	sc, err := runner.StartStream(ctx, repoPath, "", args...)
	if err != nil {
		return err
	}

	parseErr := ParseStream(sc.Stdout, onCommit)
	if parseErr != nil {
		// Close stdout before Wait so git does not block writing to an unread pipe on early callback abort.
		_ = sc.Stdout.Close()
	}
	waitErr := sc.Wait()
	if parseErr != nil {
		return parseErr
	}
	// Empty repository (no commits yet) returns exit 128 with "does not have any commits yet".
	if waitErr != nil {
		lower := strings.ToLower(waitErr.Error())
		if strings.Contains(lower, "does not have any commits yet") || strings.Contains(lower, "bad default revision") {
			return nil
		}
	}
	return waitErr
}

// ParseStream parses a `git log --numstat` stream formatted with logFormat and emits each commit via onCommit.
func ParseStream(r io.Reader, onCommit func(ParsedCommit) error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	var current *ParsedCommit
	flush := func() error {
		if current == nil {
			return nil
		}
		err := onCommit(*current)
		current = nil
		return err
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, recordSep) {
			if err := flush(); err != nil {
				return err
			}
			current = parseHeaderLine(line)
			continue
		}

		if current == nil || strings.TrimSpace(line) == "" {
			continue
		}
		if pf, ok := parseNumstatLine(line); ok {
			current.Files = append(current.Files, pf)
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	return flush()
}

func parseHeaderLine(line string) *ParsedCommit {
	parts := strings.SplitN(strings.TrimPrefix(line, recordSep), fieldSep, 6)
	if len(parts) < 6 {
		return nil
	}
	ts, _ := strconv.ParseInt(parts[3], 10, 64)
	parents := strings.Fields(parts[4])
	subject := parts[5]
	offsetMin := 0
	if idx := strings.LastIndex(subject, fieldSep); idx >= 0 {
		if t, err := time.Parse("2006-01-02 15:04:05 -0700", strings.TrimSpace(subject[idx+len(fieldSep):])); err == nil {
			_, offsetSec := t.Zone()
			offsetMin = offsetSec / 60
			subject = subject[:idx]
		}
	}
	firstParent := ""
	if len(parents) > 0 {
		firstParent = parents[0]
	}
	return &ParsedCommit{
		SHA:             parts[0],
		AuthorName:      parts[1],
		AuthorEmail:     parts[2],
		AuthoredAt:      ts,
		AuthorOffsetMin: offsetMin,
		FirstParentSHA:  firstParent,
		Subject:         subject,
		ParentCount:     len(parents),
		IsMerge:         len(parents) > 1,
	}
}

func parseNumstatLine(line string) (ParsedFile, bool) {
	tabParts := strings.SplitN(line, "\t", 3)
	if len(tabParts) != 3 {
		return ParsedFile{}, false
	}
	resolved := ResolveRenamePath(tabParts[2])
	pf := ParsedFile{
		Path:      resolved,
		Extension: ExtractExtension(resolved),
	}
	if tabParts[0] == "-" && tabParts[1] == "-" {
		pf.IsBinary = true
		return pf, true
	}
	pf.Additions, _ = strconv.Atoi(tabParts[0])
	pf.Deletions, _ = strconv.Atoi(tabParts[1])
	return pf, true
}

// ResolveRenamePath resolves git numstat rename notation ("old => new" or "prefix/{old => new}/suffix") to the destination path.
func ResolveRenamePath(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, " => ") {
		return s
	}
	// Pattern with braces: "prefix/{old => new}/suffix"
	if lBrace := strings.Index(s, "{"); lBrace != -1 {
		if rBrace := strings.Index(s[lBrace:], "}"); rBrace != -1 {
			rBrace += lBrace
			inner := s[lBrace+1 : rBrace]
			if arrow := strings.Index(inner, " => "); arrow != -1 {
				newPart := inner[arrow+4:]
				combined := s[:lBrace] + newPart + s[rBrace+1:]
				return strings.TrimPrefix(path.Clean(strings.ReplaceAll(combined, "//", "/")), "/")
			}
		}
	}
	// Simple pattern: "old => new"
	parts := strings.SplitN(s, " => ", 2)
	return strings.TrimSpace(parts[1])
}

// ExtractExtension returns the lowercase file extension (or dotfile name) for filePath, or "(none)" when absent.
func ExtractExtension(filePath string) string {
	base := path.Base(strings.ReplaceAll(filePath, "\\", "/"))
	if base == "" || base == "." || base == "/" {
		return "(none)"
	}
	if strings.HasPrefix(base, ".") && !strings.Contains(base[1:], ".") {
		return strings.ToLower(base)
	}
	ext := path.Ext(base)
	if ext == "" {
		return "(none)"
	}
	return strings.ToLower(ext)
}
