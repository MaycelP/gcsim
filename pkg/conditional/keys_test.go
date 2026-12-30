package conditional

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
)

func TestActionFieldWithoutName(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("expecting an error for a bare .action field, got panic: %v", r)
		}
	}()
	if _, err := Eval(nil, []string{"action"}); err == nil {
		t.Error("expecting an error for a bare .action field, got none")
	}
}

func TestActionFieldWithName(t *testing.T) {
	got, err := Eval(nil, []string{"action", "burst"})
	if err != nil {
		t.Fatal(err)
	}
	if got != int(action.ActionBurst) {
		t.Errorf("expecting .action.burst to be %v, got %v", int(action.ActionBurst), got)
	}
}
