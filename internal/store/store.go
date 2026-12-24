package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/gitlog"
	"github.com/krl76/GitCheckCommits/internal/store/sqlcgen"
	_ "github.com/ncruces/go-sqlite3/driver"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type Store struct {
	db *sql.DB
	q  *sqlcgen.Queries
}

func withDSNPragmas(dsn string) string {
	if strings.Contains(dsn, "_pragma=") {
		return dsn
	}
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	return dsn + separator + "_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
}

func Open(dsn string) (*Store, error) {
	if !strings.HasPrefix(dsn, "file:") && dsn != ":memory:" {
		dsn = "file:" + dsn
	}
	db, err := sql.Open("sqlite3", withDSNPragmas(dsn))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err := db.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA busy_timeout = 5000;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := runGooseMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, err
	}
	s := &Store{db: db, q: sqlcgen.New(db)}
	if err := s.migrateColumns(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.migrateCommitColumns(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.migrateProfileColumns(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.migrateProfileUniqueness(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.seedDefaults(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.repairEmailCanonicalNames(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func runGooseMigrations(ctx context.Context, db *sql.DB) error {
	var legacyTables int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='commits'`).Scan(&legacyTables); err != nil {
		return err
	}
	var gooseTables int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='goose_db_version'`).Scan(&gooseTables); err != nil {
		return err
	}
	if legacyTables > 0 && gooseTables == 0 {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `CREATE TABLE goose_db_version (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version_id INTEGER NOT NULL,
			is_applied INTEGER NOT NULL,
			tstamp TIMESTAMP DEFAULT (datetime('now'))
		)`); err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES (0, 1), (1, 1)`); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, sub)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}

func (s *Store) migrateColumns(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(repositories)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	existing := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		existing[strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !existing["owner_name"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN owner_name TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !existing["owner_avatar_url"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN owner_avatar_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !existing["group_id"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN group_id INTEGER REFERENCES repo_groups(id) ON DELETE SET NULL`); err != nil {
			return err
		}
	}
	if !existing["sort_order"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !existing["clone_mode"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN clone_mode TEXT NOT NULL DEFAULT 'full'`); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrateCommitColumns(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(commits)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	hasOffset := false
	hasFirstParent := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if strings.EqualFold(name, "author_offset_min") {
			hasOffset = true
		}
		if strings.EqualFold(name, "first_parent_sha") {
			hasFirstParent = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !hasOffset {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE commits ADD COLUMN author_offset_min INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !hasFirstParent {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE commits ADD COLUMN first_parent_sha TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrateProfileColumns(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(github_profiles)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	existing := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		existing[strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !existing["provider"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE github_profiles ADD COLUMN provider TEXT NOT NULL DEFAULT 'github'`); err != nil {
			return err
		}
	}
	if !existing["base_url"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE github_profiles ADD COLUMN base_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrateProfileUniqueness(ctx context.Context) error {
	legacy, err := s.hasLegacyProfileLoginUnique(ctx)
	if err != nil {
		return err
	}
	if !legacy {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer func() {
		_, _ = s.db.ExecContext(context.Background(), `PRAGMA foreign_keys = ON`)
	}()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	createSQL := strings.Replace(githubProfilesTableSQL, "CREATE TABLE IF NOT EXISTS github_profiles", "CREATE TABLE github_profiles_new", 1)
	if _, err := tx.ExecContext(ctx, createSQL); err != nil {
		return err
	}
	const cols = `id, provider, base_url, login, display_name, avatar_url, bio, company, location, blog, html_url, public_repos, followers, following, github_created_at, is_self, has_token, last_synced_at, last_error, created_at`
	if _, err := tx.ExecContext(ctx, `INSERT INTO github_profiles_new (`+cols+`) SELECT `+cols+` FROM github_profiles`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DROP TABLE github_profiles`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `ALTER TABLE github_profiles_new RENAME TO github_profiles`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) hasLegacyProfileLoginUnique(ctx context.Context) (bool, error) {
	rows, err := s.db.QueryContext(ctx, `PRAGMA index_list(github_profiles)`)
	if err != nil {
		return false, err
	}
	var uniqueIndexes []string
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			rows.Close()
			return false, err
		}
		if unique == 1 {
			uniqueIndexes = append(uniqueIndexes, name)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return false, err
	}
	rows.Close()
	for _, idx := range uniqueIndexes {
		irows, err := s.db.QueryContext(ctx, fmt.Sprintf(`PRAGMA index_info("%s")`, strings.ReplaceAll(idx, `"`, `""`)))
		if err != nil {
			return false, err
		}
		var cols []string
		for irows.Next() {
			var seqno, cid int
			var colName string
			if err := irows.Scan(&seqno, &cid, &colName); err != nil {
				irows.Close()
				return false, err
			}
			cols = append(cols, strings.ToLower(colName))
		}
		if err := irows.Err(); err != nil {
			irows.Close()
			return false, err
		}
		irows.Close()
		if len(cols) == 1 && cols[0] == "login" {
			return true, nil
		}
	}
	return false, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Optimize(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "PRAGMA optimize"); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, "ANALYZE")
	return err
}

func (s *Store) seedDefaults(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM noise_rules`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err := s.ResetNoiseRulesToDefault(ctx); err != nil {
			return err
		}
	}
	defaults := map[string]string{
		"theme":                  "dark",
		"avatars_online_enabled": "true",
		"git_binary_path":        "",
	}
	for k, v := range defaults {
		if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO settings(key, value) VALUES(?, ?)`, k, v); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CreateRepo(ctx context.Context, r Repository) (Repository, error) {
	now := time.Now().Unix()
	if r.CreatedAt == 0 {
		r.CreatedAt = now
	}
	if r.CloneMode == "" {
		r.CloneMode = "full"
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO repositories(name, source_type, source_location, cache_path, clone_mode, default_branch, owner_name, owner_avatar_url, has_token, last_synced_at, last_error, group_id, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.Name, r.SourceType, r.SourceLocation, r.CachePath, r.CloneMode, r.DefaultBranch, r.OwnerName, r.OwnerAvatarURL, boolToInt(r.HasToken), r.LastSyncedAt, r.LastError, r.GroupID, r.SortOrder, r.CreatedAt,
	)
	if err != nil {
		return Repository{}, err
	}
	r.ID, err = res.LastInsertId()
	return r, err
}

func mapSQLCRepo(r sqlcgen.Repository) Repository {
	repo := Repository{
		ID:             r.ID,
		Name:           r.Name,
		SourceType:     r.SourceType,
		SourceLocation: r.SourceLocation,
		CachePath:      r.CachePath,
		CloneMode:      r.CloneMode,
		DefaultBranch:  r.DefaultBranch,
		OwnerName:      r.OwnerName,
		OwnerAvatarURL: r.OwnerAvatarUrl,
		HasToken:       r.HasToken == 1,
		LastError:      r.LastError,
		SortOrder:      int(r.SortOrder),
		CreatedAt:      r.CreatedAt,
	}
	if repo.CloneMode == "" {
		repo.CloneMode = "full"
	}
	if r.LastSyncedAt.Valid {
		v := r.LastSyncedAt.Int64
		repo.LastSyncedAt = &v
	}
	if r.GroupID.Valid {
		v := r.GroupID.Int64
		repo.GroupID = &v
	}
	return repo
}

func (s *Store) GetRepo(ctx context.Context, id int64) (Repository, error) {
	r, err := s.q.GetRepo(ctx, id)
	if err != nil {
		return Repository{}, err
	}
	return mapSQLCRepo(r), nil
}

func (s *Store) ListRepos(ctx context.Context) ([]Repository, error) {
	rows, err := s.q.ListRepos(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Repository, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLCRepo(r))
	}
	return out, nil
}

func (s *Store) UpdateRepoSyncState(ctx context.Context, id int64, defaultBranch string, syncedAt *int64, lastErr string, hasToken *bool) error {
	if hasToken != nil {
		_, err := s.db.ExecContext(ctx, `
			UPDATE repositories SET default_branch = COALESCE(NULLIF(?, ''), default_branch),
			last_synced_at = COALESCE(?, last_synced_at), last_error = ?, has_token = ?
			WHERE id = ?`, defaultBranch, syncedAt, lastErr, boolToInt(*hasToken), id)
		return err
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE repositories SET default_branch = COALESCE(NULLIF(?, ''), default_branch),
		last_synced_at = COALESCE(?, last_synced_at), last_error = ?
		WHERE id = ?`, defaultBranch, syncedAt, lastErr, id)
	return err
}

func (s *Store) UpdateRepoOwner(ctx context.Context, id int64, ownerName, ownerAvatarURL string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE repositories SET owner_name = ?, owner_avatar_url = ? WHERE id = ?`,
		ownerName, ownerAvatarURL, id)
	return err
}

func (s *Store) ListRepoGroups(ctx context.Context) ([]RepoGroup, error) {
	rows, err := s.q.ListRepoGroups(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RepoGroup, 0, len(rows))
	for _, g := range rows {
		out = append(out, RepoGroup{
			ID:        g.ID,
			Name:      g.Name,
			Color:     g.Color,
			Collapsed: g.Collapsed == 1,
			SortOrder: int(g.SortOrder),
			CreatedAt: g.CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) CreateRepoGroup(ctx context.Context, name, color string) (RepoGroup, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return RepoGroup{}, fmt.Errorf("group name cannot be empty")
	}
	color = strings.TrimSpace(color)
	var nextOrder int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(sort_order), -1) + 1 FROM repo_groups`).Scan(&nextOrder); err != nil {
		return RepoGroup{}, err
	}
	createdAt := time.Now().Unix()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO repo_groups(name, color, collapsed, sort_order, created_at)
		VALUES (?, ?, 0, ?, ?)`, trimmed, color, nextOrder, createdAt)
	if err != nil {
		return RepoGroup{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return RepoGroup{}, err
	}
	return RepoGroup{
		ID:        id,
		Name:      trimmed,
		Color:     color,
		Collapsed: false,
		SortOrder: nextOrder,
		CreatedAt: createdAt,
	}, nil
}

func (s *Store) UpdateRepoGroup(ctx context.Context, id int64, name, color string, collapsed bool) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("group name cannot be empty")
	}
	color = strings.TrimSpace(color)
	_, err := s.db.ExecContext(ctx, `
		UPDATE repo_groups
		SET name = ?, color = ?, collapsed = ?
		WHERE id = ?`, trimmed, color, boolToInt(collapsed), id)
	return err
}

func (s *Store) DeleteRepoGroup(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM repo_groups WHERE id = ?`, id)
	return err
}

func (s *Store) ReorderRepoGroups(ctx context.Context, groupIDs []int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `UPDATE repo_groups SET sort_order = ? WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, gid := range groupIDs {
		if _, err := stmt.ExecContext(ctx, i, gid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) MoveRepos(ctx context.Context, groupID *int64, orderedRepoIDs []int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if groupID != nil {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM repo_groups WHERE id = ?`, *groupID).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("group %d not found", *groupID)
			}
			return err
		}
	}
	stmt, err := tx.PrepareContext(ctx, `UPDATE repositories SET group_id = ?, sort_order = ? WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, rid := range orderedRepoIDs {
		if _, err := stmt.ExecContext(ctx, groupID, i, rid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) AutoGroupReposByOwner(ctx context.Context) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	groupByKey := make(map[string]int64)
	grows, err := tx.QueryContext(ctx, `SELECT id, name FROM repo_groups`)
	if err != nil {
		return 0, err
	}
	for grows.Next() {
		var id int64
		var name string
		if err := grows.Scan(&id, &name); err != nil {
			_ = grows.Close()
			return 0, err
		}
		groupByKey[strings.ToLower(strings.TrimSpace(name))] = id
	}
	if err := grows.Err(); err != nil {
		_ = grows.Close()
		return 0, err
	}
	_ = grows.Close()

	var nextOrder int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sort_order), -1) + 1 FROM repo_groups`).Scan(&nextOrder); err != nil {
		return 0, err
	}

	type ungroupedRepo struct {
		id    int64
		owner string
	}
	rrows, err := tx.QueryContext(ctx, `
		SELECT id, owner_name
		FROM repositories
		WHERE group_id IS NULL AND TRIM(owner_name) != ''
		ORDER BY sort_order ASC, name COLLATE NOCASE ASC`)
	if err != nil {
		return 0, err
	}
	var targets []ungroupedRepo
	for rrows.Next() {
		var r ungroupedRepo
		if err := rrows.Scan(&r.id, &r.owner); err != nil {
			_ = rrows.Close()
			return 0, err
		}
		targets = append(targets, r)
	}
	if err := rrows.Err(); err != nil {
		_ = rrows.Close()
		return 0, err
	}
	_ = rrows.Close()

	now := time.Now().Unix()
	moved := 0
	for _, t := range targets {
		ownerTrim := strings.TrimSpace(t.owner)
		key := strings.ToLower(ownerTrim)
		gid, ok := groupByKey[key]
		if !ok {
			res, err := tx.ExecContext(ctx, `
				INSERT INTO repo_groups(name, color, collapsed, sort_order, created_at)
				VALUES (?, '', 0, ?, ?)`, ownerTrim, nextOrder, now)
			if err != nil {
				return 0, err
			}
			gid, err = res.LastInsertId()
			if err != nil {
				return 0, err
			}
			groupByKey[key] = gid
			nextOrder++
		}
		if _, err := tx.ExecContext(ctx, `UPDATE repositories SET group_id = ? WHERE id = ?`, gid, t.id); err != nil {
			return 0, err
		}
		moved++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return moved, nil
}

func (s *Store) DeleteRepo(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM repositories WHERE id = ?`, id)
	return err
}

func (s *Store) UpsertCommitsBatch(ctx context.Context, repoID int64, commits []gitlog.ParsedCommit) error {
	if len(commits) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmtCommit, err := tx.PrepareContext(ctx, `
		INSERT OR REPLACE INTO commits(repo_id, sha, author_name, author_email, author_email_norm, authored_at, author_offset_min, first_parent_sha, subject, parent_count, is_merge)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtCommit.Close()

	stmtDelFiles, err := tx.PrepareContext(ctx, `DELETE FROM commit_files WHERE repo_id = ? AND commit_sha = ?`)
	if err != nil {
		return err
	}
	defer stmtDelFiles.Close()

	stmtFile, err := tx.PrepareContext(ctx, `
		INSERT INTO commit_files(repo_id, commit_sha, file_path, extension, additions, deletions, is_binary)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtFile.Close()

	touchedDays := make(map[int64]struct{})
	for _, c := range commits {
		norm := strings.ToLower(strings.TrimSpace(c.AuthorEmail))
		touchedDays[commitDay(c.AuthoredAt)] = struct{}{}
		if _, err := stmtCommit.ExecContext(ctx, repoID, c.SHA, c.AuthorName, c.AuthorEmail, norm, c.AuthoredAt, c.AuthorOffsetMin, c.FirstParentSHA, c.Subject, c.ParentCount, boolToInt(c.IsMerge)); err != nil {
			return err
		}
		if _, err := stmtDelFiles.ExecContext(ctx, repoID, c.SHA); err != nil {
			return err
		}
		for _, f := range c.Files {
			if _, err := stmtFile.ExecContext(ctx, repoID, c.SHA, f.Path, f.Extension, f.Additions, f.Deletions, boolToInt(f.IsBinary)); err != nil {
				return err
			}
		}
	}
	for day := range touchedDays {
		if err := recomputeCommitDailyDay(ctx, tx, repoID, day); err != nil {
			return err
		}
	}
	return tx.Commit()
}

const daySeconds int64 = 86400

func commitDay(ts int64) int64 {
	return ts - ((ts%daySeconds)+daySeconds)%daySeconds
}

func recomputeCommitDailyDay(ctx context.Context, tx *sql.Tx, repoID, day int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM commit_daily WHERE repo_id = ? AND day = ?`, repoID, day); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO commit_daily(repo_id, day, commits, additions, deletions)
		SELECT c.repo_id, ?, COUNT(DISTINCT c.sha), COALESCE(SUM(cf.additions), 0), COALESCE(SUM(cf.deletions), 0)
		FROM commits c
		LEFT JOIN commit_files cf ON cf.repo_id = c.repo_id AND cf.commit_sha = c.sha
		WHERE c.repo_id = ? AND c.authored_at >= ? AND c.authored_at < ?
		GROUP BY c.repo_id`, day, repoID, day, day+daySeconds)
	return err
}

func (s *Store) QueryCommitDaily(ctx context.Context, repoIDs []int64, fromDay, toDay *int64) ([]CommitDailyStat, error) {
	if len(repoIDs) == 0 {
		return []CommitDailyStat{}, nil
	}
	ph, args := int64Placeholders(repoIDs)
	var qb strings.Builder
	qb.WriteString(`SELECT repo_id, day, commits, additions, deletions FROM commit_daily WHERE repo_id IN (` + ph + `) `)
	if fromDay != nil {
		qb.WriteString(`AND day >= ? `)
		args = append(args, *fromDay)
	}
	if toDay != nil {
		qb.WriteString(`AND day <= ? `)
		args = append(args, *toDay)
	}
	qb.WriteString(`ORDER BY day ASC, repo_id ASC`)
	rows, err := s.db.QueryContext(ctx, qb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CommitDailyStat, 0)
	for rows.Next() {
		var stat CommitDailyStat
		if err := rows.Scan(&stat.RepoID, &stat.Day, &stat.Commits, &stat.Additions, &stat.Deletions); err != nil {
			return nil, err
		}
		out = append(out, stat)
	}
	return out, rows.Err()
}

func (s *Store) GetBranchTips(ctx context.Context, repoID int64) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT branch_name, head_sha FROM branch_tips WHERE repo_id = ?`, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var name, sha string
		if err := rows.Scan(&name, &sha); err != nil {
			return nil, err
		}
		out[name] = sha
	}
	return out, rows.Err()
}

func (s *Store) ReplaceBranchCommits(ctx context.Context, repoID int64, branchName string, headSHA string, shas []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM branch_commits WHERE repo_id = ? AND branch_name = ?`, repoID, branchName); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO branch_commits(repo_id, branch_name, commit_sha) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, sha := range shas {
		if _, err := stmt.ExecContext(ctx, repoID, branchName, sha); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO branch_tips(repo_id, branch_name, head_sha) VALUES (?, ?, ?)`, repoID, branchName, headSHA); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) AppendBranchCommits(ctx context.Context, repoID int64, branchName string, headSHA string, newSHAs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO branch_commits(repo_id, branch_name, commit_sha) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, sha := range newSHAs {
		if _, err := stmt.ExecContext(ctx, repoID, branchName, sha); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO branch_tips(repo_id, branch_name, head_sha) VALUES (?, ?, ?)`, repoID, branchName, headSHA); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteMissingBranches(ctx context.Context, repoID int64, active map[string]bool) error {
	existing, err := s.GetBranchTips(ctx, repoID)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for name := range existing {
		if !active[name] {
			if _, err := tx.ExecContext(ctx, `DELETE FROM branch_commits WHERE repo_id = ? AND branch_name = ?`, repoID, name); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM branch_tips WHERE repo_id = ? AND branch_name = ?`, repoID, name); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) PruneOrphanCommits(ctx context.Context, repoID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM commits
		WHERE repo_id = ?
		  AND NOT EXISTS (
		    SELECT 1 FROM branch_commits bc
		    WHERE bc.repo_id = commits.repo_id AND bc.commit_sha = commits.sha
		  )`, repoID); err != nil {
		return err
	}
	if err := s.rebuildCommitDailyTx(ctx, tx, repoID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RebuildCommitDaily(ctx context.Context, repoID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.rebuildCommitDailyTx(ctx, tx, repoID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) rebuildCommitDailyTx(ctx context.Context, tx *sql.Tx, repoID int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM commit_daily WHERE repo_id = ?`, repoID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO commit_daily(repo_id, day, commits, additions, deletions)
		SELECT c.repo_id, c.authored_at - (c.authored_at % 86400), COUNT(DISTINCT c.sha), COALESCE(SUM(cf.additions), 0), COALESCE(SUM(cf.deletions), 0)
		FROM commits c
		LEFT JOIN commit_files cf ON cf.repo_id = c.repo_id AND cf.commit_sha = c.sha
		WHERE c.repo_id = ?
		GROUP BY c.repo_id, c.authored_at - (c.authored_at % 86400)`, repoID)
	return err
}

func (s *Store) ListBranchNames(ctx context.Context, repoIDs []int64) ([]string, error) {
	if len(repoIDs) == 0 {
		return []string{}, nil
	}
	ph, args := int64Placeholders(repoIDs)
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT DISTINCT branch_name FROM branch_tips WHERE repo_id IN (%s) ORDER BY branch_name ASC`, ph), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) QueryCommitsWithFiles(
	ctx context.Context,
	repoIDs []int64,
	branchMode string,
	branchName string,
	excludeMerges bool,
	fromUnix *int64,
	toUnix *int64,
	firstParent ...bool,
) ([]CommitRecord, error) {
	if len(repoIDs) == 0 {
		return []CommitRecord{}, nil
	}
	fpMode := len(firstParent) > 0 && firstParent[0]
	ph, repoArgs := int64Placeholders(repoIDs)
	var qb strings.Builder
	var args []any
	selectCols := `
		SELECT DISTINCT c.repo_id, r.name, c.sha, c.author_name, c.author_email, c.author_email_norm,
		       c.authored_at, c.author_offset_min, c.first_parent_sha, c.subject, c.parent_count, c.is_merge`
	if fpMode {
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
		WHERE c2.first_parent_sha <> '')`)
		qb.WriteString(selectCols)
		qb.WriteString(`
		FROM commits c
		JOIN repositories r ON r.id = c.repo_id
		JOIN fp ON fp.repo_id = c.repo_id AND fp.sha = c.sha `)
		args = append(args, repoArgs...)
	} else {
		args = append(args, repoArgs...)
		qb.WriteString(selectCols)
		qb.WriteString(`
		FROM commits c
		JOIN repositories r ON r.id = c.repo_id `)
		switch branchMode {
		case "default":
			qb.WriteString(`JOIN branch_commits bc ON bc.repo_id = c.repo_id AND bc.commit_sha = c.sha AND bc.branch_name = r.default_branch `)
		case "specific":
			qb.WriteString(`JOIN branch_commits bc ON bc.repo_id = c.repo_id AND bc.commit_sha = c.sha AND bc.branch_name = ? `)
			args = append([]any{branchName}, args...)
		}
	}

	qb.WriteString(fmt.Sprintf(`WHERE c.repo_id IN (%s) `, ph))
	if excludeMerges {
		qb.WriteString(`AND c.is_merge = 0 `)
	}
	if fromUnix != nil {
		qb.WriteString(`AND c.authored_at >= ? `)
		args = append(args, *fromUnix)
	}
	if toUnix != nil {
		qb.WriteString(`AND c.authored_at <= ? `)
		args = append(args, *toUnix)
	}
	qb.WriteString(`ORDER BY c.authored_at ASC`)

	rows, err := s.db.QueryContext(ctx, qb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	commits := make([]CommitRecord, 0)
	type key struct {
		repoID int64
		sha    string
	}
	index := make(map[key]int)
	for rows.Next() {
		var c CommitRecord
		var isMerge int
		if err := rows.Scan(&c.RepoID, &c.RepoName, &c.SHA, &c.AuthorName, &c.AuthorEmail, &c.AuthorEmailNorm, &c.AuthoredAt, &c.AuthorOffsetMin, &c.FirstParentSHA, &c.Subject, &c.ParentCount, &isMerge); err != nil {
			return nil, err
		}
		c.IsMerge = isMerge == 1
		index[key{c.RepoID, c.SHA}] = len(commits)
		commits = append(commits, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(commits) == 0 {
		return commits, nil
	}

	ph2, fargs := int64Placeholders(repoIDs)
	frows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT repo_id, commit_sha, file_path, extension, additions, deletions, is_binary
		FROM commit_files WHERE repo_id IN (%s)`, ph2), fargs...)
	if err != nil {
		return nil, err
	}
	defer frows.Close()
	for frows.Next() {
		var repoID int64
		var sha string
		var f CommitFileRecord
		var isBin int
		if err := frows.Scan(&repoID, &sha, &f.FilePath, &f.Extension, &f.Additions, &f.Deletions, &isBin); err != nil {
			return nil, err
		}
		f.IsBinary = isBin == 1
		if idx, ok := index[key{repoID, sha}]; ok {
			commits[idx].Files = append(commits[idx].Files, f)
		}
	}
	return commits, frows.Err()
}

func (s *Store) ListRawAuthorIdentities(ctx context.Context) ([]RawAuthorIdentity, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT author_email_norm,
		       (SELECT c2.author_name FROM commits c2 WHERE c2.author_email_norm = c.author_email_norm ORDER BY c2.authored_at DESC LIMIT 1) AS latest_name,
		       COUNT(*) AS cnt
		FROM commits c
		GROUP BY author_email_norm
		ORDER BY cnt DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]RawAuthorIdentity, 0)
	for rows.Next() {
		var r RawAuthorIdentity
		if err := rows.Scan(&r.EmailNorm, &r.LatestName, &r.CommitCount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListAliasGroups(ctx context.Context) ([]AliasGroup, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, canonical_name, canonical_email, avatar_color FROM alias_groups ORDER BY canonical_name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := make([]AliasGroup, 0)
	byID := make(map[int64]int)
	for rows.Next() {
		var g AliasGroup
		if err := rows.Scan(&g.ID, &g.CanonicalName, &g.CanonicalEmail, &g.AvatarColor); err != nil {
			return nil, err
		}
		g.MemberEmails = []string{}
		byID[g.ID] = len(groups)
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	mrows, err := s.db.QueryContext(ctx, `SELECT group_id, match_email_norm FROM alias_members ORDER BY match_email_norm ASC`)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	for mrows.Next() {
		var gid int64
		var email string
		if err := mrows.Scan(&gid, &email); err != nil {
			return nil, err
		}
		if idx, ok := byID[gid]; ok {
			groups[idx].MemberEmails = append(groups[idx].MemberEmails, email)
		}
	}
	return groups, mrows.Err()
}

func (s *Store) SaveAliasGroup(ctx context.Context, g AliasGroup, source string) (AliasGroup, error) {
	seen := make(map[string]bool)
	cleaned := make([]string, 0, len(g.MemberEmails))
	for _, m := range g.MemberEmails {
		norm := strings.ToLower(strings.TrimSpace(m))
		if norm == "" || seen[norm] {
			continue
		}
		seen[norm] = true
		cleaned = append(cleaned, norm)
	}
	if g.ID == 0 && len(cleaned) == 0 {
		return AliasGroup{}, fmt.Errorf("alias group requires at least one member email")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AliasGroup{}, err
	}
	defer tx.Rollback()

	g.CanonicalName = strings.TrimSpace(g.CanonicalName)
	if (g.CanonicalName == "" || strings.Contains(g.CanonicalName, "@")) && len(cleaned) > 0 {
		if best := bestAuthorNameForEmails(ctx, tx, cleaned); best != "" {
			g.CanonicalName = best
		}
	}
	if g.CanonicalName == "" && len(cleaned) > 0 {
		g.CanonicalName = cleaned[0]
	}

	if g.ID == 0 {
		res, err := tx.ExecContext(ctx, `INSERT INTO alias_groups(canonical_name, canonical_email, avatar_color) VALUES (?, ?, ?)`,
			g.CanonicalName, strings.ToLower(strings.TrimSpace(g.CanonicalEmail)), g.AvatarColor)
		if err != nil {
			return AliasGroup{}, err
		}
		g.ID, err = res.LastInsertId()
		if err != nil {
			return AliasGroup{}, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE alias_groups SET canonical_name = ?, canonical_email = ?, avatar_color = ? WHERE id = ?`,
			g.CanonicalName, strings.ToLower(strings.TrimSpace(g.CanonicalEmail)), g.AvatarColor, g.ID); err != nil {
			return AliasGroup{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM alias_members WHERE group_id = ?`, g.ID); err != nil {
			return AliasGroup{}, err
		}
	}

	for _, norm := range cleaned {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO alias_members(group_id, match_email_norm, source) VALUES (?, ?, ?)`, g.ID, norm, source); err != nil {
			return AliasGroup{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM alias_groups WHERE id NOT IN (SELECT DISTINCT group_id FROM alias_members)`); err != nil {
		return AliasGroup{}, err
	}
	g.MemberEmails = cleaned
	return g, tx.Commit()
}

func (s *Store) DeleteAliasGroup(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM alias_groups WHERE id = ?`, id)
	return err
}

func (s *Store) repairEmailCanonicalNames(ctx context.Context) error {
	groups, err := s.ListAliasGroups(ctx)
	if err != nil {
		return err
	}
	for _, g := range groups {
		if strings.TrimSpace(g.CanonicalName) != "" && !strings.Contains(g.CanonicalName, "@") {
			continue
		}
		if len(g.MemberEmails) == 0 {
			continue
		}
		if best := bestAuthorNameForEmails(ctx, s.db, g.MemberEmails); best != "" {
			if _, err := s.db.ExecContext(ctx, `UPDATE alias_groups SET canonical_name = ? WHERE id = ?`, best, g.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func bestAuthorNameForEmails(ctx context.Context, q queryRower, emails []string) string {
	if len(emails) == 0 {
		return ""
	}
	ph := make([]string, len(emails))
	args := make([]any, len(emails))
	for i, e := range emails {
		ph[i] = "?"
		args[i] = strings.ToLower(strings.TrimSpace(e))
	}
	var name string
	err := q.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT author_name
		FROM commits
		WHERE author_email_norm IN (%s)
		  AND TRIM(author_name) != ''
		  AND author_name NOT LIKE '%%@%%'
		GROUP BY author_name
		ORDER BY COUNT(*) DESC, MAX(authored_at) DESC
		LIMIT 1`, strings.Join(ph, ",")), args...).Scan(&name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(name)
}

func (s *Store) ListNoiseRules(ctx context.Context) ([]NoiseRule, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, pattern, category, enabled, is_preset FROM noise_rules ORDER BY is_preset DESC, category ASC, pattern ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]NoiseRule, 0)
	for rows.Next() {
		var r NoiseRule
		var enabled, preset int
		if err := rows.Scan(&r.ID, &r.Pattern, &r.Category, &enabled, &preset); err != nil {
			return nil, err
		}
		r.Enabled = enabled == 1
		r.IsPreset = preset == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SaveNoiseRules(ctx context.Context, rules []NoiseRule) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM noise_rules`); err != nil {
		return err
	}
	for _, r := range rules {
		p := strings.TrimSpace(r.Pattern)
		if p == "" {
			continue
		}
		cat := r.Category
		if cat == "" {
			cat = "custom"
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO noise_rules(pattern, category, enabled, is_preset) VALUES (?, ?, ?, ?)`,
			p, cat, boolToInt(r.Enabled), boolToInt(r.IsPreset)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ResetNoiseRulesToDefault(ctx context.Context) ([]NoiseRule, error) {
	if err := s.SaveNoiseRules(ctx, DefaultNoisePresets); err != nil {
		return nil, err
	}
	return s.ListNoiseRules(ctx)
}

func (s *Store) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, created_at FROM workspaces ORDER BY name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Workspace, 0)
	byID := make(map[int64]int)
	for rows.Next() {
		var w Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.CreatedAt); err != nil {
			return nil, err
		}
		w.RepoIDs = []int64{}
		byID[w.ID] = len(out)
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rrows, err := s.db.QueryContext(ctx, `SELECT workspace_id, repo_id FROM workspace_repos ORDER BY repo_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rrows.Close()
	for rrows.Next() {
		var wid, rid int64
		if err := rrows.Scan(&wid, &rid); err != nil {
			return nil, err
		}
		if idx, ok := byID[wid]; ok {
			out[idx].RepoIDs = append(out[idx].RepoIDs, rid)
		}
	}
	return out, rrows.Err()
}

func (s *Store) SaveWorkspace(ctx context.Context, w Workspace) (Workspace, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Workspace{}, err
	}
	defer tx.Rollback()

	if w.ID == 0 {
		w.CreatedAt = time.Now().Unix()
		res, err := tx.ExecContext(ctx, `INSERT INTO workspaces(name, created_at) VALUES (?, ?)`, strings.TrimSpace(w.Name), w.CreatedAt)
		if err != nil {
			return Workspace{}, err
		}
		w.ID, err = res.LastInsertId()
		if err != nil {
			return Workspace{}, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE workspaces SET name = ? WHERE id = ?`, strings.TrimSpace(w.Name), w.ID); err != nil {
			return Workspace{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM workspace_repos WHERE workspace_id = ?`, w.ID); err != nil {
			return Workspace{}, err
		}
	}
	for _, rid := range w.RepoIDs {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO workspace_repos(workspace_id, repo_id) VALUES (?, ?)`, w.ID, rid); err != nil {
			return Workspace{}, err
		}
	}
	return w, tx.Commit()
}

func (s *Store) DeleteWorkspace(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM workspaces WHERE id = ?`, id)
	return err
}

func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO settings(key, value) VALUES (?, ?)`, key, value)
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRepo(r rowScanner) (Repository, error) {
	var repo Repository
	var hasTok int
	var synced sql.NullInt64
	var groupID sql.NullInt64
	if err := r.Scan(&repo.ID, &repo.Name, &repo.SourceType, &repo.SourceLocation, &repo.CachePath, &repo.CloneMode, &repo.DefaultBranch, &repo.OwnerName, &repo.OwnerAvatarURL, &hasTok, &synced, &repo.LastError, &groupID, &repo.SortOrder, &repo.CreatedAt); err != nil {
		return Repository{}, err
	}
	if repo.CloneMode == "" {
		repo.CloneMode = "full"
	}
	repo.HasToken = hasTok == 1
	if synced.Valid {
		v := synced.Int64
		repo.LastSyncedAt = &v
	}
	if groupID.Valid {
		v := groupID.Int64
		repo.GroupID = &v
	}
	return repo, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func int64Placeholders(ids []int64) (string, []any) {
	ph := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}
	return strings.Join(ph, ","), args
}
