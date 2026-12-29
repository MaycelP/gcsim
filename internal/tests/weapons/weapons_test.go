package weapons

import (
	"errors"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// makeCore returns a core with one enemy and the given party. The first member is active.
func makeCore(t *testing.T, party ...info.CharacterProfile) (*core.Core, []*character.CharWrapper, *enemy.Enemy) {
	t.Helper()
	c, _ := core.New(core.Opt{Seed: 1})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)

	chars := make([]*character.CharWrapper, 0, len(party))
	for i := range party {
		idx, err := c.AddChar(party[i])
		if err != nil {
			t.Fatal(err)
		}
		chars = append(chars, c.Player.ByIndex(idx))
	}
	c.Player.SetActive(chars[0].Index())
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = e.Key()
	return c, chars, e
}

// profile is a test character holding the weapon at the given refinement.
func profile(weapon keys.Weapon, refine int) info.CharacterProfile {
	prof := testhelper.DefaultProfile(testhelper.TestCharKey, weapon)
	prof.Weapon.Refine = refine
	return prof
}

// partnerProfile is a test character holding the test weapon.
func partnerProfile() info.CharacterProfile {
	return testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// swap switches the active character directly, emitting the swap event.
func swap(c *core.Core, to *character.CharWrapper) {
	prev := c.Player.Active()
	c.Player.SetActive(to.Index())
	c.Events.Emit(event.OnCharacterSwap, prev, to.Index())
}

// exec runs an action through the player handler, waiting until it can be queued, then lets it
// finish.
func exec(t *testing.T, c *core.Core, a action.Action, k keys.Char, p map[string]int) {
	t.Helper()
	for range 600 {
		err := c.Player.Exec(a, k, p)
		switch {
		case err == nil:
			for range 600 {
				if c.Player.CanQueueNextAction() {
					return
				}
				advance(c, 1)
			}
			t.Fatalf("%v did not finish within 600 frames", a)
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady):
			advance(c, 1)
		default:
			t.Fatalf("unexpected error executing %v: %v", a, err)
		}
	}
	t.Fatalf("%v was not ready within 600 frames", a)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
