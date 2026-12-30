package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/lyney"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func makeLyneyCore(t *testing.T, params map[string]int) (*core.Core, *character.CharWrapper) {
	t.Helper()
	c, _ := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Lyney, testhelper.TestWeaponKey)
	prof.Base.Cons = 2
	for k, v := range params {
		prof.Params[k] = v
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	return c, c.Player.ByIndex(idx)
}

// Lyney C2: c2_stacks sets the Crisp Focus stacks at the start (0 to 3).
func TestLyneyC2StartingStacksParam(t *testing.T) {
	_, base := makeLyneyCore(t, nil)
	baseCD := base.Stat(attributes.CD)

	for _, tc := range []struct{ param, stacks int }{
		{param: 1, stacks: 1},
		{param: 2, stacks: 2},
		{param: 3, stacks: 3},
		{param: 5, stacks: 3},
		{param: -1, stacks: 0},
	} {
		_, char := makeLyneyCore(t, map[string]int{"c2_stacks": tc.param})
		got := char.Stat(attributes.CD) - baseCD
		want := 0.2 * float64(tc.stacks)
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("c2_stacks=%v: expected +%.2f crit dmg, got +%.2f", tc.param, want, got)
		}
	}
}

// Lyney C2: a Lyney who starts the fight on the field stacks without swapping.
func TestLyneyC2StacksWhenStartingOnField(t *testing.T) {
	c, char := makeLyneyCore(t, nil)
	baseCD := char.Stat(attributes.CD)

	for _, tc := range []struct{ frame, stacks int }{
		{frame: 119, stacks: 0},
		{frame: 121, stacks: 1},
		{frame: 241, stacks: 2},
		{frame: 361, stacks: 3},
		{frame: 600, stacks: 3},
	} {
		for c.F < tc.frame {
			advanceCoreFrame(c)
		}
		got := char.Stat(attributes.CD) - baseCD
		want := 0.2 * float64(tc.stacks)
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("frame %v: expected +%.2f crit dmg (%v stacks), got +%.2f", tc.frame, want, tc.stacks, got)
		}
	}
}
