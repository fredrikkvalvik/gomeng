package docs_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	code    = regexp.MustCompile("(?ms)^ *```.*?^ *```$|`[^`\n]*`")
	link    = regexp.MustCompile(`\]\(([^)\s#:]*)#?([^)\s:]*)\)`)
	dropped = regexp.MustCompile(`[^\p{L}\p{N}_ \n#-]`) // What GitHub leaves out of an anchor.
)

// Plans are history, so their links may be broken.
func TestLinksLeadSomewhere(t *testing.T) {
	files, err := exec.Command("git", "ls-files", "*.md", "../*.md", ":!plans").Output()
	require.NoError(t, err)
	for path := range strings.FieldsSeq(string(files)) {
		text, err := os.ReadFile(path)
		require.NoError(t, err)
		for _, found := range link.FindAllStringSubmatch(code.ReplaceAllString(string(text), ""), -1) {
			target := filepath.Join(filepath.Dir(path), found[1])
			if found[1] == "" {
				target = path
			}
			_, err := os.Stat(target)
			assert.NoError(t, err, path)
			page, _ := os.ReadFile(target)
			headings := strings.ReplaceAll(dropped.ReplaceAllString(strings.ToLower(string(page)), ""), " ", "-")
			assert.True(t, found[2] == "" || strings.Contains(headings, "#-"+found[2]+"\n"), "%s: %s", path, found[0])
		}
	}
}
