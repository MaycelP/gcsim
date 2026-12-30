package kinich

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

func makeKinich(t *testing.T) (*core.Core, *char) {
	t.Helper()
	return makeKinichWithCons(t, 0)
}

func makeKinichWithCons(t *testing.T, cons int) (*core.Core, *char) {
	t.Helper()
	c, err := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	prof := testhelper.DefaultProfile(keys.Kinich, testhelper.TestWeaponKey)
	prof.Base.Ascension = 6
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	k, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not kinich")
	}
	return c, k
}

func advanceFrames(c *core.Core, n int) {
	for range n {
		c.F++
		c.Tick()
	}
}

// A4: Hunter's Experience stacks last 15s, max 2.
func TestKinichA4StacksExpire(t *testing.T) {
	c, k := makeKinich(t)

	c.Events.Emit(event.OnNightsoulBurst)
	if got := k.a4Amount(); got <= 0 {
		t.Fatalf("expected a live stack to add damage, got %v", got)
	}

	c.Events.Emit(event.OnNightsoulBurst)
	advanceFrames(c, 15*60+1)
	if got := k.a4Amount(); got != 0 {
		t.Errorf("expected expired Hunter's Experience to add nothing, got %v", got)
	}

	// a stale expired stack must not count toward the next Nightsoul Burst
	c.Events.Emit(event.OnNightsoulBurst)
	advanceFrames(c, 15*60+1)
	c.Events.Emit(event.OnNightsoulBurst)
	want := 3.2 * k.TotalAtk()
	if got := k.a4Amount(); !almostEqual(got, want) {
		t.Errorf("expected 1 stack (%v) after the previous stack expired, got %v", want, got)
	}
}
