package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type GitHubProfile struct {
	ID              int64  `json:"id"`
	Provider        string `json:"provider"`
	BaseURL         string `json:"baseUrl"`
	Login           string `json:"login"`
	DisplayName     string `json:"displayName"`
	AvatarURL       string `json:"avatarUrl"`
	Bio             string `json:"bio"`
	Company         string `json:"company"`
	Location        string `json:"location"`
	Blog            string `json:"blog"`
	HTMLURL         string `json:"htmlUrl"`
	PublicRepos     int    `json:"publicRepos"`
	Followers       int    `json:"followers"`
	Following       int    `json:"following"`
	GitHubCreatedAt *int64 `json:"githubCreatedAt"`
	IsSelf          bool   `json:"isSelf"`
	HasToken        bool   `json:"hasToken"`
	LastSyncedAt    *int64 `json:"lastSyncedAt"`
	LastError       string `json:"lastError"`
	CreatedAt       int64  `json:"createdAt"`
}

type GitHubProfileRepo struct {
	ProfileID     int64  `json:"profileId"`
	RepoName      string `json:"repoName"`
	FullName      string `json:"fullName"`
	Description   string `json:"description"`
	Language      string `json:"language"`
	Stars         int    `json:"stars"`
	Forks         int    `json:"forks"`
	OpenIssues    int    `json:"openIssues"`
	IsPrivate     bool   `json:"isPrivate"`
	IsFork        bool   `json:"isFork"`
	CloneURL      string `json:"cloneUrl"`
	HTMLURL       string `json:"htmlUrl"`
	PushedAt      *int64 `json:"pushedAt"`
	TrackedRepoID *int64 `json:"trackedRepoId"`
	LocalCommits  int    `json:"localCommits"`
}

type GitHubProfileActivity struct {
	ProfileID int64  `json:"profileId"`
	DayBucket string `json:"dayBucket"`
	Commits   int    `json:"commits"`
	PRs       int    `json:"prs"`
	Issues    int    `json:"issues"`
}

type GitHubProfileDetail struct {
	Profile       GitHubProfile           `json:"profile"`
	Repos         []GitHubProfileRepo     `json:"repos"`
	Activity      []GitHubProfileActivity `json:"activity"`
	TotalStars    int                     `json:"totalStars"`
	TotalForks    int                     `json:"totalForks"`
	RecentCommits int                     `json:"recentCommits"`
	LocalCommits  int                     `json:"localCommits"`
}

const githubProfileSelectCols = `id, provider, base_url, login, display_name, avatar_url, bio, company, location, blog, html_url,
	public_repos, followers, following, github_created_at, is_self, has_token, last_synced_at, last_error, created_at`

