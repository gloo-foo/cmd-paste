package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// tabDelimiter is the default separator GNU paste places between joined lines.
const tabDelimiter PasteDelimiter = "\t"

// lineIndex is the zero-based position of a line within the accumulated
// stream; it selects which delimiter byte of the cycled list precedes it.
type lineIndex int

// Paste merges input lines according to GNU paste semantics.
//
// Flags:
//   - PasteSerial (-s): join every line of the stream into a single row.
//   - PasteDelimiter (-d): set the delimiter list cycled between joins.
//
// In serial mode the whole stream collapses to one row whose lines are joined
// by the delimiter list (cycled byte by byte). In the default (parallel) mode a
// single input stream passes through unchanged, as it arrives: each line is its
// own row.
func Paste(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{delimiter: tabDelimiter}, options...)
	if s.isSerial {
		return serial(joiner(s.delimiter))
	}
	return patterns.Map(func(line []byte) ([]byte, error) { return line, nil })
}

// serial joins the whole stream into one row, or none for an empty stream.
func serial(join func([][]byte) []byte) gloo.Command[[]byte, []byte] {
	return patterns.Accumulate(func(lines [][]byte) ([][]byte, error) {
		if len(lines) == 0 {
			return nil, nil
		}
		return [][]byte{join(lines)}, nil
	})
}

// joiner builds a row from lines, inserting the next delimiter byte from the
// cycled list before every line after the first. An empty list joins with no
// separator.
func joiner(delimiter PasteDelimiter) func([][]byte) []byte {
	return func(lines [][]byte) []byte {
		var row []byte
		for i, line := range lines {
			row = append(row, separator(delimiter, lineIndex(i))...)
			row = append(row, line...)
		}
		return row
	}
}

// separator returns the delimiter byte preceding the line at index i: nothing
// before the first line or when the list is empty, otherwise the byte at the
// cycled position.
func separator(delimiter PasteDelimiter, i lineIndex) []byte {
	if i == 0 || delimiter == "" {
		return nil
	}
	return []byte{delimiter[(int(i)-1)%len(delimiter)]}
}
