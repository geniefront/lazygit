package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReviewSummartNumstat(t *testing.T) {
	files, err := parseReviewNumstat("3\t2\tREADME.md\x00-\t-\tlogo.bin\x000\t0\t\x00old title.md\x00new title.md\x00")
	assert.NoError(t, err)
	assert.Equal(t, []reviewFile{
		{path: "README.md", insertions: 3, deletions: 2},
		{path: "logo.bin", binary: true},
		{path: "new title.md", oldPath: "old title.md"},
	}, files)
	summary := formatReviewSummary("Publish notes (12345678)", files)
	assert.Contains(t, summary, "3 file(s), +3 / -2")
	assert.Contains(t, summary, "logo.bin\" (binary)")
	assert.Contains(t, summary, "old title.md\" → \"new title.md\"")
}

func TestReviewRangeRequiresContiguousFirstParents(t *testing.T) {
	assert.True(t, matchesReviewRange([]string{"new", "middle", "old"}, "new\nmiddle\nold\n"))
	assert.False(t, matchesReviewRange([]string{"new", "side", "old"}, "new\nmiddle\nold\n"))
	assert.False(t, matchesReviewRange([]string{"new", "old"}, "new\nmiddle\nold\n"))
}

func TestReviewSummaryRejectsIncompletePathPair(t *testing.T) {
	_, err := parseReviewNumstat("0\t0\t\x00previous.md\x00")
	assert.Error(t, err)
}
