package command

import (
	"unicode/utf8"

	gloo "github.com/gloo-foo/framework"
)

// ErrDelimiter reports a [PasteDelimiter] that ends with a single backslash.
const ErrDelimiter gloo.Error = "delimiter list ends with an unescaped backslash"

// delimiters is the list of delimiters that take turns.
type delimiters []string

// before returns the delimiter before the field at index i of a row.
func (d delimiters) before(i int) string {
	if i == 0 || len(d) == 0 {
		return ""
	}
	return d[(i-1)%len(d)]
}

// list returns the delimiters of the text.
func (v PasteDelimiter) list() (delimiters, error) {
	var out delimiters
	for text := string(v); text != ""; {
		isEscaped := text[0] == '\\'
		if isEscaped {
			text = text[1:]
		}
		if text == "" {
			return nil, ErrDelimiter
		}
		_, size := utf8.DecodeRuneInString(text)
		delimiter := text[:size]
		if isEscaped {
			delimiter = escaped(character(delimiter))
		}
		out = append(out, delimiter)
		text = text[size:]
	}
	return out, nil
}

// character is one character of a delimiter list.
type character string

// escaped returns the delimiter for the character after a backslash. A character
// without a meaning stands for itself.
func escaped(c character) string {
	switch c {
	case "0":
		return ""
	case "b":
		return "\b"
	case "f":
		return "\f"
	case "n":
		return "\n"
	case "r":
		return "\r"
	case "t":
		return "\t"
	case "v":
		return "\v"
	default:
		return string(c)
	}
}
