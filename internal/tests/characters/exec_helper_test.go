package characters

import (
	"errors"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

// execWhenReady advances the core until the previous action can be cancelled and the
// action is ready, then executes it.
//
//nolint:unparam // all calls currently pass the same character or action but that can change
func execWhenReady(t *testing.T, c *core.Core, a action.Action, k keys.Char, p map[string]int) {
	t.Helper()
	if p == nil {
		p = make(map[string]int)
	}
	for range 10000 {
		if !c.Player.CanQueueNextAction() {
			advanceCoreFrame(c)
			continue
		}
		err := c.Player.Exec(a, k, p)
		if err == nil {
			return
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error executing %v: %v", a, err)
	}
	t.Fatalf("action %v never became ready", a)
}
