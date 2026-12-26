package command

import (
	"bytes"
	"slices"

	gloo "github.com/gloo-foo/framework"
)

// Option is one setting of [Cut]. The options are [CutBytes], [CutChars],
// [CutFields], [CutDelimiter] and [CutComplement].
type Option = gloo.Option[Settings]

// CutBytes is the list of the bytes to output (-b), such as "1-3,5,7-".
type CutBytes string

// CutChars is the list of the characters to output (-c), such as "1-3,5,7-".
type CutChars string

// CutFields is the list of the fields to output (-f), such as "1-3,5,7-".
type CutFields string

// CutDelimiter is the text between two fields (-d). Default: a tab.
type CutDelimiter string

type cutComplementFlag bool

const (
	// CutComplement outputs the parts that are not in the list (--complement).
	CutComplement cutComplementFlag = true
	// CutNoComplement is the default: output the parts that are in the list.
	CutNoComplement cutComplementFlag = false
)

// splitter divides a line into parts.
type splitter func(line []byte) [][]byte

// Settings is what the options of one [Cut] call select. Without a split, the
// parts are fields.
type Settings struct {
	split        splitter
	delimiter    CutDelimiter
	list         list
	isComplement cutComplementFlag
}

// Configure selects bytes.
func (v CutBytes) Configure(s Settings) Settings {
	s.list = list(v)
	s.split = func(line []byte) [][]byte { return slices.Collect(slices.Chunk(line, 1)) }
	return s
}

// Configure selects characters.
func (v CutChars) Configure(s Settings) Settings {
	s.list = list(v)
	s.split = func(line []byte) [][]byte { return bytes.Split(line, nil) }
	return s
}

// Configure selects fields.
func (v CutFields) Configure(s Settings) Settings { s.split, s.list = nil, list(v); return s }

// Configure sets the text between two fields.
func (v CutDelimiter) Configure(s Settings) Settings {
	s.delimiter = v
	if v == "" {
		s.delimiter = "\x00"
	}
	return s
}

// Configure selects the parts in the list or the other parts.
func (v cutComplementFlag) Configure(s Settings) Settings { s.isComplement = v; return s }
