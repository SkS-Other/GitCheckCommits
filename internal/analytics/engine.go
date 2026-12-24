package analytics

import (
	"context"
	"encoding/json"
	"math"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/krl76/GitCheckCommits/internal/filter"
	"github.com/krl76/GitCheckCommits/internal/identity"
	"github.com/krl76/GitCheckCommits/internal/store"
)

type Engine struct {
	store          *store.Store
	dashboardGroup singleflight.Group
	detailGroup    singleflight.Group
	cacheMu        sync.Mutex
	dashboardCache map[string]DashboardResponse
	cacheOrder     []string
}

const dashboardCacheSize = 24

func (e *Engine) cacheGet(key string) (DashboardResponse, bool) {
	e.cacheMu.Lock()
	defer e.cacheMu.Unlock()
	cached, ok := e.dashboardCache[key]
	if !ok {
		return DashboardResponse{}, false
	}
	for i, k := range e.cacheOrder {
		if k == key {
			e.cacheOrder = append(e.cacheOrder[:i], e.cacheOrder[i+1:]...)
			break
		}
	}
	e.cacheOrder = append(e.cacheOrder, key)
	return cached, true
}

func (e *Engine) cachePut(key string, value DashboardResponse) {
	e.cacheMu.Lock()
	defer e.cacheMu.Unlock()
	if e.dashboardCache == nil {
		e.dashboardCache = make(map[string]DashboardResponse)
	}
	if _, exists := e.dashboardCache[key]; !exists && len(e.dashboardCache) >= dashboardCacheSize && len(e.cacheOrder) > 0 {
		oldest := e.cacheOrder[0]
		e.cacheOrder = e.cacheOrder[1:]
		delete(e.dashboardCache, oldest)
	}
	e.dashboardCache[key] = value
	e.cacheOrder = append(e.cacheOrder, key)
}

func (e *Engine) InvalidateCache() {
	e.cacheMu.Lock()
	e.dashboardCache = nil
	e.cacheOrder = nil
	e.cacheMu.Unlock()
}

func NewEngine(st *store.Store) *Engine {
	return &Engine{store: st}
}

func (e *Engine) GetDashboard(ctx context.Context, q AnalyticsQuery) (DashboardResponse, error) {
	q = normalizeQuery(q)
	key, err := json.Marshal(q)
	if err != nil {
		return e.getDashboard(ctx, q)
	}
	cacheKey := string(key)
	if cached, ok := e.cacheGet(cacheKey); ok {
		return cached, nil
	}
	v, err, _ := e.dashboardGroup.Do(cacheKey, func() (any, error) {
		return e.getDashboard(ctx, q)
	})
	if err != nil {
		return DashboardResponse{}, err
	}
	result := v.(DashboardResponse)
	e.cachePut(cacheKey, result)
	return result, nil
}

func (e *Engine) getDashboard(ctx context.Context, q AnalyticsQuery) (DashboardResponse, error) {
	if len(q.RepoIDs) == 0 {
		return DashboardResponse{
			ResolvedGranularity: "week",
			FullTimeline:        []TimeBucket{},
			WindowBuckets:       []TimeBucket{},
			Contributors:        []ContributorSummary{},
			BusFactorSeries:     []BusFactorPoint{},
		}, nil
	}
	groups, err := e.store.ListAliasGroups(ctx)
	if err != nil {
		return DashboardResponse{}, err
	}
	noiseRules, err := e.store.ListNoiseRules(ctx)
	if err != nil {
		return DashboardResponse{}, err
	}
	resolver := identity.NewResolver(groups)
	var matcher *filter.Matcher
	activeRules := 0
	for _, r := range noiseRules {
		if r.Enabled {
			activeRules++
		}
	}
	if q.NoiseFilterEnabled {
		matcher = filter.NewMatcher(noiseRules)
	}
	return e.getDashboardWithSQL(ctx, q, resolver, matcher, activeRules)
}

