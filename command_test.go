package command_test

import (
	"context"
	"fmt"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/assertion"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-paste"
)

// Default (parallel) mode on a single stream passes each line through as its
// own row — GNU `paste -` with one stream is a no-op on the line structure.
func TestPaste_DefaultParallelPassesEachLineThrough(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(), "alpha\nbeta\ngamma\n")
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"alpha", "beta", "gamma"})
}

func TestPaste_DefaultParallelExplicitNoSerial(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(command.PasteNoSerial), "a\nb\n")
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"a", "b"})
}

// Serial mode (-s) collapses the whole stream into one tab-joined row.
func TestPaste_SerialDefaultTab(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(command.PasteSerial), "alpha\nbeta\ngamma\n")
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"alpha\tbeta\tgamma"})
}

func TestPaste_SerialCustomDelimiter(t *testing.T) {
	lines, err := testable.TestLines(
		command.Paste(command.PasteSerial, command.PasteDelimiter(",")),
		"one\ntwo\nthree\n",
	)
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"one,two,three"})
}

// A multi-character -d list is cycled byte by byte between joins: ",;" yields
// "a,b;c,d;e" for five lines.
func TestPaste_SerialCyclesDelimiterList(t *testing.T) {
	lines, err := testable.TestLines(
		command.Paste(command.PasteSerial, command.PasteDelimiter(",;")),
		"a\nb\nc\nd\ne\n",
	)
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"a,b;c,d;e"})
}

// An empty -d list joins with no separator at all.
func TestPaste_SerialEmptyDelimiterJoinsWithNothing(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(command.PasteSerial, command.PasteDelimiter("")), "a\nb\nc\n")
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"abc"})
}

// Empty input produces no output row in either mode — paste emits nothing for
// an empty stream.
func TestPaste_SerialEmptyInputProducesNoRow(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(command.PasteSerial), "")
	assertion.NoError(t, err)
	assertion.Empty(t, lines)
}

func TestPaste_DefaultEmptyInputProducesNoRow(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(), "")
	assertion.NoError(t, err)
	assertion.Empty(t, lines)
}

// A single line in serial mode is emitted unchanged with no trailing delimiter.
func TestPaste_SerialSingleLine(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(command.PasteSerial), "only\n")
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{"only"})
}

func TestPaste_SerialTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		opts     []command.Option
		input    run.Input
		expected []string
	}{
		{"tab two lines", []command.Option{command.PasteSerial}, "a\nb\n", []string{"a\tb"}},
		{
			"comma three lines",
			[]command.Option{command.PasteSerial, command.PasteDelimiter(",")},
			"x\ny\nz\n",
			[]string{"x,y,z"},
		},
		{
			"space delimiter",
			[]command.Option{command.PasteSerial, command.PasteDelimiter(" ")},
			"hello\nworld\n",
			[]string{"hello world"},
		},
		{"single line no join", []command.Option{command.PasteSerial}, "solo\n", []string{"solo"}},
		{
			"empty delimiter",
			[]command.Option{command.PasteSerial, command.PasteDelimiter("")},
			"a\nb\nc\n",
			[]string{"abc"},
		},
		{"parallel passthrough", nil, "a\nb\nc\n", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, err := testable.TestLines(command.Paste(tt.opts...), tt.input)
			assertion.NoError(t, err)
			assertion.Lines(t, lines, tt.expected)
		})
	}
}

func ExamplePaste() {
	// Default (parallel) mode: each line of a single stream is its own row.
	output, _ := testable.Test(command.Paste(), "alpha\nbeta\ngamma\n")
	fmt.Print(output)
	// Output:
	// alpha
	// beta
	// gamma
}

func ExamplePaste_serial() {
	// Serial mode (-s) joins every line into one tab-separated row.
	output, _ := testable.Test(command.Paste(command.PasteSerial), "alpha\nbeta\ngamma\n")
	fmt.Print(output)
	// Output:
	// alpha	beta	gamma
}

func ExamplePaste_serialDelimiter() {
	// Serial mode with a delimiter list cycled between joins.
	output, _ := testable.Test(command.Paste(command.PasteSerial, command.PasteDelimiter(",;")), "a\nb\nc\nd\n")
	fmt.Print(output)
	// Output:
	// a,b;c,d
}

func TestPasteContract(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input run.Input
		cmd   gloo.Command[[]byte, []byte]
		want  []string
	}{
		{"the last delimiter applies", "a\nb\n", command.Paste(command.PasteSerial, command.PasteDelimiter(","), command.PasteDelimiter(";")), []string{"a;b"}},
		{"serial can be switched off", "a\nb\n", command.Paste(command.PasteSerial, command.PasteNoSerial), []string{"a", "b"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for range 2 { // a command is reusable
				got, err := testable.TestLines(tt.cmd, tt.input)
				assertion.NoError(t, err)
				assertion.Lines(t, got, tt.want)
			}
		})
	}
}

// The output starts although the input has not ended.
func TestPasteOutputsEachLineAsItArrives(t *testing.T) {
	silent := gloo.Generate(t.Context(), func(ctx context.Context, send func([]byte) bool, _ func(error)) {
		send([]byte("a"))
		send([]byte("b"))
		<-ctx.Done()
	})
	out := command.Paste().Execute(t.Context(), silent)
	defer out.Discard()
	first := <-out.Chan()
	assertion.NoError(t, first.Error)
	assertion.Equal(t, string(first.Value), "a", "first line")
}
