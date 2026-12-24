package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type DailyAggregateRow struct {
	Day            int64
	RepoID         int64
	RepoName       string
	EmailNorm      string
	AuthorName     string
	Commits        int
	Additions      int
	Deletions      int
	NoisyFiles     int
	NoisyAdditions int
	NoisyDeletions int
}

func (s *Store) ListDistinctFilePaths(ctx context.Context, repoIDs []int64) ([]string, error) {
	if len(repoIDs) == 0 {
		return []string{}, nil
	}
	ph, args := int64Placeholders(repoIDs)
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`SELECT DISTINCT file_path FROM commit_files WHERE repo_id IN (%s) ORDER BY file_path`, ph), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) QueryCommitTimeRange(ctx context.Context, repoIDs []int64, branchMode, branchName string, excludeMerges, firstParent bool, timezoneMode string) (int64, int64, bool, error) {
	if len(repoIDs) == 0 {
		return 0, 0, false, nil
	}
	tsExpr := "c.authored_at"
	if timezoneMode == "author" {
		tsExpr = "(c.authored_at + c.author_offset_min * 60)"
	}
	ph, repoArgs := int64Placeholders(repoIDs)
	var args []any
	var qb strings.Builder
	if firstParent {
		qb.WriteString(`WITH RECURSIVE fp(repo_id, branch_name, sha) AS (
			SELECT bt.repo_id, bt.branch_name, bt.head_sha FROM branch_tips bt
			JOIN repositories r2 ON r2.id = bt.repo_id `)
		switch branchMode {
		case "default":
			qb.WriteString(`WHERE bt.branch_name = r2.default_branch `)
		case "specific":
			qb.WriteString(`WHERE bt.branch_name = ? `)
			args = append(args, branchName)
		}
		qb.WriteString(`UNION
			SELECT fp.repo_id, fp.branch_name, c2.first_parent_sha FROM fp
			JOIN commits c2 ON c2.repo_id = fp.repo_id AND c2.sha = fp.sha
			WHERE c2.first_parent_sha <> ''), `)
	} else {
		qb.WriteString(`WITH `)
	}
	qb.WriteString(`
		base AS (
			SELECT ` + tsExpr + ` AS ts
			FROM commits c
			JOIN repositories r ON r.id = c.repo_id `)
	if firstParent {
		qb.WriteString(`JOIN fp ON fp.repo_id = c.repo_id AND fp.sha = c.sha `)
	} else {
		switch branchMode {
		case "default":
			qb.WriteString(`JOIN branch_commits bc ON bc.repo_id = c.repo_id AND bc.commit_sha = c.sha AND bc.branch_name = r.default_branch `)
		case "specific":
			qb.WriteString(`JOIN branch_commits bc ON bc.repo_id = c.repo_id AND bc.commit_sha = c.sha AND bc.branch_name = ? `)
			args = append(args, branchName)
		}
	}
	args = append(args, repoArgs...)
	qb.WriteString(fmt.Sprintf(`WHERE c.repo_id IN (%s) `, ph))
	if excludeMerges {
		qb.WriteString(`AND c.is_merge = 0 `)
	}
	qb.WriteString(`)
SELECT MIN(ts), MAX(ts) FROM base`)
	var minTS, maxTS sql.NullInt64
	if err := s.db.QueryRowContext(ctx, qb.String(), args...).Scan(&minTS, &maxTS); err != nil {
		return 0, 0, false, err
	}
	if !minTS.Valid || !maxTS.Valid {
		return 0, 0, false, nil
	}
	return minTS.Int64, maxTS.Int64, true, nil
}

