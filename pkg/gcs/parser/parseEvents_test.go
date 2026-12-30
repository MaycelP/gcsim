package parser

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

// interval=start,end: start == end is valid; end < start must be a parse error.
func TestEveryIntervalBounds(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
	}{
		{"energy every interval=300,600 amount=1;", false},
		{"energy every interval=300,300 amount=1;", false},
		{"energy every interval=400,300 amount=1;", true},
		{"hurt every interval=480,720 amount=1,300 element=physical;", false},
		{"hurt every interval=300,300 amount=1,300 element=physical;", false},
		{"hurt every interval=400,300 amount=1,300 element=physical;", true},
	}
	for _, tc := range tests {
		p := New(ast.NewFile(), tc.input)
		_, _, err := p.Parse()
		if tc.wantErr && err == nil {
			t.Errorf("%q: expected a parse error, got none", tc.input)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("%q: unexpected parse error: %v", tc.input, err)
		}
	}
}
