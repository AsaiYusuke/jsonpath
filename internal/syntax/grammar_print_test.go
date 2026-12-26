package syntax

import (
	"bytes"
	"testing"
)

func TestNodePrintPreservesNestedDepth(t *testing.T) {
	root := &node[uint32]{
		token: token[uint32]{pegRule: ruleexpression, begin: 0, end: 3},
		up: &node[uint32]{
			token: token[uint32]{pegRule: rulejsonpathQuery, begin: 0, end: 2},
			up: &node[uint32]{
				token: token[uint32]{pegRule: rulerootIdentifier, begin: 0, end: 1},
			},
			next: &node[uint32]{
				token: token[uint32]{pegRule: rulesegments, begin: 1, end: 3},
			},
		},
	}

	tests := []struct {
		name   string
		pretty bool
		want   string
	}{
		{
			name: "plain",
			want: "expression \"abc\"\n" +
				" jsonpathQuery \"ab\"\n" +
				"  rootIdentifier \"a\"\n" +
				" segments \"bc\"\n",
		},
		{
			name:   "pretty",
			pretty: true,
			want: "\x1b[36mexpression\x1b[m \"abc\"\n" +
				" \x1b[36mjsonpathQuery\x1b[m \"ab\"\n" +
				"  \x1b[36mrootIdentifier\x1b[m \"a\"\n" +
				" \x1b[36msegments\x1b[m \"bc\"\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got bytes.Buffer
			if test.pretty {
				root.PrettyPrint(&got, "abc")
			} else {
				root.Print(&got, "abc")
			}

			if got.String() != test.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got.String(), test.want)
			}
		})
	}
}
