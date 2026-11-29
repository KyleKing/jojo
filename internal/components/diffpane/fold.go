package diffpane

import (
	"slices"
	"strings"

	"github.com/kyleking/jj-diff/render"
)

// foldedRows is what jj-diff draws a collapsed generated file as: its heading and its size. A file
// drawn line by line takes at least three, its heading, a hunk's label, and a line.
const foldedRows = 2

// folds is which generated files are drawn in full. It is comparable, since it is part of what a
// sheet is cached by.
type folds struct {
	// flipped is the paths, newline-joined and sorted, drawn the other way from the rest.
	flipped string
	open    bool
}

func (f folds) opened(path string) bool {
	return slices.Contains(strings.Split(f.flipped, "\n"), path) != f.open
}

func (f folds) flip(path string) folds {
	var paths []string
	if f.flipped != "" {
		paths = strings.Split(f.flipped, "\n")
	}

	if i := slices.Index(paths, path); i >= 0 {
		paths = slices.Delete(paths, i, i+1)
	} else {
		paths = append(paths, path)
		slices.Sort(paths)
	}

	f.flipped = strings.Join(paths, "\n")

	return f
}

// document is text, one file's diff at path, collapsed when it is a generated file open does not
// name. The second result reports a generated file, the third that it was collapsed.
func document(text, path string, opts render.Options, open folds) (*render.Document, bool, bool) {
	collapsing := opts
	collapsing.CollapseGenerated = true

	doc := render.New(text, collapsing)
	if doc.Len() != foldedRows || !strings.Contains(text, "\n@@") {
		return doc, false, false
	}

	if open.opened(path) {
		return render.New(text, opts), true, false
	}

	return doc, true, true
}

// ToggleFold opens or collapses the generated file under the cursor, false when the cursor is in
// none.
func (m *Model) ToggleFold() bool {
	if m.sheet == nil || !m.list.IsOpen() {
		return false
	}

	f := m.sheet.partAt(m.list.Cursor())
	if f < 0 || !m.sheet.parts[f].generated {
		return false
	}

	m.refold(m.folds.flip(m.sheet.parts[f].path))

	return true
}

// FoldAll opens every generated file, or collapses them all again.
func (m *Model) FoldAll(open bool) {
	if m.sheet == nil || !m.list.IsOpen() {
		return
	}

	m.refold(folds{open: open})
}

// refold draws the diff again, keeping the cursor as far into its file as the file still reaches.
func (m *Model) refold(to folds) {
	cursor := m.list.Cursor()
	path, offset := "", 0

	if f := m.sheet.partAt(cursor); f >= 0 {
		path, offset = m.sheet.parts[f].path, cursor-m.sheet.parts[f].at
	}

	m.folds = to
	m.render()

	f := m.sheet.pathPart(path)
	if path == "" || f < 0 {
		m.list.Jump(cursor)

		return
	}

	m.list.Jump(m.sheet.parts[f].at + min(offset, m.sheet.parts[f].n-1))
}

// Folded reports whether path is drawn collapsed, so it has no hunk rows to land on.
func (m *Model) Folded(path string) bool {
	if m.sheet == nil {
		return false
	}

	f := m.sheet.pathPart(path)

	return f >= 0 && m.sheet.parts[f].folded
}
