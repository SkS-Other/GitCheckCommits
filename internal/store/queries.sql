-- name: GetRepo :one
SELECT id, name, source_type, source_location, cache_path, clone_mode, default_branch, owner_name, owner_avatar_url, has_token, last_synced_at, last_error, group_id, sort_order, created_at
FROM repositories
WHERE id = ?;

-- name: ListRepos :many
SELECT id, name, source_type, source_location, cache_path, clone_mode, default_branch, owner_name, owner_avatar_url, has_token, last_synced_at, last_error, group_id, sort_order, created_at
FROM repositories
ORDER BY sort_order ASC, name COLLATE NOCASE ASC;

-- name: ListRepoGroups :many
SELECT id, name, color, collapsed, sort_order, created_at
FROM repo_groups
ORDER BY sort_order ASC, name COLLATE NOCASE ASC;