func (s *Store) ListGitHubProfiles(ctx context.Context) ([]GitHubProfile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+githubProfileSelectCols+`
		FROM github_profiles
		ORDER BY is_self DESC, login COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]GitHubProfile, 0)
	for rows.Next() {
		p, err := scanGitHubProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetGitHubProfile(ctx context.Context, profileID int64) (GitHubProfile, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+githubProfileSelectCols+` FROM github_profiles WHERE id = ?`, profileID)
	return scanGitHubProfile(row)
}

func (s *Store) UpsertGitHubProfile(ctx context.Context, p GitHubProfile) (GitHubProfile, error) {
	login := strings.TrimSpace(p.Login)
	if login == "" {
		return GitHubProfile{}, errors.New("github profile login cannot be empty")
	}
	p.Login = login
	p.Provider = strings.ToLower(strings.TrimSpace(p.Provider))
	if p.Provider == "" {
		p.Provider = "github"
	}
	p.BaseURL = strings.TrimSpace(p.BaseURL)

	now := time.Now().Unix()
	if p.CreatedAt == 0 {
		p.CreatedAt = now
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return GitHubProfile{}, err
	}
	defer tx.Rollback()

	if p.IsSelf {
		if _, err := tx.ExecContext(ctx, `UPDATE github_profiles SET is_self = 0`); err != nil {
			return GitHubProfile{}, err
		}
	}

	var existingID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM github_profiles WHERE login = ? COLLATE NOCASE AND provider = ? AND base_url = ? COLLATE NOCASE`, login, p.Provider, p.BaseURL).Scan(&existingID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := tx.ExecContext(ctx, `INSERT INTO github_profiles(
			provider, base_url, login, display_name, avatar_url, bio, company, location, blog, html_url,
			public_repos, followers, following, github_created_at, is_self, has_token,
			last_synced_at, last_error, created_at
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Provider, p.BaseURL, p.Login, p.DisplayName, p.AvatarURL, p.Bio, p.Company, p.Location, p.Blog, p.HTMLURL,
			p.PublicRepos, p.Followers, p.Following, nullInt64Ptr(p.GitHubCreatedAt), boolToInt(p.IsSelf), boolToInt(p.HasToken),
			nullInt64Ptr(p.LastSyncedAt), p.LastError, p.CreatedAt,
		)
		if err != nil {
			return GitHubProfile{}, err
		}
		existingID, err = res.LastInsertId()
		if err != nil {
			return GitHubProfile{}, err
		}
	} else if err != nil {
		return GitHubProfile{}, err
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE github_profiles SET
			provider = ?, base_url = ?,
			display_name = ?, avatar_url = ?, bio = ?, company = ?, location = ?, blog = ?, html_url = ?,
			public_repos = ?, followers = ?, following = ?, github_created_at = ?, is_self = ?, has_token = ?,
			last_synced_at = ?, last_error = ?
			WHERE id = ?`,
			p.Provider, p.BaseURL,
			p.DisplayName, p.AvatarURL, p.Bio, p.Company, p.Location, p.Blog, p.HTMLURL,
			p.PublicRepos, p.Followers, p.Following, nullInt64Ptr(p.GitHubCreatedAt), boolToInt(p.IsSelf), boolToInt(p.HasToken),
			nullInt64Ptr(p.LastSyncedAt), p.LastError, existingID,
		); err != nil {
			return GitHubProfile{}, err
		}
	}

	out, err := scanGitHubProfile(tx.QueryRowContext(ctx, `SELECT `+githubProfileSelectCols+` FROM github_profiles WHERE id = ?`, existingID))
	if err != nil {
		return GitHubProfile{}, err
	}
	if err := tx.Commit(); err != nil {
		return GitHubProfile{}, err
	}
	return out, nil
}

func (s *Store) ReplaceGitHubProfileData(ctx context.Context, profileID int64, p GitHubProfile, repos []GitHubProfileRepo, activity []GitHubProfileActivity) error {
	now := time.Now().Unix()
	syncedAt := now
	if p.LastSyncedAt != nil && *p.LastSyncedAt > 0 {
		syncedAt = *p.LastSyncedAt
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE github_profiles SET
		display_name = ?, avatar_url = ?, bio = ?, company = ?, location = ?, blog = ?, html_url = ?,
		public_repos = ?, followers = ?, following = ?, github_created_at = ?, has_token = ?,
		last_synced_at = ?, last_error = ''
		WHERE id = ?`,
		p.DisplayName, p.AvatarURL, p.Bio, p.Company, p.Location, p.Blog, p.HTMLURL,
		p.PublicRepos, p.Followers, p.Following, nullInt64Ptr(p.GitHubCreatedAt), boolToInt(p.HasToken),
		syncedAt, profileID,
	); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM github_profile_repos WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	if len(repos) > 0 {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO github_profile_repos(
			profile_id, repo_name, full_name, description, language, stars, forks, open_issues,
			is_private, is_fork, clone_url, html_url, pushed_at
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		for _, r := range repos {
			if _, err := stmt.ExecContext(ctx,
				profileID, r.RepoName, r.FullName, r.Description, r.Language, r.Stars, r.Forks, r.OpenIssues,
				boolToInt(r.IsPrivate), boolToInt(r.IsFork), r.CloneURL, r.HTMLURL, nullInt64Ptr(r.PushedAt),
			); err != nil {
				return err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM github_profile_activity WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	if len(activity) > 0 {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO github_profile_activity(
			profile_id, day_bucket, commits, prs, issues
		) VALUES(?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		for _, a := range activity {
			if _, err := stmt.ExecContext(ctx, profileID, a.DayBucket, a.Commits, a.PRs, a.Issues); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *Store) UpdateGitHubProfileError(ctx context.Context, profileID int64, errMsg string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE github_profiles SET last_error = ? WHERE id = ?`, errMsg, profileID)
	return err
}

