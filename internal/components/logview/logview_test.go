package logview_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/kyleking/aragonite/tui/theme"

	"github.com/kyleking/jojo/internal/components/logview"
	"github.com/kyleking/jojo/internal/jj"
	"github.com/kyleking/jojo/internal/tuitest"
	"github.com/kyleking/jojo/internal/ui"
)

// fixture mirrors the shapes scripts/fixture-repo.sh builds: a merge with its
// connectors, a conflict, an immutable ancestor, a bookmark off the head, and
// an elided-revisions line carrying prose in the graph column.
func fixture() []jj.LogRow {
	return []jj.LogRow{
		{
			Revision: &jj.Revision{
				Graph:       "@  ",
				ChangeID:    "wkwyyxvq",
				Empty:       true,
				WorkingCopy: true,
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{
			Revision: &jj.Revision{
				Graph:       "○  ",
				ChangeID:    "rnzxmskv",
				Description: "large refactor across many files",
				Files:       6,
				Added:       240,
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{
			Revision: &jj.Revision{
				Graph:       "│ ○  ",
				ChangeID:    "koopqtrk",
				Description: "merge branch one and branch two",
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{Graph: &jj.GraphLine{Graph: "│ ├─╮"}},
		{
			Revision: &jj.Revision{
				Graph:       "│ │ ○  ",
				ChangeID:    "ryvkrytz",
				Description: "branch two: add branch-two.txt",
				Files:       1,
				Added:       1,
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{Graph: &jj.GraphLine{Graph: "├───╯"}},
		{
			Revision: &jj.Revision{
				Graph:       "○  ",
				ChangeID:    "twnsvwmr",
				Bookmarks:   []string{"main"},
				Description: "add c",
				Files:       1,
				Added:       1,
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{
			Revision: &jj.Revision{
				Graph:       "◆  ",
				ChangeID:    "nptwozlo",
				Bookmarks:   []string{"wip"},
				Description: "add b",
				Files:       1,
				Added:       1,
				Immutable:   true,
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{
			Revision: &jj.Revision{
				Graph:       "│ ×  ",
				ChangeID:    "kyvykpum",
				Description: "edit shared file another way",
				Files:       1,
				Added:       8,
				Removed:     1,
				Conflict:    true,
				AuthorEmail: "fixture@example.com",
				Age:         "2 years ago",
			},
		},
		{Graph: &jj.GraphLine{Graph: "│ ~  (elided revisions)"}},
	}
}

func newModel(rows []jj.LogRow, width, height int) logview.Model {
	m := logview.New(styles())
	m.SetRows(rows)
	m.SetSize(width, height)

	return m
}

func styles() logview.Styles {
	return logview.StylesFrom(ui.New(theme.Macchiato()))
}

func TestCheckedRowIsMarked(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 4)
	m.Update(tuitest.Key("space"))

	frame := tuitest.StripANSI(m.View())
	if !strings.Contains(strings.SplitN(frame, "\n", 2)[0], logview.CheckMark) {
		t.Errorf("checked row is unmarked:\n%s", frame)
	}
}

func TestViewAtWidths(t *testing.T) {
	t.Parallel()

	for _, width := range []int{100, 72, 48} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			t.Parallel()

			m := newModel(fixture(), width, len(fixture()))
			tuitest.AssertGraphGolden(t, tuitest.StripANSI(m.View()))
		})
	}
}

// Compact drops the connector rows, marks the revision above elided history, holds the cursor on
// its revision, and survives the next read.
func TestSetCompact_HidesConnectorRows(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 80, 20)
	m.Focus("twnsvwmr")

	full := tuitest.StripANSI(m.View())

	m.SetCompact(true)
	m.SetRows(fixture())

	got := tuitest.StripANSI(m.View())
	if strings.Contains(got, "├───╯") || !strings.Contains(full, "├───╯") {
		t.Errorf("compact draws:\n%s", got)
	}

	if strings.Contains(got, "elided revisions") {
		t.Errorf("compact keeps the elided line:\n%s", got)
	}

	if rev := m.Selected(); rev == nil || rev.ChangeID != "twnsvwmr" {
		t.Errorf("the cursor moved to %+v", rev)
	}

	m.SetCompact(false)

	if got := tuitest.StripANSI(m.View()); got != full {
		t.Errorf("turning compact off draws:\n%s\nwant:\n%s", got, full)
	}
}

// The unique prefix of a change id is drawn apart from the rest, which dims.
func TestView_LiftsTheUniqueChangeIDPrefix(t *testing.T) {
	t.Parallel()

	styles := logview.StylesFrom(ui.New(theme.Macchiato()))
	m := logview.New(styles)
	m.SetSize(60, 2)
	m.SetRows([]jj.LogRow{
		{Revision: &jj.Revision{Graph: "@  ", ChangeID: "zzzzzzzz"}},
		{Revision: &jj.Revision{Graph: "○  ", ChangeID: "qpvxrstk", UniquePrefixLen: 2}},
	})

	got := m.View()
	want := styles.Change.Render("qp") + styles.ChangeRest.Render("vxrstk")

	if !strings.Contains(got, want) {
		t.Errorf("the row draws %q, want %q in it", got, want)
	}
}

// The cursor steps by revisions, so a connector between two rows is never
// selectable and never a dead keypress.
func TestCursorSkipsGraphOnlyRows(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)

	want := []string{"rnzxmskv", "koopqtrk", "ryvkrytz", "twnsvwmr"}
	for i, id := range want {
		m.Update(tuitest.Key("j"))

		got := m.Selected()
		if got == nil || got.ChangeID != id {
			t.Fatalf("after %d presses selected %v, want %s", i+1, got, id)
		}
	}
}

func TestJumpToWorkingCopyAndCheck(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)

	m.Update(tuitest.Key("G"))
	m.Update(tuitest.Key("space"))
	m.Update(tuitest.Key("@"))

	if got := m.Selected(); got == nil || !got.WorkingCopy {
		t.Fatalf("@ selected %v, want the working copy", got)
	}

	if got := m.Checked(); len(got) != 1 || got[0] != "kyvykpum" {
		t.Errorf("Checked() = %v, want [kyvykpum]", got)
	}
}

func advance(m *logview.Model, presses int) {
	for range presses {
		m.Update(tuitest.Key("j"))
	}
}

func TestSetSearchMatchesEachField(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		pattern string
		want    string
		matches int
	}{
		"change id":   {pattern: "kyvykpum", want: "kyvykpum", matches: 1},
		"description": {pattern: "branch", want: "koopqtrk", matches: 2},
		"bookmark":    {pattern: "wip", want: "nptwozlo", matches: 1},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := newModel(fixture(), 100, 12)

			matches, index := m.SetSearch(tc.pattern)
			if matches != tc.matches || index != 1 {
				t.Fatalf("SetSearch(%q) = %d, %d, want %d, 1", tc.pattern, matches, index, tc.matches)
			}

			if got := m.Selected(); got == nil || got.ChangeID != tc.want {
				t.Errorf("SetSearch(%q) landed on %v, want %s", tc.pattern, got, tc.want)
			}
		})
	}
}

// A pattern that matches the prose jj writes on a graph-only line must never
// land the cursor on it, since that line carries no revision to select.
func TestSetSearchSkipsGraphOnlyRows(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)

	matches, index := m.SetSearch("elided")
	if matches != 0 || index != 0 {
		t.Fatalf("SetSearch(elided) = %d, %d, want 0, 0", matches, index)
	}
}

func TestSetSearchLandsAtOrAfterCursorAndWraps(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		want    string
		presses int
	}{
		"match after cursor":   {presses: 1, want: "koopqtrk"},
		"wraps to first match": {presses: 4, want: "koopqtrk"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := newModel(fixture(), 100, 12)
			advance(&m, tc.presses)

			matches, index := m.SetSearch("branch")
			if matches != 2 || index != 1 {
				t.Fatalf("SetSearch(branch) = %d, %d, want 2, 1", matches, index)
			}

			if got := m.Selected(); got == nil || got.ChangeID != tc.want {
				t.Errorf("SetSearch(branch) landed on %v, want %s", got, tc.want)
			}
		})
	}
}

