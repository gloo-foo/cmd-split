package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Split]. The option is [SplitDelim].
type Option = gloo.Option[Settings]

// SplitDelim is the text between two fields (-d). Default: blank space.
type SplitDelim string

// The delimiters that are used most.
const (
	SplitDelimColon     SplitDelim = ":"
	SplitDelimComma     SplitDelim = ","
	SplitDelimDash      SplitDelim = "-"
	SplitDelimDot       SplitDelim = "."
	SplitDelimHash      SplitDelim = "#"
	SplitDelimSemicolon SplitDelim = ";"
	SplitDelimSlash     SplitDelim = "/"
	SplitDelimSpace     SplitDelim = " "
	SplitDelimTab       SplitDelim = "\t"
)

// Settings is what the options of one [Split] call select.
type Settings struct{ delimiter SplitDelim }

// Configure sets the text between two fields.
func (v SplitDelim) Configure(Settings) Settings { return Settings{delimiter: v} }
