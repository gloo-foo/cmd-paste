package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Paste].
type Option = gloo.Option[Settings]

// PasteDelimiter is the delimiter list joined between consecutive lines (-d).
// GNU paste treats the argument as a list of single-byte delimiters cycled in
// order between joins; a single-character value behaves as one fixed separator.
type PasteDelimiter string

// pasteSerialFlag selects serial mode (-s): all lines of the stream are pasted
// into a single output row. The default (parallel) mode passes each line
// through as its own row.
type pasteSerialFlag bool

const (
	PasteSerial   pasteSerialFlag = true
	PasteNoSerial pasteSerialFlag = false
)

// Settings is what the options of one [Paste] call select.
type Settings struct {
	delimiter PasteDelimiter
	isSerial  pasteSerialFlag
}

// Configure returns the settings with v in effect.
func (v PasteDelimiter) Configure(s Settings) Settings { s.delimiter = v; return s }

// Configure returns the settings with v in effect.
func (v pasteSerialFlag) Configure(s Settings) Settings { s.isSerial = v; return s }
