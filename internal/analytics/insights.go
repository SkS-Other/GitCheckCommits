package analytics

import (
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/krl76/GitCheckCommits/internal/conventional"
	"github.com/krl76/GitCheckCommits/internal/filter"
	"github.com/krl76/GitCheckCommits/internal/identity"
	"github.com/krl76/GitCheckCommits/internal/store"
)

type FileHotspot struct {
	FilePath  string `json:"filePath"`
	Commits   int    `json:"commits"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Churn     int    `json:"churn"`
}

type DirOwnership struct {
	Directory string  `json:"directory"`
	TopAuthor string  `json:"topAuthor"`
	SharePct  float64 `json:"sharePct"`
	Commits   int     `json:"commits"`
	BusFactor int     `json:"busFactor"`
}

type CommitHygiene struct {
	Total           int            `json:"total"`
	Conventional    int            `json:"conventional"`
	ConventionalPct float64        `json:"conventionalPct"`
	TypeCounts      map[string]int `json:"typeCounts"`
	FixupWIP        int            `json:"fixupWip"`
	AvgSubjectLen   float64        `json:"avgSubjectLen"`
	LongSubjects    int            `json:"longSubjects"`
}

type TeamInsights struct {
	Heatmap       [7][24]int     `json:"heatmap"` // 0=Mon..6=Sun
	WeekendPct    float64        `json:"weekendPct"`
	NightPct      float64        `json:"nightPct"`   // 22:00..04:59
	Chronotype    string         `json:"chronotype"` // "owl" | "lark" | "balanced"
	PeakHour      int            `json:"peakHour"`
	PeakWeekday   int            `json:"peakWeekday"`
	TotalCommits  int            `json:"totalCommits"`
	TotalLines    int            `json:"totalLines"`
	ChurnRatio    float64        `json:"churnRatio"` // deletions / max(1, additions)
	AvgCommitSize float64        `json:"avgCommitSize"`
	Hotspots      []FileHotspot  `json:"hotspots"`
	Ownership     []DirOwnership `json:"ownership"`
	Hygiene       CommitHygiene  `json:"commitHygiene"`
}

func ComputeTeamInsights(commits []store.CommitRecord, aliases []store.AliasGroup, matcher *filter.Matcher, hideNoiseOnly bool, timezoneMode ...string) TeamInsights {
	authorTZ := len(timezoneMode) > 0 && timezoneMode[0] == "author"
	out := TeamInsights{
		Chronotype: "balanced",
		Hotspots:   make([]FileHotspot, 0),
		Ownership:  make([]DirOwnership, 0),
		Hygiene:    CommitHygiene{TypeCounts: make(map[string]int)},
	}
	if len(commits) == 0 {
		return out
	}

	resolver := identity.NewResolver(aliases)
	authorNames := make(map[string]string)

	type dirAccum struct {
		commits int
		authors map[string]int
	}

	fileMap := make(map[string]*FileHotspot)
	dirMap := make(map[string]*dirAccum)

	weekendCount := 0
	nightCount := 0
	morningCount := 0
	totalAdd := 0
	totalDel := 0

	var hourTotals [24]int
	var dayTotals [7]int

	included := 0
	for _, c := range commits {
		files := c.Files
		if matcher != nil {
			clean := make([]store.CommitFileRecord, 0, len(files))
			for _, f := range files {
				if !matcher.IsNoisy(f.FilePath) {
					clean = append(clean, f)
				}
			}
			if hideNoiseOnly && len(files) > 0 && len(clean) == 0 {
				continue
			}
			files = clean
		}
		included++
		subject := strings.TrimSpace(c.Subject)
		subjectLen := utf8.RuneCountInString(subject)
		out.Hygiene.Total++
		out.Hygiene.AvgSubjectLen += float64(subjectLen)
		if subjectLen > 72 {
			out.Hygiene.LongSubjects++
		}
		if cc, ok := conventional.Parse(subject); ok {
			out.Hygiene.Conventional++
			out.Hygiene.TypeCounts[cc.Type]++
		} else {
			lower := strings.ToLower(subject)
			if strings.HasPrefix(lower, "fixup!") || strings.HasPrefix(lower, "squash!") || strings.HasPrefix(lower, "wip") {
				out.Hygiene.FixupWIP++
			}
		}
		ts := c.AuthoredAt
		if authorTZ {
			ts += int64(c.AuthorOffsetMin) * 60
		}
		t := time.Unix(ts, 0).UTC()
		monIdx := (int(t.Weekday()) + 6) % 7 // Mon=0..Sat=5, Sun=6
		hour := t.Hour()

		out.Heatmap[monIdx][hour]++
		hourTotals[hour]++
		dayTotals[monIdx]++

		if monIdx >= 5 {
			weekendCount++
		}
		if hour >= 22 || hour < 5 {
			nightCount++
		}
		if hour >= 6 && hour <= 11 {
			morningCount++
		}

		emailNorm := strings.ToLower(strings.TrimSpace(c.AuthorEmailNorm))
		if emailNorm == "" {
			emailNorm = strings.ToLower(strings.TrimSpace(c.AuthorEmail))
		}
		author := resolver.Resolve(emailNorm, c.AuthorName)
		authorName := strings.TrimSpace(author.DisplayName)
		if authorName == "" {
			authorName = author.PrimaryEmail
		}
		authorNames[author.Key] = authorName
		seenFiles := make(map[string]bool)
		seenDirs := make(map[string]bool)

		for _, f := range files {
			fp := strings.TrimSpace(f.FilePath)
			totalAdd += f.Additions
			totalDel += f.Deletions
			if fp == "" {
				continue
			}

			hs, ok := fileMap[fp]
			if !ok {
				hs = &FileHotspot{FilePath: fp}
				fileMap[fp] = hs
			}
			if !seenFiles[fp] {
				hs.Commits++
				seenFiles[fp] = true
			}
			hs.Additions += f.Additions
			hs.Deletions += f.Deletions
			hs.Churn = hs.Additions + hs.Deletions

			dir := firstSegmentDir(fp)
			if !seenDirs[dir] {
				seenDirs[dir] = true
				da, ok := dirMap[dir]
				if !ok {
					da = &dirAccum{authors: make(map[string]int)}
					dirMap[dir] = da
				}
				da.commits++
				da.authors[author.Key]++
			}
		}
	}

	if included == 0 {
		return out
	}
	out.TotalCommits = included
	out.TotalLines = totalAdd + totalDel
	denom := totalAdd
	if denom < 1 {
		denom = 1
	}
	out.ChurnRatio = math.Round(float64(totalDel)*100/float64(denom)) / 100
	out.AvgCommitSize = math.Round(float64(out.TotalLines)*10/float64(out.TotalCommits)) / 10

	out.WeekendPct = math.Round(float64(weekendCount)*1000/float64(out.TotalCommits)) / 10
	out.NightPct = math.Round(float64(nightCount)*1000/float64(out.TotalCommits)) / 10
	if included > 0 {
		out.Hygiene.ConventionalPct = math.Round(float64(out.Hygiene.Conventional)*1000/float64(included)) / 10
		out.Hygiene.AvgSubjectLen = math.Round(out.Hygiene.AvgSubjectLen/float64(included)*10) / 10
	}
	morningPct := float64(morningCount) * 100 / float64(out.TotalCommits)
	if out.NightPct >= 30 {
		out.Chronotype = "owl"
	} else if morningPct >= 35 {
		out.Chronotype = "lark"
	} else {
		out.Chronotype = "balanced"
	}

	maxHourVal := -1
	for h := 0; h < 24; h++ {
		if hourTotals[h] > maxHourVal {
			maxHourVal = hourTotals[h]
			out.PeakHour = h
		}
	}
	maxDayVal := -1
	for d := 0; d < 7; d++ {
		if dayTotals[d] > maxDayVal {
			maxDayVal = dayTotals[d]
			out.PeakWeekday = d
		}
	}

	hotspots := make([]FileHotspot, 0, len(fileMap))
	for _, hs := range fileMap {
		hotspots = append(hotspots, *hs)
	}
	sort.Slice(hotspots, func(i, j int) bool {
		if hotspots[i].Commits != hotspots[j].Commits {
			return hotspots[i].Commits > hotspots[j].Commits
		}
		if hotspots[i].Churn != hotspots[j].Churn {
			return hotspots[i].Churn > hotspots[j].Churn
		}
		return hotspots[i].FilePath < hotspots[j].FilePath
	})
	if len(hotspots) > 10 {
		hotspots = hotspots[:10]
	}
	out.Hotspots = hotspots

	ownership := make([]DirOwnership, 0, len(dirMap))
	for dir, da := range dirMap {
		type authorCount struct {
			name  string
			count int
		}
		counts := make([]authorCount, 0, len(da.authors))
		for key, cnt := range da.authors {
			counts = append(counts, authorCount{name: authorNames[key], count: cnt})
		}
		sort.Slice(counts, func(i, j int) bool {
			if counts[i].count != counts[j].count {
				return counts[i].count > counts[j].count
			}
			return counts[i].name < counts[j].name
		})

		topAuthor := ""
		topCount := 0
		if len(counts) > 0 {
			topAuthor = counts[0].name
			topCount = counts[0].count
		}
		sharePct := 0.0
		if da.commits > 0 {
			sharePct = math.Round(float64(topCount)*1000/float64(da.commits)) / 10
		}

		// Bus factor: minimum number of top authors covering at least 50% of directory commits.
		busFactor := 0
		covered := 0
		threshold := float64(da.commits) * 0.5
		for _, ac := range counts {
			covered += ac.count
			busFactor++
			if float64(covered) >= threshold {
				break
			}
		}

		ownership = append(ownership, DirOwnership{
			Directory: dir,
			TopAuthor: topAuthor,
			SharePct:  sharePct,
			Commits:   da.commits,
			BusFactor: busFactor,
		})
	}
	sort.Slice(ownership, func(i, j int) bool {
		if ownership[i].Commits != ownership[j].Commits {
			return ownership[i].Commits > ownership[j].Commits
		}
		return ownership[i].Directory < ownership[j].Directory
	})
	if len(ownership) > 10 {
		ownership = ownership[:10]
	}
	out.Ownership = ownership

	return out
}

func firstSegmentDir(filePath string) string {
	p := strings.TrimPrefix(strings.ReplaceAll(filePath, "\\", "/"), "/")
	if idx := strings.Index(p, "/"); idx > 0 {
		return p[:idx]
	}
	return "/"
}
