package store

import (
	"context"
	"errors"
	"strings"
	"time"
)

type UnifiedProfile struct {
	ID          int64   `json:"id"`
	DisplayName string  `json:"displayName"`
	AvatarURL   string  `json:"avatarUrl"`
	MemberIDs   []int64 `json:"memberIds"`
	CreatedAt   int64   `json:"createdAt"`
}

func (s *Store) ListUnifiedProfiles(ctx context.Context) ([]UnifiedProfile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, display_name, avatar_url, created_at
		FROM unified_profiles
		ORDER BY display_name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}

	out := make([]UnifiedProfile, 0)
	indexByID := make(map[int64]int)
	for rows.Next() {
		var u UnifiedProfile
		if err := rows.Scan(&u.ID, &u.DisplayName, &u.AvatarURL, &u.CreatedAt); err != nil {
			_ = rows.Close()
			return nil, err
		}
		u.MemberIDs = make([]int64, 0)
		indexByID[u.ID] = len(out)
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	if len(out) == 0 {
		return out, nil
	}

	memberRows, err := s.db.QueryContext(ctx, `SELECT unified_id, profile_id
		FROM unified_profile_members
		ORDER BY unified_id ASC, profile_id ASC`)
	if err != nil {
		return nil, err
	}
	defer memberRows.Close()

	for memberRows.Next() {
		var unifiedID, profileID int64
		if err := memberRows.Scan(&unifiedID, &profileID); err != nil {
			return nil, err
		}
		if idx, ok := indexByID[unifiedID]; ok {
			out[idx].MemberIDs = append(out[idx].MemberIDs, profileID)
		}
	}
	if err := memberRows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateUnifiedProfile(ctx context.Context, displayName, avatarURL string, memberIDs []int64) (UnifiedProfile, error) {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return UnifiedProfile{}, errors.New("unified profile display name cannot be empty")
	}

	seen := make(map[int64]struct{}, len(memberIDs))
	deduped := make([]int64, 0, len(memberIDs))
	for _, id := range memberIDs {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		deduped = append(deduped, id)
	}
	if len(deduped) < 2 {
		return UnifiedProfile{}, errors.New("unified profile requires at least 2 distinct members")
	}

	now := time.Now().Unix()
	avatar := strings.TrimSpace(avatarURL)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return UnifiedProfile{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `INSERT INTO unified_profiles(display_name, avatar_url, created_at) VALUES(?, ?, ?)`,
		name, avatar, now,
	)
	if err != nil {
		return UnifiedProfile{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return UnifiedProfile{}, err
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO unified_profile_members(unified_id, profile_id) VALUES(?, ?)`)
	if err != nil {
		return UnifiedProfile{}, err
	}
	defer stmt.Close()

	for _, memberID := range deduped {
		if _, err := stmt.ExecContext(ctx, id, memberID); err != nil {
			return UnifiedProfile{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return UnifiedProfile{}, err
	}

	return UnifiedProfile{
		ID:          id,
		DisplayName: name,
		AvatarURL:   avatar,
		MemberIDs:   deduped,
		CreatedAt:   now,
	}, nil
}

func (s *Store) DeleteUnifiedProfile(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM unified_profiles WHERE id = ?`, id)
	return err
}