func computeBusFactorSeries(buckets []TimeBucket, contributors []ContributorSummary, rolling int) []BusFactorPoint {
	if rolling < 1 {
		rolling = 1
	}
	points := make([]BusFactorPoint, 0, len(buckets))
	for i := range buckets {
		start := i - rolling + 1
		if start < 0 {
			start = 0
		}
		totals := make([]int, 0, len(contributors))
		total := 0
		for _, c := range contributors {
			sum := 0
			for k := start; k <= i && k < len(c.Series); k++ {
				sum += c.Series[k]
			}
			if sum > 0 {
				totals = append(totals, sum)
				total += sum
			}
		}
		if total == 0 {
			continue
		}
		sort.Sort(sort.Reverse(sort.IntSlice(totals)))
		cumulative := 0
		count := 0
		for _, v := range totals {
			cumulative += v
			count++
			if cumulative*2 >= total {
				break
			}
		}
		points = append(points, BusFactorPoint{
			Timestamp: buckets[i].Timestamp,
			BusFactor: count,
			TopShare:  int(math.Round(float64(totals[0]) * 100 / float64(total))),
		})
	}
	return points
}

func (e *Engine) GetContributorDetail(ctx context.Context, q ContributorDetailQuery) (ContributorDetailResponse, error) {
	q.AnalyticsQuery = normalizeQuery(q.AnalyticsQuery)
	key, err := json.Marshal(q)
	if err != nil {
		return e.getContributorDetail(ctx, q)
	}
	v, err, _ := e.detailGroup.Do(string(key), func() (any, error) {
		return e.getContributorDetail(ctx, q)
	})
	if err != nil {
		return ContributorDetailResponse{}, err
	}
	return v.(ContributorDetailResponse), nil
}

