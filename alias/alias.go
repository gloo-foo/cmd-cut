// Package alias provides short names for cut command flags.
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-cut"
)

// Option is one setting of [Cut].
type Option = command.Option

// Cut outputs parts of each line; see the command package for the flag set.
func Cut(options ...Option) gloo.Command[[]byte, []byte] { return command.Cut(options...) }

// Delimiter is the text between two fields (-d flag).
type Delimiter = command.CutDelimiter

// Fields is the list of the fields to output (-f flag).
type Fields = command.CutFields

// Bytes is the list of the bytes to output (-b flag).
type Bytes = command.CutBytes

// Chars is the list of the characters to output (-c flag).
type Chars = command.CutChars

// Complement outputs the parts that are not in the list (--complement flag).
const Complement = command.CutComplement

// NoComplement outputs the parts that are in the list (default).
const NoComplement = command.CutNoComplement