func (s *Store) QueryDailyAggregate(
	ctx context.Context,
	repoIDs []int64,
	branchMode, branchName string,
	excludeMerges, firstParent bool,
	timezoneMode string,
	noisyPaths []string,
	hideNoiseOnly bool,
	fromUnix, toUnix *int64,
) ([]DailyAggregateRow, error) {
	if len(repoIDs) == 0 {
		return []DailyAggregateRow{}, nil
	}
	noisyJSON, err := marshalPaths(noisyPaths)
	if err != nil {
		return nil, err
	}
	tsExpr := "c.authored_at"
	if timezoneMode == "author" {
		tsExpr = "(c.authored_at + c.author_offset_min * 60)"
	}
	ph, repoArgs := int64Placeholders(repoIDs)
	var args []any
	var qb strings.Builder
	if firstParent {
		qb.WriteString(`WITH RECURSIVE fp(repo_id, branch_name, sha) AS (
			SELECT bt.repo_id, bt.branch_name, bt.head_sha FROM branch_tips bt
			JOIN repositories r2 ON r2.id = bt.repo_id `)
		switch branchMode {
		case "default":
			qb.WriteString(`WHERE bt.branch_name = r2.default_branch `)
		case "specific":
			qb.WriteString(`WHERE bt.branch_name = ? `)
			args = append(args, branchName)
		}
		qb.WriteString(`UNION
			SELECT fp.repo_id, fp.branch_name, c2.first_parent_sha FROM fp
			JOIN commits c2 ON c2.repo_id = fp.repo_id AND c2.sha = fp.sha
			WHERE c2.first_parent_sha <> ''` + `),`)
	} else {
		qb.WriteString(`WITH `)
	}
	args = append(args, noisyJSON)
	qb.WriteString(`noisy(path) AS (SELECT value FROM json_each(?)), base AS (
		SELECT c.repo_id, r.name AS repo_name, c.sha, c.author_email_norm AS email_norm, c.author_name,
		       ` + tsExpr + ` AS ts,
		       COUNT(cf.id) AS all_files,
		       COALESCE(SUM(CASE WHEN cf.id IS NOT NULL AND cf.file_path IN (SELECT path FROM noisy) THEN 1 ELSE 0 END), 0) AS noisy_files,
		       COALESCE(SUM(CASE WHEN cf.id IS NOT NULL AND cf.file_path IN (SELECT path FROM noisy) THEN cf.additions ELSE 0 END), 0) AS noisy_add,
		       COALESCE(SUM(CASE WHEN cf.id IS NOT NULL AND cf.file_path IN (SELECT path FROM noisy) THEN cf.deletions ELSE 0 END), 0) AS noisy_del,
		       COALESCE(SUM(CASE WHEN cf.id IS NOT NULL AND cf.file_path NOT IN (SELECT path FROM noisy) THEN cf.additions ELSE 0 END), 0) AS add_lines,
		       COALESCE(SUM(CASE WHEN cf.id IS NOT NULL AND cf.file_path NOT IN (SELECT path FROM noisy) THEN cf.deletions ELSE 0 END), 0) AS del_lines
		FROM commits c
		JOIN repositories r ON r.id = c.repo_id `)
	if firstParent {
		qb.WriteString(`JOIN fp ON fp.repo_id = c.repo_id AND fp.sha = c.sha `)
	} else {
		switch branchMode {
		case "default":
			qb.WriteString(`JOIN branch_commits bc ON bc.repo_id = c.repo_id AND bc.commit_sha = c.sha AND bc.branch_name = r.default_branch `)
		case "specific":
			qb.WriteString(`JOIN branch_commits bc ON bc.repo_id = c.repo_id AND bc.commit_sha = c.sha AND bc.branch_name = ? `)
			args = append(args, branchName)
		}
	}
	args = append(args, repoArgs...)
	qb.WriteString(fmt.Sprintf(`LEFT JOIN commit_files cf ON cf.repo_id = c.repo_id AND cf.commit_sha = c.sha
		WHERE c.repo_id IN (%s) `, ph))
	if excludeMerges {
		qb.WriteString(`AND c.is_merge = 0 `)
	}
	qb.WriteString(`GROUP BY c.repo_id, c.sha), filtered AS (
		SELECT *, CAST(ts / 86400 AS INTEGER) * 86400 AS day FROM base `)
	qb.WriteString(`)
		SELECT day, repo_id, repo_name, email_norm, author_name,
		       COUNT(*) AS commits,
		       COALESCE(SUM(add_lines), 0) AS additions,
		       COALESCE(SUM(del_lines), 0) AS deletions,
		       COALESCE(SUM(noisy_files), 0) AS noisy_files,
		       COALESCE(SUM(noisy_add), 0) AS noisy_add,
		       COALESCE(SUM(noisy_del), 0) AS noisy_del
		FROM filtered `)
	var where []string
	if hideNoiseOnly {
		where = append(where, `NOT (all_files > 0 AND noisy_files = all_files)`)
	}
	if fromUnix != nil {
		where = append(where, `ts >= ?`)
		args = append(args, *fromUnix)
	}
	if toUnix != nil {
		where = append(where, `ts <= ?`)
		args = append(args, *toUnix)
	}
	if len(where) > 0 {
		qb.WriteString(`WHERE ` + strings.Join(where, ` AND `) + ` `)
	}
	qb.WriteString(`GROUP BY day, repo_id, email_norm, author_name ORDER BY day ASC, repo_id ASC, email_norm ASC, author_name ASC`)
	rows, err := s.db.QueryContext(ctx, qb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DailyAggregateRow, 0)
	for rows.Next() {
		var r DailyAggregateRow
		if err := rows.Scan(&r.Day, &r.RepoID, &r.RepoName, &r.EmailNorm, &r.AuthorName, &r.Commits, &r.Additions, &r.Deletions, &r.NoisyFiles, &r.NoisyAdditions, &r.NoisyDeletions); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func marshalPaths(paths []string) (string, error) {
	if len(paths) == 0 {
		return "[]", nil
	}
	var b strings.Builder
	b.WriteByte('[')
	for i, p := range paths {
		if i > 0 {
			b.WriteByte(',')
		}
		quoted := strings.ReplaceAll(p, `\`, `\\`)
		quoted = strings.ReplaceAll(quoted, `"`, `\"`)
		b.WriteByte('"')
		b.WriteString(quoted)
		b.WriteByte('"')
	}
	b.WriteByte(']')
	return b.String(), nil
}