func (e *Engine) getContributorDetail(ctx context.Context, q ContributorDetailQuery) (ContributorDetailResponse, error) {
	commits, err := e.store.QueryCommitsWithFiles(ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FromUnix, q.ToUnix, q.FirstParent)
	if err != nil {
		return ContributorDetailResponse{}, err
	}
	applyTimezoneMode(commits, q.TimezoneMode)
	groups, err := e.store.ListAliasGroups(ctx)
	if err != nil {
		return ContributorDetailResponse{}, err
	}
	noiseRules, err := e.store.ListNoiseRules(ctx)
	if err != nil {
		return ContributorDetailResponse{}, err
	}
	resolver := identity.NewResolver(groups)
	var matcher *filter.Matcher
	if q.NoiseFilterEnabled {
		matcher = filter.NewMatcher(noiseRules)
	}

	searchLower := strings.ToLower(strings.TrimSpace(q.SearchText))
	summary := ContributorSummary{
		AvatarCandidates: []string{},
		Series:           []int{},
		RepoBreakdown:    []RepoContribution{},
	}
	repos := make(map[int64]*RepoContribution)
	dirStats := make(map[string]*PathStat)
	fileStats := make(map[string]*PathStat)
	langStats := make(map[string]*LanguageStat)
	commitDetails := make([]CommitDetail, 0)

	totalLangLines := 0

	for _, c := range commits {
		author := resolver.Resolve(c.AuthorEmailNorm, c.AuthorName)
		if author.Key != q.AuthorKey {
			continue
		}
		add, del, _, _, _, skip := evaluateCommitFiles(c.Files, matcher, q.HideNoiseOnlyCommits)
		if skip {
			continue
		}
		if summary.Key == "" {
			summary = ContributorSummary{
				Key:              author.Key,
				GroupID:          author.GroupID,
				DisplayName:      author.DisplayName,
				PrimaryEmail:     author.PrimaryEmail,
				AvatarColor:      author.AvatarColor,
				AvatarCandidates: author.AvatarCandidates,
				Series:           []int{},
				RepoBreakdown:    []RepoContribution{},
			}
		}
		summary.Commits++
		summary.Additions += add
		summary.Deletions += del

		rc, ok := repos[c.RepoID]
		if !ok {
			rc = &RepoContribution{RepoID: c.RepoID, RepoName: c.RepoName}
			repos[c.RepoID] = rc
		}
		rc.Commits++
		rc.Additions += add
		rc.Deletions += del

		seenDirs := make(map[string]bool)
		seenLangs := make(map[string]bool)
		fDetails := make([]CommitFileDetail, 0, len(c.Files))
		for _, f := range c.Files {
			noisy := matcher != nil && matcher.IsNoisy(f.FilePath)
			fDetails = append(fDetails, CommitFileDetail{
				FilePath:  f.FilePath,
				Extension: f.Extension,
				Additions: f.Additions,
				Deletions: f.Deletions,
				IsBinary:  f.IsBinary,
				IsNoisy:   noisy,
			})
			if noisy {
				continue
			}

			fs, ok := fileStats[f.FilePath]
			if !ok {
				fs = &PathStat{Path: f.FilePath}
				fileStats[f.FilePath] = fs
			}
			fs.Commits++
			fs.Additions += f.Additions
			fs.Deletions += f.Deletions

			dirKey := topDirectory(f.FilePath)
			ds, ok := dirStats[dirKey]
			if !ok {
				ds = &PathStat{Path: dirKey}
				dirStats[dirKey] = ds
			}
			if !seenDirs[dirKey] {
				ds.Commits++
				seenDirs[dirKey] = true
			}
			ds.Additions += f.Additions
			ds.Deletions += f.Deletions

			ls, ok := langStats[f.Extension]
			if !ok {
				ls = &LanguageStat{Extension: f.Extension, Language: ExtensionToLanguage(f.Extension)}
				langStats[f.Extension] = ls
			}
			if !seenLangs[f.Extension] {
				ls.Commits++
				seenLangs[f.Extension] = true
			}
			ls.Additions += f.Additions
			ls.Deletions += f.Deletions
			totalLangLines += f.Additions + f.Deletions
		}

		if searchLower == "" || strings.Contains(strings.ToLower(c.Subject), searchLower) || strings.Contains(strings.ToLower(c.SHA), searchLower) {
			short := c.SHA
			if len(short) > 7 {
				short = short[:7]
			}
			commitDetails = append(commitDetails, CommitDetail{
				RepoID:     c.RepoID,
				RepoName:   c.RepoName,
				SHA:        c.SHA,
				ShortSHA:   short,
				AuthoredAt: c.AuthoredAt,
				Subject:    c.Subject,
				IsMerge:    c.IsMerge,
				Additions:  add,
				Deletions:  del,
				Files:      fDetails,
			})
		}
	}

	// Reverse commits so newest appears first
	for i, j := 0, len(commitDetails)-1; i < j; i, j = i+1, j-1 {
		commitDetails[i], commitDetails[j] = commitDetails[j], commitDetails[i]
	}

	summary.RepoBreakdown = make([]RepoContribution, 0, len(repos))
	for _, rc := range repos {
		summary.RepoBreakdown = append(summary.RepoBreakdown, *rc)
	}
	sortRepoBreakdown(summary.RepoBreakdown)

	topDirs := mapToSortedPathStats(dirStats, 25)
	topFiles := mapToSortedPathStats(fileStats, 40)

	langs := make([]LanguageStat, 0, len(langStats))
	for _, ls := range langStats {
		if totalLangLines > 0 {
			ls.Percentage = math.Round(float64(ls.Additions+ls.Deletions)*1000/float64(totalLangLines)) / 10
		}
		langs = append(langs, *ls)
	}
	sort.Slice(langs, func(i, j int) bool {
		li := langs[i].Additions + langs[i].Deletions
		lj := langs[j].Additions + langs[j].Deletions
		if li != lj {
			return li > lj
		}
		if langs[i].Commits != langs[j].Commits {
			return langs[i].Commits > langs[j].Commits
		}
		if langs[i].Additions != langs[j].Additions {
			return langs[i].Additions > langs[j].Additions
		}
		ei := strings.ToLower(langs[i].Extension)
		ej := strings.ToLower(langs[j].Extension)
		if ei != ej {
			return ei < ej
		}
		return langs[i].Extension < langs[j].Extension
	})

	return ContributorDetailResponse{
		Summary:        summary,
		Commits:        commitDetails,
		TopDirectories: topDirs,
		TopFiles:       topFiles,
		Languages:      langs,
	}, nil
}

