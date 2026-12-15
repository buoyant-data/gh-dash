package issueview

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSortActivitiesOrder(t *testing.T) {
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	newest := RenderedActivity{UpdatedAt: base.Add(2 * time.Hour), RenderedString: "newest"}
	middle := RenderedActivity{UpdatedAt: base.Add(time.Hour), RenderedString: "middle"}
	oldest := RenderedActivity{UpdatedAt: base, RenderedString: "oldest"}

	t.Run("oldest first by default", func(t *testing.T) {
		items := []RenderedActivity{newest, oldest, middle}
		sortActivities(items, false)
		require.Equal(t, []string{"oldest", "middle", "newest"}, renderedStrings(items))
	})

	t.Run("newest first when enabled", func(t *testing.T) {
		items := []RenderedActivity{oldest, newest, middle}
		sortActivities(items, true)
		require.Equal(t, []string{"newest", "middle", "oldest"}, renderedStrings(items))
	})
}

func renderedStrings(items []RenderedActivity) []string {
	out := make([]string, 0, len(items))
	for _, a := range items {
		out = append(out, a.RenderedString)
	}
	return out
}