func (s *Store) UpdateGitHubProfileHasToken(ctx context.Context, profileID int64, hasToken bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE github_profiles SET has_token = ? WHERE id = ?`, boolToInt(hasToken), profileID)
	return err
}

func (s *Store) GetGitHubProfileDetail(ctx context.Context, profileID int64) (GitHubProfileDetail, error) {
	prof, err := s.GetGitHubProfile(ctx, profileID)
	if err != nil {
		return GitHubProfileDetail{}, err
	}

	detail := GitHubProfileDetail{
		Profile:  prof,
		Repos:    make([]GitHubProfileRepo, 0),
		Activity: make([]GitHubProfileActivity, 0),
	}

	// Build local repository lookup maps.
	type ownerNameKey struct {
		owner string
		name  string
	}
	byURL := make(map[string]int64)
	byOwnerName := make(map[ownerNameKey]int64)

	localRows, err := s.db.QueryContext(ctx, `SELECT id, source_location, owner_name, name FROM repositories`)
	if err != nil {
		return GitHubProfileDetail{}, err
	}
	for localRows.Next() {
		var id int64
		var src, owner, name string
		if err := localRows.Scan(&id, &src, &owner, &name); err != nil {
			_ = localRows.Close()
			return GitHubProfileDetail{}, err
		}
		if norm := normalizeRepoURL(src); norm != "" {
			byURL[norm] = id
		}
		o := strings.ToLower(strings.TrimSpace(owner))
		n := strings.ToLower(strings.TrimSpace(name))
		if o != "" && n != "" {
			byOwnerName[ownerNameKey{owner: o, name: n}] = id
		}
	}
	if err := localRows.Err(); err != nil {
		_ = localRows.Close()
		return GitHubProfileDetail{}, err
	}
	_ = localRows.Close()

	// Load profile repos sorted by stars DESC, repo_name COLLATE NOCASE ASC.
	repoRows, err := s.db.QueryContext(ctx, `SELECT
		profile_id, repo_name, full_name, description, language, stars, forks, open_issues,
		is_private, is_fork, clone_url, html_url, pushed_at
		FROM github_profile_repos
		WHERE profile_id = ?
		ORDER BY stars DESC, repo_name COLLATE NOCASE ASC`, profileID)
	if err != nil {
		return GitHubProfileDetail{}, err
	}
	for repoRows.Next() {
		var r GitHubProfileRepo
		var isPriv, isFork int
		var pushed sql.NullInt64
		if err := repoRows.Scan(
			&r.ProfileID, &r.RepoName, &r.FullName, &r.Description, &r.Language,
			&r.Stars, &r.Forks, &r.OpenIssues, &isPriv, &isFork,
			&r.CloneURL, &r.HTMLURL, &pushed,
		); err != nil {
			_ = repoRows.Close()
			return GitHubProfileDetail{}, err
		}
		r.IsPrivate = isPriv == 1
		r.IsFork = isFork == 1
		if pushed.Valid {
			v := pushed.Int64
			r.PushedAt = &v
		}

		// Match against local repositories.
		var matchedID int64
		var matched bool
		if norm := normalizeRepoURL(r.CloneURL); norm != "" {
			matchedID, matched = byURL[norm]
		}
		if !matched {
			if norm := normalizeRepoURL(r.HTMLURL); norm != "" {
				matchedID, matched = byURL[norm]
			}
		}
		if !matched {
			owner, name := splitFullName(r.FullName)
			if owner != "" && name != "" {
				matchedID, matched = byOwnerName[ownerNameKey{
					owner: strings.ToLower(owner),
					name:  strings.ToLower(name),
				}]
			}
		}
		if matched {
			idCopy := matchedID
			r.TrackedRepoID = &idCopy
		}

		detail.TotalStars += r.Stars
		detail.TotalForks += r.Forks
		detail.Repos = append(detail.Repos, r)
	}
	if err := repoRows.Err(); err != nil {
		_ = repoRows.Close()
		return GitHubProfileDetail{}, err
	}
	_ = repoRows.Close()

	// Compute local commit counts after closing repoRows (store uses MaxOpenConns=1).
	commitCountCache := make(map[int64]int)
	for i := range detail.Repos {
		if detail.Repos[i].TrackedRepoID == nil {
			continue
		}
		matchedID := *detail.Repos[i].TrackedRepoID
		cnt, ok := commitCountCache[matchedID]
		if !ok {
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM commits WHERE repo_id = ?`, matchedID).Scan(&cnt); err != nil {
				return GitHubProfileDetail{}, err
			}
			commitCountCache[matchedID] = cnt
		}
		detail.Repos[i].LocalCommits = cnt
		detail.LocalCommits += cnt
	}

	// Load activity sorted by day_bucket ASC.
	actRows, err := s.db.QueryContext(ctx, `SELECT profile_id, day_bucket, commits, prs, issues
		FROM github_profile_activity
		WHERE profile_id = ?
		ORDER BY day_bucket ASC`, profileID)
	if err != nil {
		return GitHubProfileDetail{}, err
	}
	defer actRows.Close()

	for actRows.Next() {
		var a GitHubProfileActivity
		if err := actRows.Scan(&a.ProfileID, &a.DayBucket, &a.Commits, &a.PRs, &a.Issues); err != nil {
			return GitHubProfileDetail{}, err
		}
		detail.RecentCommits += a.Commits
		detail.Activity = append(detail.Activity, a)
	}
	if err := actRows.Err(); err != nil {
		return GitHubProfileDetail{}, err
	}

	return detail, nil
}

