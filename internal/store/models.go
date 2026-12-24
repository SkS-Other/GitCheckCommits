package store

type RepoGroup struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	Collapsed bool   `json:"collapsed"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt int64  `json:"createdAt"`
}

type Repository struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	SourceType     string `json:"sourceType"` // "local" | "remote"
	SourceLocation string `json:"sourceLocation"`
	CachePath      string `json:"cachePath"`
	CloneMode      string `json:"cloneMode"` // "full" | "commits_only"
	DefaultBranch  string `json:"defaultBranch"`
	OwnerName      string `json:"ownerName"`
	OwnerAvatarURL string `json:"ownerAvatarUrl"`
	HasToken       bool   `json:"hasToken"`
	LastSyncedAt   *int64 `json:"lastSyncedAt"`
	LastError      string `json:"lastError"`
	GroupID        *int64 `json:"groupId"`
	SortOrder      int    `json:"sortOrder"`
	CreatedAt      int64  `json:"createdAt"`
}

type CommitFileRecord struct {
	FilePath  string `json:"filePath"`
	Extension string `json:"extension"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	IsBinary  bool   `json:"isBinary"`
}

type CommitRecord struct {
	RepoID          int64              `json:"repoId"`
	RepoName        string             `json:"repoName"`
	SHA             string             `json:"sha"`
	AuthorName      string             `json:"authorName"`
	AuthorEmail     string             `json:"authorEmail"`
	AuthorEmailNorm string             `json:"authorEmailNorm"`
	AuthoredAt      int64              `json:"authoredAt"`
	AuthorOffsetMin int                `json:"authorOffsetMin"`
	FirstParentSHA  string             `json:"firstParentSha"`
	Subject         string             `json:"subject"`
	ParentCount     int                `json:"parentCount"`
	IsMerge         bool               `json:"isMerge"`
	Files           []CommitFileRecord `json:"files"`
}

type CommitDailyStat struct {
	RepoID    int64 `json:"repoId"`
	Day       int64 `json:"day"`
	Commits   int   `json:"commits"`
	Additions int   `json:"additions"`
	Deletions int   `json:"deletions"`
}

type AliasGroup struct {
	ID             int64    `json:"id"`
	CanonicalName  string   `json:"canonicalName"`
	CanonicalEmail string   `json:"canonicalEmail"`
	AvatarColor    string   `json:"avatarColor"`
	MemberEmails   []string `json:"memberEmails"`
}

type NoiseRule struct {
	ID       int64  `json:"id"`
	Pattern  string `json:"pattern"`
	Category string `json:"category"` // "lockfile" | "build" | "generated" | "custom"
	Enabled  bool   `json:"enabled"`
	IsPreset bool   `json:"isPreset"`
}

type Workspace struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	RepoIDs   []int64 `json:"repoIds"`
	CreatedAt int64   `json:"createdAt"`
}

type RawAuthorIdentity struct {
	EmailNorm   string `json:"emailNorm"`
	LatestName  string `json:"latestName"`
	CommitCount int    `json:"commitCount"`
}
