// Package command provides cut, which outputs parts of each line.
package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Cut outputs the selected parts of each line, as GNU cut does.
//
//   - C1: The parts are bytes (CutBytes), characters (CutChars) or fields
//     (CutFields). The last of these options counts.
//   - C2: A list holds positions, and ranges such as "2-4", "2-" and "-4", with a
//     comma or a space between them. The first part has position 1.
//   - C3: The parts are output once each, in the order of the line.
//   - C4: CutDelimiter is between two fields, in the input and in the output. An
//     empty CutDelimiter is a NUL byte.
//   - C5: A line without the delimiter is output as it is, even if CutComplement
//     leaves no field. GNU cut outputs an empty line in that case.
//   - C6: CutComplement outputs the parts that are not in the list.
//   - C7: A missing list, or a list that is not valid, fails with ErrList.
//   - C8: A byte that is not valid UTF-8 is one character, and is kept.
func Cut(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{delimiter: "\t"}, options...)
	selected, err := s.list.parse()
	if err != nil {
		return patterns.Fail[[]byte](err)
	}
	return patterns.Map(func(line []byte) ([]byte, error) { return s.cut(line, selected), nil })
}

// cut returns the selected parts of line.
func (s Settings) cut(line []byte, selected intervals) []byte {
	if s.split != nil {
		return bytes.Join(selected.of(s.split(line), s.isComplement), nil)
	}
	delimiter := []byte(s.delimiter)
	fields := bytes.Split(line, delimiter)
	if len(fields) == 1 {
		return line
	}
	return bytes.Join(selected.of(fields, s.isComplement), delimiter)
}
