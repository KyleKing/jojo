package model

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/kyleking/jojo/internal/jj"
	"github.com/kyleking/jojo/internal/tuitest"
)

// A diff with nothing in it opens the pane and says so, naming a merge as one, and esc closes it.
func TestOpenDiff_EmptyDiffOpensThePane(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		want    string
		parents []string
	}{
		{name: "an empty change", parents: []string{"p1"}, want: "nothing changed"},
		{name: "a merge", parents: []string{"p1", "p2"}, want: "aaaa is a merge with no changes of its own"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rows := []jj.LogRow{{Revision: &jj.Revision{Graph: "@  ", ChangeID: "aaaa", Parents: tc.parents}}}
			m := asModel(t, update(testModel(t, rows), tea.WindowSizeMsg{Width: 80, Height: 20}))
			m = asModel(t, update(m, diffLoadedMsg{title: "diff aaaa", revision: "aaaa", change: "aaaa"}))

			if frame := tuitest.StripANSI(m.render()); !m.diff.IsOpen() || !strings.Contains(frame, tc.want) {
				t.Fatalf("the pane does not say %q:\n%s", tc.want, frame)
			}

			if m = asModel(t, pressKeys(t, m, "esc")); m.diff.IsOpen() {
				t.Error("esc left the empty diff open")
			}
		})
	}
}

// The log lists newest first, so the checked revisions arrive newest first too and a range built in
// that order searches backwards and finds nothing.
func TestBisectRangeRunsOldestToNewest(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		want    string
		checked []string
		ok      bool
	}{
		{name: "two checked", checked: []string{"newer", "older"}, want: "older::newer", ok: true},
		{name: "one checked", checked: []string{"only"}, want: "", ok: false},
		{name: "three checked", checked: []string{"a", "b", "c"}, want: "", ok: false},
		{name: "none checked", checked: nil, want: "", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, ok := bisectRange(tc.checked)
			if ok != tc.ok || got != tc.want {
				t.Errorf("bisectRange(%v) = %q, %v, want %q, %v", tc.checked, got, ok, tc.want, tc.ok)
			}
		})
	}
}
