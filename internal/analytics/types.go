package analytics

type AnalyticsQuery struct {
	RepoIDs              []int64 `json:"repoIds"`
	BranchMode           string  `json:"branchMode"` // "default" | "all" | "specific"
	BranchName           string  `json:"branchName"`
	ExcludeMerges        bool    `json:"excludeMerges"`
	FromUnix             *int64  `json:"fromUnix"`
	ToUnix               *int64  `json:"toUnix"`
	Metric               string  `json:"metric"`      // "commits" | "additions" | "deletions"
	Granularity          string  `json:"granularity"` // "auto" | "day" | "week" | "month"
	NoiseFilterEnabled   bool    `json:"noiseFilterEnabled"`
	HideNoiseOnlyCommits bool    `json:"hideNoiseOnlyCommits"`
	SearchAuthor         string  `json:"searchAuthor"`
	TimezoneMode         string  `json:"timezoneMode"`
	FirstParent          bool    `json:"firstParent"`
}

type TimeBucket struct {
	Timestamp int64 `json:"timestamp"`
	Commits   int   `json:"commits"`
	Additions int   `json:"additions"`
	Deletions int   `json:"deletions"`
}

type RepoContribution struct {
	RepoID    int64  `json:"repoId"`
	RepoName  string `json:"repoName"`
	Commits   int    `json:"commits"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

type ContributorSummary struct {
	Key              string             `json:"key"`
	GroupID          int64              `json:"groupId"`
	Rank             int                `json:"rank"`
	DisplayName      string             `json:"displayName"`
	PrimaryEmail     string             `json:"primaryEmail"`
	AvatarColor      string             `json:"avatarColor"`
	AvatarCandidates []string           `json:"avatarCandidates"`
	Commits          int                `json:"commits"`
	Additions        int                `json:"additions"`
	Deletions        int                `json:"deletions"`
	Series           []int              `json:"series"` // aligned 1:1 with DashboardResponse.WindowBuckets
	RepoBreakdown    []RepoContribution `json:"repoBreakdown"`
}

type NoiseImpactSummary struct {
	ExcludedFiles     int `json:"excludedFiles"`
	ExcludedAdditions int `json:"excludedAdditions"`
	ExcludedDeletions int `json:"excludedDeletions"`
	ActiveRulesCount  int `json:"activeRulesCount"`
}

type BusFactorPoint struct {
	Timestamp int64 `json:"timestamp"`
	BusFactor int   `json:"busFactor"`
	TopShare  int   `json:"topShare"`
}

type DashboardResponse struct {
	ResolvedGranularity string               `json:"resolvedGranularity"`
	MinTimestamp        int64                `json:"minTimestamp"`
	MaxTimestamp        int64                `json:"maxTimestamp"`
	WindowStart         int64                `json:"windowStart"`
	WindowEnd           int64                `json:"windowEnd"`
	TotalCommits        int                  `json:"totalCommits"`
	TotalAdditions      int                  `json:"totalAdditions"`
	TotalDeletions      int                  `json:"totalDeletions"`
	FullTimeline        []TimeBucket         `json:"fullTimeline"`
	WindowBuckets       []TimeBucket         `json:"windowBuckets"`
	SharedMaxY          int                  `json:"sharedMaxY"`
	Contributors        []ContributorSummary `json:"contributors"`
	NoiseImpact         NoiseImpactSummary   `json:"noiseImpact"`
	BusFactorSeries     []BusFactorPoint     `json:"busFactorSeries"`
}

type ContributorDetailQuery struct {
	AnalyticsQuery
	AuthorKey  string `json:"authorKey"`
	SearchText string `json:"searchText"`
}

type CommitFileDetail struct {
	FilePath  string `json:"filePath"`
	Extension string `json:"extension"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	IsBinary  bool   `json:"isBinary"`
	IsNoisy   bool   `json:"isNoisy"`
}

type CommitDetail struct {
	RepoID     int64              `json:"repoId"`
	RepoName   string             `json:"repoName"`
	SHA        string             `json:"sha"`
	ShortSHA   string             `json:"shortSha"`
	AuthoredAt int64              `json:"authoredAt"`
	Subject    string             `json:"subject"`
	IsMerge    bool               `json:"isMerge"`
	Additions  int                `json:"additions"`
	Deletions  int                `json:"deletions"`
	Files      []CommitFileDetail `json:"files"`
}

type PathStat struct {
	Path      string `json:"path"`
	Commits   int    `json:"commits"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

type LanguageStat struct {
	Extension  string  `json:"extension"`
	Language   string  `json:"language"`
	Commits    int     `json:"commits"`
	Additions  int     `json:"additions"`
	Deletions  int     `json:"deletions"`
	Percentage float64 `json:"percentage"`
}

type ContributorDetailResponse struct {
	Summary        ContributorSummary `json:"summary"`
	Commits        []CommitDetail     `json:"commits"`
	TopDirectories []PathStat         `json:"topDirectories"`
	TopFiles       []PathStat         `json:"topFiles"`
	Languages      []LanguageStat     `json:"languages"`
}