func (s *Store) SetSelfGitHubProfile(ctx context.Context, profileID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE github_profiles SET is_self = 0`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE github_profiles SET is_self = 1 WHERE id = ?`, profileID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteGitHubProfile(ctx context.Context, profileID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM github_profiles WHERE id = ?`, profileID)
	return err
}

func scanGitHubProfile(r rowScanner) (GitHubProfile, error) {
	var p GitHubProfile
	var ghCreated, synced sql.NullInt64
	var isSelf, hasTok int
	if err := r.Scan(
		&p.ID, &p.Provider, &p.BaseURL, &p.Login, &p.DisplayName, &p.AvatarURL, &p.Bio, &p.Company, &p.Location, &p.Blog, &p.HTMLURL,
		&p.PublicRepos, &p.Followers, &p.Following, &ghCreated, &isSelf, &hasTok, &synced, &p.LastError, &p.CreatedAt,
	); err != nil {
		return GitHubProfile{}, err
	}
	if p.Provider == "" {
		p.Provider = "github"
	}
	p.IsSelf = isSelf == 1
	p.HasToken = hasTok == 1
	if ghCreated.Valid {
		v := ghCreated.Int64
		p.GitHubCreatedAt = &v
	}
	if synced.Valid {
		v := synced.Int64
		p.LastSyncedAt = &v
	}
	return p, nil
}

func nullInt64Ptr(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func normalizeRepoURL(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	s = strings.TrimSuffix(s, ".git")
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	return s
}

func splitFullName(fullName string) (owner, name string) {
	parts := strings.SplitN(strings.TrimSpace(fullName), "/", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}