// ListCommitDetails returns all matching commits across selected repos in a single store pass.
func (e *Engine) ListCommitDetails(ctx context.Context, q AnalyticsQuery) ([]CommitDetail, error) {
	q = normalizeQuery(q)
	commits, err := e.store.QueryCommitsWithFiles(ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FromUnix, q.ToUnix, q.FirstParent)
	if err != nil {
		return nil, err
	}
	applyTimezoneMode(commits, q.TimezoneMode)
	groups, err := e.store.ListAliasGroups(ctx)
	if err != nil {
		return nil, err
	}
	noiseRules, err := e.store.ListNoiseRules(ctx)
	if err != nil {
		return nil, err
	}
	resolver := identity.NewResolver(groups)
	var matcher *filter.Matcher
	if q.NoiseFilterEnabled {
		matcher = filter.NewMatcher(noiseRules)
	}
	searchLower := strings.ToLower(strings.TrimSpace(q.SearchAuthor))
	details := make([]CommitDetail, 0, len(commits))
	for _, c := range commits {
		emailNorm := strings.ToLower(strings.TrimSpace(c.AuthorEmailNorm))
		if emailNorm == "" {
			emailNorm = strings.ToLower(strings.TrimSpace(c.AuthorEmail))
		}
		author := resolver.Resolve(emailNorm, c.AuthorName)
		if searchLower != "" &&
			!strings.Contains(strings.ToLower(author.DisplayName), searchLower) &&
			!strings.Contains(strings.ToLower(author.PrimaryEmail), searchLower) {
			continue
		}
		add, del, _, _, _, skip := evaluateCommitFiles(c.Files, matcher, q.HideNoiseOnlyCommits)
		if skip {
			continue
		}
		fDetails := make([]CommitFileDetail, 0, len(c.Files))
		for _, f := range c.Files {
			fDetails = append(fDetails, CommitFileDetail{
				FilePath:  f.FilePath,
				Extension: f.Extension,
				Additions: f.Additions,
				Deletions: f.Deletions,
				IsBinary:  f.IsBinary,
				IsNoisy:   matcher != nil && matcher.IsNoisy(f.FilePath),
			})
		}
		short := c.SHA
		if len(short) > 7 {
			short = short[:7]
		}
		details = append(details, CommitDetail{
			RepoID:     c.RepoID,
			RepoName:   c.RepoName,
			SHA:        c.SHA,
			ShortSHA:   short,
			AuthoredAt: c.AuthoredAt,
			Subject:    c.Subject,
			IsMerge:    c.IsMerge,
			Additions:  add,
			Deletions:  del,
			Files:      fDetails,
		})
	}
	for i, j := 0, len(details)-1; i < j; i, j = i+1, j-1 {
		details[i], details[j] = details[j], details[i]
	}
	return details, nil
}

func evaluateCommitFiles(files []store.CommitFileRecord, matcher *filter.Matcher, hideNoiseOnly bool) (add, del, exFiles, exAdd, exDel int, skip bool) {
	if len(files) == 0 {
		return 0, 0, 0, 0, 0, false
	}
	cleanFiles := 0
	for _, f := range files {
		if matcher != nil && matcher.IsNoisy(f.FilePath) {
			exFiles++
			exAdd += f.Additions
			exDel += f.Deletions
			continue
		}
		cleanFiles++
		add += f.Additions
		del += f.Deletions
	}
	if hideNoiseOnly && cleanFiles == 0 {
		return 0, 0, exFiles, exAdd, exDel, true
	}
	return add, del, exFiles, exAdd, exDel, false
}

func normalizeQuery(q AnalyticsQuery) AnalyticsQuery {
	if q.BranchMode == "" {
		q.BranchMode = "default"
	}
	if q.Metric == "" {
		q.Metric = "commits"
	}
	if q.Granularity == "" {
		q.Granularity = "auto"
	}
	if q.TimezoneMode != "author" {
		q.TimezoneMode = "utc"
	}
	return q
}

func applyTimezoneMode(commits []store.CommitRecord, mode string) {
	if mode != "author" {
		return
	}
	for i := range commits {
		commits[i].AuthoredAt += int64(commits[i].AuthorOffsetMin) * 60
	}
	sort.SliceStable(commits, func(i, j int) bool { return commits[i].AuthoredAt < commits[j].AuthoredAt })
}

func resolveGranularity(g string, start, end int64) string {
	if g == "day" || g == "week" || g == "month" {
		return g
	}
	if end-start < 60*86400 {
		return "day"
	}
	return "week"
}

func bucketFloor(unixTS int64, gran string) int64 {
	t := time.Unix(unixTS, 0).UTC()
	switch gran {
	case "day":
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix()
	case "month":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC).Unix()
	default: // Sunday-start week (matches GitHub Contributors)
		d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return d.AddDate(0, 0, -int(d.Weekday())).Unix()
	}
}

func nextBucket(ts int64, gran string) int64 {
	t := time.Unix(ts, 0).UTC()
	switch gran {
	case "day":
		return t.AddDate(0, 0, 1).Unix()
	case "month":
		return t.AddDate(0, 1, 0).Unix()
	default:
		return t.AddDate(0, 0, 7).Unix()
	}
}

