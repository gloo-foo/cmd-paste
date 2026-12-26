// Package command provides paste, which puts the lines of files side by side.
package command

import (
	"context"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// tabDelimiter is the delimiter list if there is no [PasteDelimiter].
const tabDelimiter PasteDelimiter = "\t"

// Paste puts the lines of its columns side by side. The columns are those of
// [PasteColumns]. Without that option, the input of the command is the only one.
//
//   - P1: Line N of the output is line N of each column, with a delimiter between
//     two columns. A column that has ended is empty. The output ends with the
//     longest column.
//   - P2: With PasteSerial (-s), each column is one line of the output, with a
//     delimiter between two of its lines. A column without lines is an empty line.
//   - P3: The delimiters of the list take turns. Each line of the output starts
//     with the first one.
//   - P4: Each [PasteInput] column takes the next line of the input. Two of them
//     put two adjacent lines side by side, as "paste - -" does.
//   - P5: An error of a column is an item of the output, and the column continues
//     after it.
//   - P6: A line is output when it is complete. Without PasteSerial, memory does
//     not depend on the length of the columns.
func Paste(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{delimiter: tabDelimiter, columns: PasteColumns{PasteInput()}}, options...)
	delimiters, err := s.delimiter.list()
	if err != nil {
		return patterns.Fail[[]byte](err)
	}
	return gloo.FuncCommand[[]byte, []byte](func(ctx context.Context, input gloo.Stream[[]byte]) gloo.Stream[[]byte] {
		return gloo.GenerateFrom(ctx, input, func(ctx context.Context, send func([]byte) bool, sendErr func(error)) {
			columns := make([]column, len(s.columns))
			for i, c := range s.columns {
				columns[i] = column{lines: c.lines(ctx, input), sendErr: sendErr}
			}
			if s.isSerial {
				serial(columns, delimiters, send)
				return
			}
			parallel(columns, delimiters, send)
		})
	})
}

// parallel sends one row for each line of the longest column. The columns end when
// the consumer stops.
func parallel(columns []column, delimiters delimiters, send func([]byte) bool) {
	for {
		var row []byte
		hasLine := false
		for i, c := range columns {
			line, isLine := c.next()
			hasLine = hasLine || isLine
			row = append(append(row, delimiters.before(i)...), line...)
		}
		if !hasLine {
			return
		}
		send(row)
	}
}

// serial sends one row for each column.
func serial(columns []column, delimiters delimiters, send func([]byte) bool) {
	for _, c := range columns {
		send(c.row(delimiters))
	}
}

// column reads the lines of one column.
type column struct {
	sendErr func(error)
	lines   gloo.Stream[[]byte]
}

// next returns the next line, or false at the end of the column.
func (c column) next() ([]byte, bool) {
	for item := range c.lines.Chan() {
		if item.Error == nil {
			return item.Value, true
		}
		c.sendErr(item.Error)
	}
	return nil, false
}

// row returns the lines of the column as one row.
func (c column) row(delimiters delimiters) []byte {
	var row []byte
	for i := 0; ; i++ {
		line, isLine := c.next()
		if !isLine {
			return row
		}
		row = append(append(row, delimiters.before(i)...), line...)
	}
}
