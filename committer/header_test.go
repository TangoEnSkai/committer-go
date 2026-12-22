package committer_test

import (
	"os"
	"strings"
	"testing"

	"github.com/TangoEnSkai/committer-go/committer"
)

func TestExtraTypePassesEveryValidator(t *testing.T) {
	cfg := committer.DefaultConfig()
	cfg.Types.Extra = []string{"wip", "a.b"}

	const msg = committer.Message("wip: try the new parser")
	if errMsg, ok := committer.ValidateMessage(msg, cfg); !ok {
		t.Errorf("ValidateMessage() rejected a configured type: %s", errMsg)
	}
	if r := committer.ValidateMessageStructured(msg, cfg); !r.Valid {
		t.Errorf("ValidateMessageStructured() errors = %v", r.Errors)
	}
	if errs, ok := committer.ValidateFullMessage(msg, cfg); !ok {
		t.Errorf("ValidateFullMessage() errors = %v", errs)
	}
	if got := committer.Suggest(msg, cfg); len(got) != 0 {
		t.Errorf("Suggest() = %v, want none for a valid message", got)
	}
	if _, ok := committer.PatternMatchWithConfig("axb: not the same type", cfg); ok {
		t.Error("extra types must be matched literally, not as a regular expression")
	}
	if _, ok := committer.ValidateMessage(msg, committer.DefaultConfig()); ok {
		t.Error("wip must stay invalid without configuration")
	}
}

func TestLengthCountsCharacters(t *testing.T) {
	msg := committer.Message("feat: " + strings.Repeat("가", 54)) // 60 characters, 168 bytes
	if errMsg, ok := committer.CheckLength(msg); !ok {
		t.Errorf("CheckLength() rejected 60 characters: %s", errMsg)
	}
	if _, ok := committer.CheckLength(msg + "나"); ok {
		t.Error("CheckLength() accepted 61 characters")
	}
}

func TestBangInDescriptionIsNotBreaking(t *testing.T) {
	if errs, ok := committer.ValidateFullMessage("fix: greet with hello!", committer.DefaultConfig()); !ok {
		t.Errorf("ValidateFullMessage() errors = %v", errs)
	}
}

func TestBodyLineLengthCanBeDisabled(t *testing.T) {
	long := committer.Message("feat: add login page\n\n" + strings.Repeat("x", 80))

	for name, tc := range map[string]struct {
		files map[string]string
		want  bool
	}{
		"unset keeps the default": {map[string]string{".committer.yaml": "length:\n  max: 60\n"}, false},
		"zero disables":           {map[string]string{".committer.yaml": "body:\n  max_line_length: 0\n"}, true},
		"zero is inherited": {map[string]string{
			".committer.yaml": "extends: base.yaml\n",
			"base.yaml":       "body:\n  max_line_length: 0\n",
		}, true},
		"local value wins over inherited zero": {map[string]string{
			".committer.yaml": "extends: base.yaml\nbody:\n  max_line_length: 72\n",
			"base.yaml":       "body:\n  max_line_length: 0\n",
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			for file, content := range tc.files {
				if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := committer.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			if errs, ok := committer.ValidateFullMessage(long, cfg); ok != tc.want {
				t.Errorf("valid = %v, want %v; errors: %v", ok, tc.want, errs)
			}
		})
	}
}

func TestIsGitGenerated(t *testing.T) {
	for msg, want := range map[committer.Message]bool{
		"Merge branch 'main' into feat/x":     true,
		"Merge pull request #1 from a/b":      true,
		"Revert \"feat: add login page\"":     true,
		"Reapply \"feat: add login page\"":    true,
		"fixup! feat: add login page":         true,
		"squash! feat: add login page":        true,
		"amend! feat: add login page":         true,
		"revert: undo login change":           false,
		"feat: Merge two lists into one list": false,
		"Merged the thing":                    false,
	} {
		if got := committer.IsGitGenerated(msg); got != want {
			t.Errorf("IsGitGenerated(%q) = %v, want %v", msg, got, want)
		}
	}
}