func buildBucketKeys(startTS, endTS int64, gran string) []int64 {
	first := bucketFloor(startTS, gran)
	last := bucketFloor(endTS, gran)
	keys := make([]int64, 0)
	for cur := first; cur <= last; cur = nextBucket(cur, gran) {
		keys = append(keys, cur)
	}
	return keys
}

func metricDelta(metric string, commits, add, del int) int {
	switch metric {
	case "additions":
		return add
	case "deletions":
		return del
	default:
		return commits
	}
}

func metricValue(metric string, c ContributorSummary) int {
	return metricDelta(metric, c.Commits, c.Additions, c.Deletions)
}

func topDirectory(filePath string) string {
	d := path.Dir(strings.ReplaceAll(filePath, "\\", "/"))
	if d == "." || d == "" {
		return "(root)"
	}
	parts := strings.Split(d, "/")
	if len(parts) > 2 {
		return parts[0] + "/" + parts[1]
	}
	return d
}

func sortRepoBreakdown(rb []RepoContribution) {
	sort.Slice(rb, func(i, j int) bool {
		if rb[i].Commits != rb[j].Commits {
			return rb[i].Commits > rb[j].Commits
		}
		if rb[i].Additions != rb[j].Additions {
			return rb[i].Additions > rb[j].Additions
		}
		if rb[i].Deletions != rb[j].Deletions {
			return rb[i].Deletions > rb[j].Deletions
		}
		ni := strings.ToLower(rb[i].RepoName)
		nj := strings.ToLower(rb[j].RepoName)
		if ni != nj {
			return ni < nj
		}
		if rb[i].RepoName != rb[j].RepoName {
			return rb[i].RepoName < rb[j].RepoName
		}
		return rb[i].RepoID < rb[j].RepoID
	})
}

