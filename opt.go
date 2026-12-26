package command

import (
	"context"

	gloo "github.com/gloo-foo/framework"
)

// Option is one setting of [Paste].
type Option = gloo.Option[Settings]

// PasteDelimiter is the list of delimiters (-d). Each character is one delimiter.
// The escapes \b, \f, \n, \r, \t and \v have their usual meaning, \0 is an empty
// delimiter, and a backslash before each other character stands for the character.
// An empty list puts nothing between two fields. A single backslash at the end
// fails with [ErrDelimiter].
type PasteDelimiter string

// pasteSerialFlag selects one row for each column (-s).
type pasteSerialFlag bool

const (
	PasteSerial   pasteSerialFlag = true
	PasteNoSerial pasteSerialFlag = false
)

// PasteColumns is the columns, from left to right.
type PasteColumns []PasteColumn

// PasteColumn is where the lines of one column come from. The zero value is
// [PasteInput].
type PasteColumn struct{ source gloo.Source[[]byte] }

// PasteInput returns the column that takes the lines of the input of the command.
func PasteInput() PasteColumn { return PasteColumn{} }

// PasteSource returns the column that takes the lines of source.
func PasteSource(source gloo.Source[[]byte]) PasteColumn { return PasteColumn{source: source} }

// lines returns the lines of the column, for a command with this input.
func (c PasteColumn) lines(ctx context.Context, input gloo.Stream[[]byte]) gloo.Stream[[]byte] {
	if c.source == nil {
		return input
	}
	return c.source.Stream(ctx)
}

// Settings is what the options of one [Paste] call select.
type Settings struct {
	delimiter PasteDelimiter
	columns   PasteColumns
	isSerial  pasteSerialFlag
}

// Configure returns the settings with v in effect.
func (v PasteDelimiter) Configure(s Settings) Settings { s.delimiter = v; return s }

// Configure returns the settings with v in effect.
func (v PasteColumns) Configure(s Settings) Settings { s.columns = v; return s }

// Configure returns the settings with v in effect.
func (v pasteSerialFlag) Configure(s Settings) Settings { s.isSerial = v; return s }
