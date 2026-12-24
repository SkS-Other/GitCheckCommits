package analytics

import (
	"context"
	"sort"
	"strings"

	"github.com/krl76/GitCheckCommits/internal/filter"
	"github.com/krl76/GitCheckCommits/internal/identity"
)

func (e *Engine) getDashboardWithSQL(ctx context.Context, q AnalyticsQuery, resolver *identity.Resolver, matcher *filter.Matcher, activeRules int) (DashboardResponse, error) {
	noisyPaths := make([]string, 0)
	if matcher != nil {
		paths, err := e.store.ListDistinctFilePaths(ctx, q.RepoIDs)
		if err != nil {
			return DashboardResponse{}, err
		}
		for _, p := range paths {
			if matcher.IsNoisy(p) {
				noisyPaths = append(noisyPaths, p)
			}
		}
	}
	minTS, maxTS, ok, err := e.store.QueryCommitTimeRange(ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FirstParent, q.TimezoneMode)
	if err != nil {
		return DashboardResponse{}, err
	}
	if !ok {
		return DashboardResponse{
			ResolvedGranularity: "week",
			FullTimeline:        []TimeBucket{},
			WindowBuckets:       []TimeBucket{},
			Contributors:        []ContributorSummary{},
			NoiseImpact:         NoiseImpactSummary{ActiveRulesCount: activeRules},
			BusFactorSeries:     []BusFactorPoint{},
		}, nil
	}
	winStart := minTS
	winEnd := maxTS
	if q.FromUnix != nil && *q.FromUnix > winStart {
		winStart = *q.FromUnix
	}
	if q.ToUnix != nil && *q.ToUnix < winEnd {
		winEnd = *q.ToUnix
	}
	disjoint := (q.FromUnix != nil && *q.FromUnix > maxTS) ||
		(q.ToUnix != nil && *q.ToUnix < minTS) ||
		(q.FromUnix != nil && q.ToUnix != nil && *q.FromUnix > *q.ToUnix) ||
		winStart > winEnd

	granStart, granEnd := winStart, winEnd
	if disjoint {
		granStart, granEnd = minTS, maxTS
	}
	gran := resolveGranularity(q.Granularity, granStart, granEnd)
	fullKeys := buildBucketKeys(minTS, maxTS, gran)
	fullIdx := make(map[int64]int, len(fullKeys))
	fullTimeline := make([]TimeBucket, len(fullKeys))
	for i, ts := range fullKeys {
		fullIdx[ts] = i
		fullTimeline[i] = TimeBucket{Timestamp: ts}
	}

	allRows, err := e.store.QueryDailyAggregate(ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FirstParent, q.TimezoneMode, noisyPaths, q.HideNoiseOnlyCommits, nil, nil)
	if err != nil {
		return DashboardResponse{}, err
	}
	for _, row := range allRows {
		bKey := bucketFloor(row.Day, gran)
		if idx, ok := fullIdx[bKey]; ok {
			fullTimeline[idx].Commits += row.Commits
			fullTimeline[idx].Additions += row.Additions
			fullTimeline[idx].Deletions += row.Deletions
		}
	}

	var winKeys []int64
	if !disjoint {
		winKeys = buildBucketKeys(winStart, winEnd, gran)
	}
	winIdx := make(map[int64]int, len(winKeys))
	winBuckets := make([]TimeBucket, len(winKeys))
	for i, ts := range winKeys {
		winIdx[ts] = i
		winBuckets[i] = TimeBucket{Timestamp: ts}
	}

	type contribAccum struct {
		summary ContributorSummary
		repos   map[int64]*RepoContribution
	}
	contribs := make(map[string]*contribAccum)
	noiseImpact := NoiseImpactSummary{ActiveRulesCount: activeRules}
	totalCommits, totalAdd, totalDel := 0, 0, 0

	if !disjoint {
		winRows, err := e.store.QueryDailyAggregate(ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FirstParent, q.TimezoneMode, noisyPaths, q.HideNoiseOnlyCommits, &winStart, &winEnd)
		if err != nil {
			return DashboardResponse{}, err
		}
		for _, row := range winRows {
			noiseImpact.ExcludedFiles += row.NoisyFiles
			noiseImpact.ExcludedAdditions += row.NoisyAdditions
			noiseImpact.ExcludedDeletions += row.NoisyDeletions
			totalCommits += row.Commits
			totalAdd += row.Additions
			totalDel += row.Deletions
			bKey := bucketFloor(row.Day, gran)
			wIdx, hasWin := winIdx[bKey]
			if hasWin {
				winBuckets[wIdx].Commits += row.Commits
				winBuckets[wIdx].Additions += row.Additions
				winBuckets[wIdx].Deletions += row.Deletions
			}
			author := resolver.Resolve(row.EmailNorm, row.AuthorName)
			acc, ok := contribs[author.Key]
			if !ok {
				acc = &contribAccum{
					summary: ContributorSummary{
						Key:              author.Key,
						GroupID:          author.GroupID,
						DisplayName:      author.DisplayName,
						PrimaryEmail:     author.PrimaryEmail,
						AvatarColor:      author.AvatarColor,
						AvatarCandidates: author.AvatarCandidates,
						Series:           make([]int, len(winBuckets)),
						RepoBreakdown:    []RepoContribution{},
					},
					repos: make(map[int64]*RepoContribution),
				}
				contribs[author.Key] = acc
			}
			acc.summary.Commits += row.Commits
			acc.summary.Additions += row.Additions
			acc.summary.Deletions += row.Deletions
			if hasWin {
				acc.summary.Series[wIdx] += metricDelta(q.Metric, row.Commits, row.Additions, row.Deletions)
			}
			rc, ok := acc.repos[row.RepoID]
			if !ok {
				rc = &RepoContribution{RepoID: row.RepoID, RepoName: row.RepoName}
				acc.repos[row.RepoID] = rc
			}
			rc.Commits += row.Commits
			rc.Additions += row.Additions
			rc.Deletions += row.Deletions
		}
	}

	searchLower := strings.ToLower(strings.TrimSpace(q.SearchAuthor))
	list := make([]ContributorSummary, 0, len(contribs))
	sharedMaxY := 0
	for _, acc := range contribs {
		if searchLower != "" &&
			!strings.Contains(strings.ToLower(acc.summary.DisplayName), searchLower) &&
			!strings.Contains(strings.ToLower(acc.summary.PrimaryEmail), searchLower) {
			continue
		}
		for _, v := range acc.summary.Series {
			if v > sharedMaxY {
				sharedMaxY = v
			}
		}
		rb := make([]RepoContribution, 0, len(acc.repos))
		for _, rc := range acc.repos {
			rb = append(rb, *rc)
		}
		sortRepoBreakdown(rb)
		acc.summary.RepoBreakdown = rb
		list = append(list, acc.summary)
	}
	sort.Slice(list, func(i, j int) bool {
		vi := metricValue(q.Metric, list[i])
		vj := metricValue(q.Metric, list[j])
		if vi != vj {
			return vi > vj
		}
		if list[i].Commits != list[j].Commits {
			return list[i].Commits > list[j].Commits
		}
		if list[i].Additions != list[j].Additions {
			return list[i].Additions > list[j].Additions
		}
		if list[i].Deletions != list[j].Deletions {
			return list[i].Deletions > list[j].Deletions
		}
		di := strings.ToLower(list[i].DisplayName)
		dj := strings.ToLower(list[j].DisplayName)
		if di != dj {
			return di < dj
		}
		return list[i].Key < list[j].Key
	})
	for i := range list {
		list[i].Rank = i + 1
	}
	return DashboardResponse{
		ResolvedGranularity: gran,
		MinTimestamp:        minTS,
		MaxTimestamp:        maxTS,
		WindowStart:         winStart,
		WindowEnd:           winEnd,
		TotalCommits:        totalCommits,
		TotalAdditions:      totalAdd,
		TotalDeletions:      totalDel,
		FullTimeline:        fullTimeline,
		WindowBuckets:       winBuckets,
		SharedMaxY:          sharedMaxY,
		Contributors:        list,
		NoiseImpact:         noiseImpact,
		BusFactorSeries:     computeBusFactorSeries(winBuckets, list, 4),
	}, nil
}
