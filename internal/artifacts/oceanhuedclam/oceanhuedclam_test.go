package oceanhuedclam

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

func makeWearer(t *testing.T) (*core.Core, *Set) {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	}))
	if _, err := c.AddChar(testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	s, err := NewSet(c, c.Player.ByIndex(0), 4, nil)
	if err != nil {
		t.Fatalf("error creating set: %v", err)
	}
	if err := s.Init(); err != nil {
		t.Fatalf("error initializing set: %v", err)
	}
	return c, s.(*Set)
}

func advanceTo(c *core.Core, f int) {
	for c.F < f {
		c.F++
		c.Tick()
	}
}

func heal(c *core.Core, amt float64) {
	c.Events.Emit(event.OnHeal, &info.HealInfo{Caller: 0, Target: 0, Message: "test"}, 0, amt, 0.0, amt)
}

// No Foam exists between the explosion at 3s and 3.5s, so healing then is not counted.
func TestOHCHealingBetweenFoamsIsNotAccumulated(t *testing.T) {
	c, s := makeWearer(t)

	var foams []float64
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.Abil == "Sea-Dyed Foam" {
			foams = append(foams, ae.Info.FlatDmg)
		}
	}, "test-ohc-foam-dmg")

	// first Foam: appears at f1, explodes at f181, next Foam possible after f211
	advanceTo(c, 1)
	heal(c, 1000)
	advanceTo(c, 190)
	if len(foams) != 1 || math.Abs(foams[0]-900) > 1e-6 {
		t.Fatalf("expected the first Foam to deal 900, got %v", foams)
	}

	advanceTo(c, 200)
	heal(c, 1000)
	if c.Flags.Custom["OHCActiveChar"] != -1 {
		t.Fatalf("expected no Foam to be active at f200")
	}
	if s.bubbleHealStacks != 0 {
		t.Errorf("expected healing done with no Foam active to be dropped, got %v accumulated", s.bubbleHealStacks)
	}

	// second Foam: only the healing done while it exists counts
	advanceTo(c, 220)
	heal(c, 1000)
	advanceTo(c, 410)
	if len(foams) != 2 {
		t.Fatalf("expected two Foam explosions, got %v", foams)
	}
	if math.Abs(foams[1]-900) > 1e-6 {
		t.Errorf("expected the second Foam to deal 900 (90%% of the 1000 healed while it was active), got %v", foams[1])
	}
}
