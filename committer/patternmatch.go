package committer

import (
	"fmt"
	"regexp"
	"strings"
)

// PatternMatch checks the header m against the Conventional Commits pattern
// using the built-in commit types only.
func PatternMatch(m Message) (errMsg string, ok bool) {
	return PatternMatchWithConfig(m, DefaultConfig())
}

// PatternMatchWithConfig checks the header m against the Conventional Commits
// pattern. Types from cfg.Types.Extra are accepted next to the built-in ones.
// On failure the returned message contains the rule the header has to follow.
func PatternMatchWithConfig(m Message, cfg Config) (errMsg string, ok bool) {
	p := getPattern(cfg.Types.Extra)

	matched, err := regexp.MatchString(p, string(m))
	if err != nil {
		return fmt.Errorf("error whilst checking commit message %v: %w", m, err).Error(), false
	}

	if !matched {
		return fmt.Sprintf("invalid commit message. \n\tmust follow this rule: %v\n\t\t", p), false
	}

	return "", true
}

// getPattern returns a regular expression of conventional commit message.
// The type alternation is built from validTypes and the configured extra types,
// so there is one place to add or remove a type.
// The description is free text, as in the Conventional Commits specification.
func getPattern(extraTypes []string) string {
	types := ValidTypesList()
	for _, t := range extraTypes {
		types = append(types, regexp.QuoteMeta(t))
	}
	return `^(` + strings.Join(types, "|") + `)(\([a-zA-Z0-9 _\-]+\))?!?: \S.*$`
}
