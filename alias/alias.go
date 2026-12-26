// Package alias provides unprefixed names for paste command flags.
//
//	import paste "github.com/gloo-foo/cmd-paste/alias"
//	paste.Paste(paste.Serial, paste.Delimiter(","))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-paste"
)

// Option is one setting of [Paste].
type Option = command.Option

// Paste puts the lines of its columns side by side; see the command package.
func Paste(options ...Option) gloo.Command[[]byte, []byte] { return command.Paste(options...) }

// Delimiter is the -d delimiter-list flag joined between consecutive lines.
type Delimiter = command.PasteDelimiter

// -s flag: serial (paste one file at a time)
const Serial = command.PasteSerial

// default: parallel
const NoSerial = command.PasteNoSerial

// Columns is the columns, from left to right.
type Columns = command.PasteColumns

// Input returns the column that takes the lines of the input of the command.
func Input() command.PasteColumn { return command.PasteInput() }

// Source returns the column that takes the lines of source.
func Source(source gloo.Source[[]byte]) command.PasteColumn { return command.PasteSource(source) }
