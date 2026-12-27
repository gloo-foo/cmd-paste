package command_test

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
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

// P2: a column without lines is an empty line.
func TestPaste_SerialEmptyInputIsAnEmptyLine(t *testing.T) {
	lines, err := testable.TestLines(command.Paste(command.PasteSerial), "")
	assertion.NoError(t, err)
	assertion.Lines(t, lines, []string{""})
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

// source returns a column with these lines.
func source(lines ...string) command.PasteColumn {
	items := make([][]byte, len(lines))
	for i, line := range lines {
		items[i] = []byte(line)
	}
	return command.PasteSource(gloo.SliceSource(items))
}

func TestPaste_Columns(t *testing.T) {
	in, a, b, none := command.PasteInput(), source("1", "2", "3"), source("x", "y"), source()
	tests := []struct {
		name    string
		columns command.PasteColumns
		options []command.Option
		want    []string
	}{
		{name: "P1 the longest column", columns: command.PasteColumns{a, b}, want: []string{"1\tx", "2\ty", "3\t"}},
		{
			name:    "P1 an empty column",
			columns: command.PasteColumns{a, none, b},
			want:    []string{"1\t\tx", "2\t\ty", "3\t\t"},
		},
		{name: "P1 only empty columns", columns: command.PasteColumns{none, none}},
		{name: "no columns", columns: command.PasteColumns{}},
		{
			name:    "P2",
			columns: command.PasteColumns{a, none, b},
			options: []command.Option{command.PasteSerial},
			want:    []string{"1\t2\t3", "", "x\ty"},
		},
		{
			name:    "P2 the input twice",
			columns: command.PasteColumns{in, in},
			options: []command.Option{command.PasteSerial},
			want:    []string{"i1\ti2\ti3", ""},
		},
		{
			name: "P3 between columns", columns: command.PasteColumns{a, b, a, b}, options: []command.Option{command.PasteDelimiter(",;")},
			want: []string{"1,x;1,x", "2,y;2,y", "3,;3,"},
		},
		{
			name: "P3 each row starts again", columns: command.PasteColumns{a, b}, options: []command.Option{command.PasteSerial, command.PasteDelimiter(",;")},
			want: []string{"1,2;3", "x,y"},
		},
		{name: "P4", columns: command.PasteColumns{in, in}, want: []string{"i1\ti2", "i3\t"}},
		{
			name:    "P4 with a source between",
			columns: command.PasteColumns{in, a, in},
			want:    []string{"i1\t1\ti2", "i3\t2\t", "\t3\t"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := append([]command.Option{tt.columns}, tt.options...)
			got, err := testable.TestLines(command.Paste(options...), "i1\ni2\ni3\n")
			assertion.NoError(t, err)
			assertion.Lines(t, got, tt.want)
		})
	}
}

func TestPaste_DelimiterList(t *testing.T) {
	tests := []struct {
		list command.PasteDelimiter
		want string
	}{
		{list: `\t,`, want: "a\tb,c"},
		{list: `\b\f`, want: "a\bb\fc"},
		{list: `\n\r`, want: "a\nb\rc"},
		{list: `\v\\`, want: "a\vb\\c"},
		{list: `\0-`, want: "ab-c"},
		{list: `\q`, want: "aqbqc"},
		{list: "é,", want: "aéb,c"},
		{list: `\é`, want: "aébéc"},
		{list: "\xff,", want: "a\xffb,c"},
	}
	for _, tt := range tests {
		t.Run(string(tt.list), func(t *testing.T) {
			got, err := testable.TestLines(command.Paste(command.PasteSerial, tt.list), "a\nb\nc\n")
			assertion.NoError(t, err)
			assertion.Equal(t, strings.Join(got, "\n"), tt.want, "row")
		})
	}
	got, err := testable.TestLines(command.Paste(command.PasteSerial, command.PasteDelimiter(",;:")), "a\nb\nc\nd\ne\n")
	assertion.NoError(t, err)
	assertion.Lines(t, got, []string{"a,b;c:d,e"})
	for _, list := range []command.PasteDelimiter{`\`, `,\`} {
		if _, err := testable.TestLines(command.Paste(list), "a\n"); !errors.Is(err, command.ErrDelimiter) {
			t.Errorf("%q: got %v", list, err)
		}
	}
}

const errRead gloo.Error = "read"

// failing is a source with an error between two lines.
type failing struct{}

func (failing) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, sendErr func(error)) {
		send([]byte("x"))
		sendErr(errRead)
		send([]byte("y"))
	})
}

func TestPaste_ContinuesAfterAnError(t *testing.T) {
	columns := command.PasteColumns{source("1", "2"), command.PasteSource(failing{})}
	var got []string
	for item := range gloo.From(t.Context(), gloo.SliceSource([][]byte{}), command.Paste(columns)).Chan() {
		if item.Error != nil {
			if !errors.Is(item.Error, errRead) {
				t.Errorf("got %v", item.Error)
			}
			got = append(got, "error")
			continue
		}
		got = append(got, string(item.Value))
	}
	assertion.Lines(t, got, []string{"1\tx", "error", "2\ty"})
}

// endless is a source of the line "x" that has no end.
type endless struct{}

func (endless) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, _ func(error)) {
		for send([]byte("x")) {
		}
	})
}

// stubborn is a source of 100 lines that does not end with its context.
type stubborn struct{}

func (stubborn) Stream(context.Context) gloo.Stream[[]byte] {
	return gloo.SliceSource(make([][]byte, 100)).Stream(context.Background())
}

func TestPaste_StopsWithTheConsumer(t *testing.T) {
	for _, options := range [][]command.Option{
		{command.PasteColumns{command.PasteInput(), command.PasteSource(endless{})}},
		{command.PasteColumns{command.PasteInput(), command.PasteSource(stubborn{})}},
		{command.PasteSerial, command.PasteColumns{source("x"), source("x"), command.PasteSource(endless{})}},
	} {
		before := runtime.NumGoroutine()
		got, err := gloo.From(t.Context(), endless{}, gloo.Pipe(command.Paste(options...), patterns.Take[[]byte](2))).
			Collect()
		if err != nil || len(got) != 2 {
			t.Errorf("got %q, %v", got, err)
		}
		for end := time.Now().Add(10 * time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("the columns did not stop")
			}
		}
	}
}
