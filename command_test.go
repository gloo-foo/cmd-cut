package command_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-cut"
)

func TestCut(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "C1 fields", options: []command.Option{command.CutDelimiter(":"), command.CutFields("2")}, input: "a:b:c\nx\n\n:\n", want: "b\nx\n\n\n"},
		{name: "C1 bytes", options: []command.Option{command.CutBytes("1-2")}, input: "\xc3\xa9a\nx\n\n", want: "\xc3\xa9\nx\n\n"},
		{name: "C1 characters", options: []command.Option{command.CutChars("2")}, input: "\xc3\xa9ab\nx\n\n", want: "a\n\n\n"},
		{name: "C1 one character in the line", options: []command.Option{command.CutChars("2-")}, input: "x\n", want: "\n"},
		{name: "C1 one byte in the line", options: []command.Option{command.CutBytes("2-")}, input: "x\n", want: "\n"},
		{name: "C1 the last kind", options: []command.Option{command.CutFields("1"), command.CutBytes("3")}, input: "a:b:c\nx\n\n:\n", want: "b\n\n\n\n"},
		{name: "C1 fields after bytes", options: []command.Option{command.CutBytes("3"), command.CutDelimiter(":"), command.CutFields("1")}, input: "a:b:c\nx\n\n:\n", want: "a\nx\n\n\n"},
		{name: "C2 positions", options: []command.Option{command.CutBytes("1,3")}, input: "abcdef\n", want: "ac\n"},
		{name: "C2 a space", options: []command.Option{command.CutBytes("1 3")}, input: "abcdef\n", want: "ac\n"},
		{name: "C2 a range", options: []command.Option{command.CutBytes("2-4")}, input: "abcdef\n", want: "bcd\n"},
		{name: "C2 a range of one", options: []command.Option{command.CutBytes("2-2")}, input: "abcdef\n", want: "b\n"},
		{name: "C2 an open end", options: []command.Option{command.CutBytes("5-")}, input: "abcdef\n", want: "ef\n"},
		{name: "C2 an open start", options: []command.Option{command.CutBytes("-2")}, input: "abcdef\n", want: "ab\n"},
		{name: "C2 leading zeros", options: []command.Option{command.CutBytes("02")}, input: "abcdef\n", want: "b\n"},
		{name: "C3 the order of the line", options: []command.Option{command.CutBytes("4,2")}, input: "abcdef\n", want: "bd\n"},
		{name: "C3 overlapping ranges", options: []command.Option{command.CutBytes("1-3,2-4")}, input: "abcdef\n", want: "abcd\n"},
		{name: "C4 the default delimiter", options: []command.Option{command.CutFields("1,3")}, input: "a\tb\tc\nd e\n", want: "a\tc\nd e\n"},
		{name: "C4 a long delimiter", options: []command.Option{command.CutDelimiter(", "), command.CutFields("1,3")}, input: "a, b, c\n", want: "a, c\n"},
		{name: "C4 an empty delimiter", options: []command.Option{command.CutDelimiter(""), command.CutFields("2")}, input: "a\x00b\x00c\nab\n", want: "b\nab\n"},
		{name: "C4 no selected field", options: []command.Option{command.CutDelimiter(":"), command.CutFields("9")}, input: "a:b:c\nx\n\n:\n", want: "\nx\n\n\n"},
		{name: "C5 no delimiter", options: []command.Option{command.CutDelimiter(";"), command.CutFields("2")}, input: "a:b:c\nx\n\n:\n", want: "a:b:c\nx\n\n:\n"},
		{name: "C6 other fields", options: []command.Option{command.CutDelimiter(":"), command.CutFields("2"), command.CutComplement}, input: "a:b:c\nx\n\n:\n", want: "a:c\nx\n\n\n"},
		{name: "C6 other bytes", options: []command.Option{command.CutBytes("2-3,5"), command.CutComplement}, input: "abcdef\n", want: "adf\n"},
		{name: "C6 the default", options: []command.Option{command.CutBytes("2"), command.CutComplement, command.CutNoComplement}, input: "abcdef\n", want: "b\n"},
		{name: "C7 no list", input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 an empty list", options: []command.Option{command.CutFields("")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"0\"", options: []command.Option{command.CutFields("0")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"3-1\"", options: []command.Option{command.CutFields("3-1")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"-\"", options: []command.Option{command.CutFields("-")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"1,,2\"", options: []command.Option{command.CutFields("1,,2")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"1,\"", options: []command.Option{command.CutFields("1,")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"x\"", options: []command.Option{command.CutFields("x")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"+1\"", options: []command.Option{command.CutFields("+1")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"1-2-3\"", options: []command.Option{command.CutFields("1-2-3")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"1--2\"", options: []command.Option{command.CutFields("1--2")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"1-x\"", options: []command.Option{command.CutFields("1-x")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 a hexadecimal position", options: []command.Option{command.CutFields("1a")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 the list \"99999999999999999999\"", options: []command.Option{command.CutFields("99999999999999999999")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C7 a position above the largest int", options: []command.Option{command.CutFields("9223372036854775808")}, input: "a:b:c\nx\n\n:\n", wantErr: command.ErrList},
		{name: "C8 invalid bytes", options: []command.Option{command.CutChars("2-3")}, input: "a\xffb\xfe\n", want: "\xffb\n"},
		{name: "no input", options: []command.Option{command.CutBytes("1")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Cut(tt.options...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func FuzzCut(f *testing.F) {
	f.Add("1,3-", "a:b:c")
	f.Fuzz(func(t *testing.T, list, line string) {
		if strings.Contains(line, "\n") {
			return
		}
		kept, err := testable.Test(command.Cut(command.CutBytes(list)), run.Input(line+"\n"))
		if err != nil {
			return
		}
		others, err := testable.Test(command.Cut(command.CutBytes(list), command.CutComplement), run.Input(line+"\n"))
		if err != nil || len(kept)+len(others) != len(line)+2 {
			t.Errorf("list %q divides %q into %q and %q, %v", list, line, kept, others, err)
		}
	})
}
