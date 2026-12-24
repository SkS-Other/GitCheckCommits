package conventional

import (
	"regexp"
	"strings"
)

type Commit struct {
	Type        string
	Scope       string
	Breaking    bool
	Description string
}

var headerPattern = regexp.MustCompile(`^([a-z][a-z0-9-]*)(?:\(([a-z0-9._/-]+)\))?(!)?: ([^ ].*)$`)

func Parse(subject string) (Commit, bool) {
	trimmed := strings.TrimSpace(subject)
	m := headerPattern.FindStringSubmatch(trimmed)
	if m == nil {
		return Commit{}, false
	}
	return Commit{Type: m[1], Scope: m[2], Breaking: m[3] == "!", Description: m[4]}, true
}
