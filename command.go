// Package command provides split, which outputs each field of a line as a line.
package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Split outputs each field of each input line as its own line. It is not
// split(1), which cuts a file into files.
//
//   - S1: Without a delimiter, a field is a run of characters that are not
//     blank space. A blank line has no fields.
//   - S2: With SplitDelim, a field is the text between two delimiters, and it
//     can be empty. A line without a delimiter is one field.
//   - S3: An empty SplitDelim has the effect of no delimiter.
func Split(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	if s.delimiter == "" {
		return patterns.Expand(func(line []byte) ([][]byte, error) { return bytes.Fields(line), nil })
	}
	return patterns.Expand(func(line []byte) ([][]byte, error) {
		return bytes.Split(line, []byte(s.delimiter)), nil
	})
}
