package flowerwreathedfeathers

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// aim does an Aimed Shot as the player handler does: OnAimShoot, then AimState.
func aim(c *core.Core, idx, length int) {
	c.Events.Emit(event.OnAimShoot)
	c.Player.SetActionUsed(idx, action.ActionAim, &action.Info{
		Frames:          func(action.Action) int { return length },
		AnimationLength: length,
		CanQueueAfter:   length,
		State:           action.AimState,
	})
}

// Stacks build with time spent aiming (one every 0.5s), not once per shot. Whether the
// first comes at 0s or 0.5s is unknown, so floor(t/0.5) or floor(t/0.5)+1 stacks pass.
func TestStacksEvery0_5sWhileAiming(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	}))
	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.FlowerWreathedFeathers)
	prof.Weapon.Refine = 1
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	w, ok := c.Player.ByIndex(idx).Equip.Weapon.(*Weapon)
	if !ok {
		t.Fatalf("weapon is not Flower-Wreathed Feathers")
	}

	check := func(when string, elapsed int) {
		t.Helper()
		lo := min(elapsed/30, 6)
		hi := min(elapsed/30+1, 6)
		if w.stacks < lo || w.stacks > hi {
			t.Errorf("%v (%v frames of aiming): got %v stacks, want %v to %v", when, elapsed, w.stacks, lo, hi)
		}
	}

	aim(c, idx, 120)
	advance(c, 110)
	check("during one long Aimed Shot", 110)

	// a second Aimed Shot right after: stacks keep building up to the cap
	advance(c, 11)
	aim(c, idx, 120)
	advance(c, 100)
	check("during a second Aimed Shot", 221)

	// leaving Aiming Mode keeps the stacks for 10s, then removes them
	advance(c, 60)
	if w.stacks != 6 {
		t.Errorf("shortly after leaving Aiming Mode: got %v stacks, want 6", w.stacks)
	}
	advance(c, 10*60)
	if w.stacks != 0 {
		t.Errorf("10s after leaving Aiming Mode: got %v stacks, want 0", w.stacks)
	}
}