func mapToSortedPathStats(m map[string]*PathStat, limit int) []PathStat {
	out := make([]PathStat, 0, len(m))
	for _, v := range m {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		li := out[i].Additions + out[i].Deletions
		lj := out[j].Additions + out[j].Deletions
		if li != lj {
			return li > lj
		}
		if out[i].Commits != out[j].Commits {
			return out[i].Commits > out[j].Commits
		}
		if out[i].Additions != out[j].Additions {
			return out[i].Additions > out[j].Additions
		}
		return out[i].Path < out[j].Path
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

var languageByExtension = map[string]string{
	".go": "Go", ".mod": "Go Module", ".sum": "Go Module",
	".ts": "TypeScript", ".tsx": "TypeScript", ".mts": "TypeScript", ".cts": "TypeScript",
	".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".py": "Python", ".pyi": "Python", ".pyw": "Python",
	".rs": "Rust", ".cs": "C#", ".csx": "C#", ".java": "Java", ".kt": "Kotlin", ".kts": "Kotlin",
	".swift": "Swift", ".m": "Objective-C", ".mm": "Objective-C++",
	".c": "C", ".h": "C/C++ Header",
	".cpp": "C++", ".cc": "C++", ".cxx": "C++", ".c++": "C++",
	".hpp": "C++", ".hh": "C++", ".hxx": "C++", ".h++": "C++",
	".rb": "Ruby", ".erb": "Ruby", ".rake": "Ruby", ".gemspec": "Ruby",
	".php": "PHP", ".phtml": "PHP",
	".vue": "Vue", ".svelte": "Svelte", ".astro": "Astro",
	".dart": "Dart", ".ex": "Elixir", ".exs": "Elixir", ".erl": "Erlang", ".hrl": "Erlang",
	".scala": "Scala", ".sc": "Scala", ".clj": "Clojure", ".cljs": "Clojure", ".cljc": "Clojure", ".edn": "Clojure",
	".hs": "Haskell", ".lhs": "Haskell", ".lua": "Lua",
	".r": "R", ".rmd": "R", ".jl": "Julia", ".zig": "Zig", ".nim": "Nim", ".nims": "Nim",
	".pl": "Perl", ".pm": "Perl", ".t": "Perl",
	".groovy": "Groovy", ".gradle": "Gradle",
	".fs": "F#", ".fsx": "F#", ".fsi": "F#", ".ml": "OCaml", ".mli": "OCaml",
	".re": "Reason", ".rei": "Reason", ".cr": "Crystal", ".elm": "Elm", ".purs": "PureScript",
	".sol": "Solidity", ".move": "Move", ".hx": "Haxe", ".pas": "Pascal", ".pp": "Pascal", ".dpr": "Pascal",
	".d": "D", ".adb": "Ada", ".ads": "Ada",
	".f": "Fortran", ".f90": "Fortran", ".f95": "Fortran", ".f03": "Fortran", ".for": "Fortran",
	".cob": "COBOL", ".cbl": "COBOL",
	".scm": "Scheme", ".ss": "Scheme", ".rkt": "Racket", ".lisp": "Lisp", ".lsp": "Lisp", ".el": "Emacs Lisp",
	".coffee": "CoffeeScript", ".ls": "LiveScript", ".as": "ActionScript",
	".cfm": "ColdFusion", ".cfc": "ColdFusion", ".ahk": "AutoHotkey", ".au3": "AutoIt",
	".vbs": "VBScript", ".bat": "Batch", ".cmd": "Batch",
	".proto": "Protobuf", ".thrift": "Thrift", ".graphql": "GraphQL", ".gql": "GraphQL",
	".prisma": "Prisma", ".sql": "SQL",
	".html": "HTML", ".htm": "HTML", ".xhtml": "HTML",
	".css": "CSS", ".scss": "SCSS", ".sass": "Sass", ".less": "Less", ".styl": "Stylus", ".pcss": "CSS",
	".ejs": "EJS", ".hbs": "Handlebars", ".handlebars": "Handlebars", ".mustache": "Mustache",
	".twig": "Twig", ".liquid": "Liquid", ".jinja": "Jinja", ".j2": "Jinja", ".njk": "Nunjucks",
	".pug": "Pug", ".jade": "Pug", ".slint": "Slint", ".qml": "QML",
	".json": "JSON", ".jsonc": "JSON", ".json5": "JSON5", ".geojson": "GeoJSON",
	".yaml": "YAML", ".yml": "YAML", ".toml": "TOML", ".ini": "INI", ".cfg": "INI", ".conf": "Config",
	".properties": "Properties", ".xml": "XML", ".xsd": "XML", ".xsl": "XSLT", ".xslt": "XSLT",
	".plist": "Property List", ".csproj": "XML", ".vbproj": "XML", ".fsproj": "XML",
	".md": "Markdown", ".mdx": "MDX", ".markdown": "Markdown", ".rst": "reStructuredText",
	".tex": "TeX", ".bib": "BibTeX", ".adoc": "AsciiDoc", ".org": "Org",
	".sh": "Shell", ".bash": "Shell", ".zsh": "Shell", ".fish": "Shell", ".ksh": "Shell",
	".ps1": "PowerShell", ".psm1": "PowerShell", ".psd1": "PowerShell",
	".tf": "Terraform", ".tfvars": "Terraform", ".hcl": "HCL", ".nix": "Nix",
	".bicep": "Bicep", ".sls": "SaltStack", ".cmake": "CMake", ".bzl": "Starlark", ".star": "Starlark",
	".dockerignore": "Docker", ".env": ".ENV", ".editorconfig": "EditorConfig",
	".gitignore": "Git", ".gitattributes": "Git", ".gitmodules": "Git",
	".npmrc": "Config", ".yarnrc": "Config", ".babelrc": "Babel", ".eslintrc": "ESLint", ".prettierrc": "Prettier",
	".vim": "Vimscript", ".vimrc": "Vimscript",
	".s": "Assembly", ".asm": "Assembly", ".nasm": "Assembly",
	".cu": "CUDA", ".cuh": "CUDA",
	".glsl": "GLSL", ".vert": "GLSL", ".frag": "GLSL", ".geom": "GLSL", ".comp": "GLSL",
	".wat": "WebAssembly", ".wast": "WebAssembly",
	".v": "Verilog", ".sv": "SystemVerilog", ".vh": "Verilog", ".svh": "SystemVerilog",
	".vhd": "VHDL", ".vhdl": "VHDL",
	".ipynb": "Jupyter Notebook",
	".csv":   "CSV", ".tsv": "TSV", ".diff": "Diff", ".patch": "Diff",
	".txt": "Text", ".text": "Text", ".log": "Log", ".lock": "Lockfile",
	"(none)": "No extension",
}

func ExtensionToLanguage(ext string) string {
	key := strings.ToLower(strings.TrimSpace(ext))
	if lang, ok := languageByExtension[key]; ok {
		return lang
	}
	return strings.TrimPrefix(strings.ToUpper(key), ".")
}