func TestStepMatchWrapsBothWays(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)

	matches, index := m.SetSearch("branch")
	if matches != 2 || index != 1 {
		t.Fatalf("SetSearch(branch) = %d, %d, want 2, 1", matches, index)
	}

	matches, index = m.StepMatch(1)
	if matches != 2 || index != 2 {
		t.Fatalf("StepMatch(1) = %d, %d, want 2, 2", matches, index)
	}

	if got := m.Selected(); got == nil || got.ChangeID != "ryvkrytz" {
		t.Errorf("StepMatch(1) landed on %v, want ryvkrytz", got)
	}

	matches, index = m.StepMatch(1)
	if matches != 2 || index != 1 {
		t.Fatalf("StepMatch(1) wrapping forward = %d, %d, want 2, 1", matches, index)
	}

	matches, index = m.StepMatch(-1)
	if matches != 2 || index != 2 {
		t.Fatalf("StepMatch(-1) wrapping backward = %d, %d, want 2, 2", matches, index)
	}
}

func TestSetSearchEmptyPatternClearsSearch(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)
	m.SetSearch("branch")

	matches, index := m.SetSearch("")
	if matches != 0 || index != 0 {
		t.Fatalf("SetSearch(\"\") = %d, %d, want 0, 0", matches, index)
	}

	if matches, index := m.StepMatch(1); matches != 0 || index != 0 {
		t.Errorf("StepMatch after clearing search = %d, %d, want 0, 0", matches, index)
	}
}

