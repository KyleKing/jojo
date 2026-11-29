package logview

import (
	"strings"

	"github.com/kyleking/jojo/internal/jj"
)

// elidedGlyph is how jj's graph marks ancestors the revset left out.
const elidedGlyph = "~"

// Compact reports whether the log hides the rows that carry no revision.
func (m Model) Compact() bool { return m.compact }

// SetCompact shows or hides the graph's connector rows, keeping the cursor on its revision.
func (m *Model) SetCompact(on bool) {
	held := m.Selected()
	m.compact = on
	m.rows = visibleRows(m.source, on)
	m.cursor = 0

	for i, row := range m.rows {
		if held != nil && row.Revision != nil && row.Revision.CommitID == held.CommitID &&
			row.Revision.ChangeID == held.ChangeID {
			m.cursor = i

			break
		}
	}

	m.snapToRevision(1)
	m.recomputeMatches()
	m.scrollIntoView()
}

// visibleRows is source, or in compact only its revisions, each one jj drew elided ancestors under
// ending its graph on "~" so the gap in history stays marked.
func visibleRows(source []jj.LogRow, compact bool) []jj.LogRow {
	if !compact {
		return source
	}

	rows := make([]jj.LogRow, 0, len(source))

	for _, row := range source {
		switch {
		case row.Revision != nil:
			rows = append(rows, row)
		case len(rows) > 0 && strings.Contains(row.Graph.Graph, elidedGlyph):
			rows[len(rows)-1] = markElided(rows[len(rows)-1])
		}
	}

	return rows
}

func markElided(row jj.LogRow) jj.LogRow {
	rev := *row.Revision
	if graph := strings.TrimRight(rev.Graph, " "); !strings.HasSuffix(graph, elidedGlyph) {
		rev.Graph = graph + " " + elidedGlyph
	}

	return jj.LogRow{Revision: &rev}
}
