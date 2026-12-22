package committer

import "strings"

// gitGeneratedPrefixes are the headers git writes by itself for merges,
// reverts and autosquash commits.
var gitGeneratedPrefixes = []string{
	"Merge ",
	"Revert \"",
	"Reapply \"",
	"fixup! ",
	"squash! ",
	"amend! ",
}

// IsGitGenerated reports whether git wrote the header of m, for example
// "Merge branch 'x'". Rejecting those would block git merge and git revert.
func IsGitGenerated(m Message) bool {
	for _, p := range gitGeneratedPrefixes {
		if strings.HasPrefix(string(m), p) {
			return true
		}
	}
	return false
}
