package session

import (
	"bytes"
	"slices"
)

// document is something that the user edits and that has a file of its own.
type document interface {
	// Encode returns what belongs in the file.
	Encode() ([]byte, error)
	stored() *file
}

// file is where a document is stored.
type file struct {
	path string
	disk []byte // the contents as last read or written
	// saved is the document of that time, encoded. It differs from disk if someone
	// wrote the file by hand.
	saved   []byte
	unsaved bool   // the document differs from saved
	problem string // the file has changed and cannot be loaded
}

func (f *file) stored() *file { return f }

// compareWithFile finds out if a document has unsaved edits. Call it after every
// edit.
func compareWithFile(doc document) {
	now, err := doc.Encode()
	f := doc.stored()
	f.unsaved = err != nil || !bytes.Equal(now, f.saved)
}

// documentEdit is one change to one document.
type documentEdit interface {
	document() document
	// apply makes it and returns the one that undoes it. If it fails, the document
	// is unchanged.
	apply() (undo documentEdit, err error)
}

// step is what the user did at once: edits that are undone together. They can be
// about several documents.
type step struct{ do, undo []documentEdit }

// edits returns what does the step, or undoes it.
func (st *step) edits(undoing bool) []documentEdit {
	if undoing {
		return st.undo
	}
	return st.do
}

// apply does the step, or undoes it. If it fails, nothing has changed.
func (st *step) apply(undoing bool) error {
	var back []documentEdit // in the order to make them
	for _, e := range st.edits(undoing) {
		undo, err := e.apply()
		if err != nil {
			for _, made := range back {
				_, _ = made.apply() // it cannot fail right after what it undoes
			}
			return err
		}
		back = slices.Insert(back, 0, undo)
	}
	if undoing {
		st.do = back
	} else {
		st.undo = back
	}
	return nil
}

// isAbout says if a step changes a document.
func (st *step) isAbout(doc document) bool {
	return slices.ContainsFunc(st.do, func(e documentEdit) bool { return e.document() == doc })
}