// A pattern with no matches must not move the cursor: it has nowhere to go.
func TestSetSearchNoMatchLeavesCursor(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)
	before := m.Selected()

	matches, index := m.SetSearch("nonesuch")
	if matches != 0 || index != 0 {
		t.Fatalf("SetSearch(nonesuch) = %d, %d, want 0, 0", matches, index)
	}

	if got := m.Selected(); got == nil || got.ChangeID != before.ChangeID {
		t.Errorf("SetSearch(nonesuch) moved the cursor to %v, want %v", got, before)
	}
}

// SetRows holds the cursor on the surviving change id across a reload, and a
// recorded search pattern must survive it too, recomputed against the new rows.
func TestSearchSurvivesSetRows(t *testing.T) {
	t.Parallel()

	m := newModel(fixture(), 100, 12)

	matches, index := m.SetSearch("branch")
	if matches != 2 || index != 1 {
		t.Fatalf("SetSearch(branch) = %d, %d, want 2, 1", matches, index)
	}

	rows := fixture()
	rows = append(rows, jj.LogRow{Revision: &jj.Revision{
		Graph:       "○  ",
		ChangeID:    "zzzbranch",
		Description: "another branch commit",
	}})
	m.SetRows(rows)

	matches, index = m.StepMatch(1)
	if matches != 3 || index != 2 {
		t.Fatalf("StepMatch(1) after SetRows = %d, %d, want 3, 2", matches, index)
	}

	if got := m.Selected(); got == nil || got.ChangeID != "ryvkrytz" {
		t.Errorf("StepMatch(1) after SetRows landed on %v, want ryvkrytz", got)
	}
}

// Each cell ends in a reset, so a highlight wrapped around the whole row stopped at the graph and
// left the change id, bookmarks, description, and stats unmarked. Every field has to sit on the face.
// The 16-color bar keeps each cell's weight and underline too: the working copy's change id is both.
func TestView_SelectionCoversTheWholeRow(t *testing.T) {
	t.Parallel()

	for _, width := range []int{100, 72} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			t.Parallel()

			m := newModel(fixture(), width, len(fixture()))
			m.Update(tuitest.Key("j"))

			open, _, _ := strings.Cut(styles().Selected.Render("\x00"), "\x00")
			row := strings.Split(m.View(), "\n")[1]

			for _, field := range []string{"rnzxmskv", "large refactor", "+240"} {
				assertOnFace(t, row, field, open)
			}
		})
	}
}

// assertOnFace fails unless the last style change before field reopened face, which is what a
// terminal draws field's background from.
func assertOnFace(t *testing.T, row, field, open string) {
	t.Helper()

	at := strings.Index(row, field)
	if at < 0 {
		t.Fatalf("row lacks %q: %q", field, row)
	}

	before := row[:at]
	reset := max(strings.LastIndex(before, "\x1b[0m"), strings.LastIndex(before, "\x1b[m"))

	// The face may open on its own or inside the cell's own sequence: what matters is that its
	// background is set again after the last reset.
	params := strings.TrimSuffix(strings.TrimPrefix(open, "\x1b["), "m")
	if !strings.Contains(before[max(reset, 0):], params) {
		t.Errorf("%q is drawn off the selection face: %q", field, before[max(reset, 0):])
	}
}

