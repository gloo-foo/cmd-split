package command_test

import (
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-split"
)

func TestSplit(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "S1 words", input: "  one\ttwo   three \nfour\n", want: "one\ntwo\nthree\nfour\n"},
		{name: "S1 a blank line", input: " \n\na\n", want: "a\n"},
		{name: "S2 fields", options: []command.Option{command.SplitDelimColon}, input: "a:b c:\n", want: "a\nb c\n\n"},
		{name: "S2 empty fields", options: []command.Option{command.SplitDelimComma}, input: ",,\n", want: "\n\n\n"},
		{name: "S2 a long delimiter", options: []command.Option{command.SplitDelim("--")}, input: "a--b-c\n", want: "a\nb-c\n"},
		{name: "S2 one field", options: []command.Option{command.SplitDelimColon}, input: "a b\n\n", want: "a b\n\n"},
		{name: "S2 the last delimiter applies", options: []command.Option{command.SplitDelimColon, command.SplitDelimComma}, input: "a:b,c\n", want: "a:b\nc\n"},
		{name: "S3 an empty delimiter", options: []command.Option{command.SplitDelimColon, command.SplitDelim("")}, input: "a:b c\n", want: "a:b\nc\n"},
		{name: "no input", input: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Split(tt.options...), tt.input)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