// In 16 colors and under NO_COLOR the selection is reverse video, and a cell that kept its color
// inside it drew as a colored block in a white bar: the selected row carries no color at all.
func TestView_SelectedRowIsOneEvenBarIn16Colors(t *testing.T) {
	t.Parallel()

	for _, width := range []int{60, 80, 120} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			t.Parallel()

			skin := ui.ForProfile(ui.New(theme.Macchiato()), colorprofile.ANSI)
			m := logview.New(logview.StylesFrom(skin))
			m.SetRows(fixture())
			m.SetSize(width, 10)

			lines := strings.Split(m.View(), "\n")
			if colors := tuitest.ColorsIn(lines[0]); len(colors) > 0 {
				t.Errorf("the selected row carries colors %q:\n%q", colors, lines[0])
			}

			if !strings.Contains(lines[0], "\x1b[7m") && !strings.Contains(lines[0], ";7m") {
				t.Errorf("the selected row is not reverse video: %q", lines[0])
			}

			if colors := tuitest.ColorsIn(strings.Join(lines[1:], "\n")); len(colors) == 0 {
				t.Error("the other rows lost their colors too")
			}
		})
	}
}

// A row whose diff has unread hunks ends its description with the count, flush with the column's
// right edge at every width, and drops it once the count is cleared.
func TestUnreadCountEndsTheDescription(t *testing.T) {
	t.Parallel()

	for _, width := range []int{60, 100, 160} {
		m := newModel(fixture(), width, 4)
		id := m.Selected().ChangeID
		m.SetUnread(id, "◌3")

		first := strings.SplitN(tuitest.StripANSI(m.View()), "\n", 2)[0]
		if !strings.Contains(first, "◌3") {
			t.Errorf("at %d the row does not carry its count: %q", width, first)
		}

		m.SetUnread(id, "")

		if first := strings.SplitN(tuitest.StripANSI(m.View()), "\n", 2)[0]; strings.Contains(first, "◌") {
			t.Errorf("at %d a cleared count still draws: %q", width, first)
		}
	}
}

// In 16 colors the selected row drops every color but keeps each cell's weight and underline, which
// is all that tells the working copy's change id apart inside the bar.
func TestView_SelectedRowKeepsBoldAndUnderlineIn16Colors(t *testing.T) {
	t.Parallel()

	m := logview.New(logview.StylesFrom(ui.ForProfile(ui.New(theme.Macchiato()), colorprofile.ANSI)))
	m.SetRows(fixture())
	m.SetSize(100, len(fixture()))
	m.Focus("rnzxmskv")

	for _, line := range strings.Split(m.View(), "\n") {
		if !strings.Contains(tuitest.StripANSI(line), "rnzxmskv") {
			continue
		}

		attrs := tuitest.AttrsIn(line)
		if !attrs[1] || !attrs[7] || len(tuitest.ColorsIn(line)) > 0 {
			t.Errorf("the selected row draws %v with colors %q:\n%q", attrs, tuitest.ColorsIn(line), line)
		}
	}
}

// Immutable history is not under review, so a trunk row never reads as unread even when a dock read
// counted its hunks.
func TestUnreadCount_NeverOnAnImmutableRow(t *testing.T) {
	t.Parallel()

	for _, width := range []int{60, 100, 160} {
		rows := []jj.LogRow{{Revision: &jj.Revision{ChangeID: "trunkzzz", Description: "release", Immutable: true}}}
		m := newModel(rows, width, 2)
		m.SetUnread("trunkzzz", "◌2")

		if view := tuitest.StripANSI(m.View()); strings.Contains(view, "◌") {
			t.Errorf("at %d an immutable row draws an unread count:\n%s", width, view)
		}
	}
}

// Beside the dock the log is narrow; it gives up the author, the age, and the size before it cuts a
// bookmark name, since "ttl-k…" names nothing.
func TestBookmarks_KeptWholeInANarrowLog(t *testing.T) {
	t.Parallel()

	for _, width := range []int{56, 70, 90} {
		rows := []jj.LogRow{{Revision: &jj.Revision{
			ChangeID: "qrnkttwl", Description: "fix(diff): tighten squeeze", Bookmarks: []string{"push-qrnkttwlvulq"},
			AuthorEmail: "dev@example.com", Age: "2 hours ago", Files: 2, Added: 10, Removed: 3,
		}}}
		m := newModel(rows, width, 1)

		if view := tuitest.StripANSI(m.View()); !strings.Contains(view, "push-qrnkttwlvulq") {
			t.Errorf("at %d the bookmark is cut:\n%s", width, view)
		}
	}
}
