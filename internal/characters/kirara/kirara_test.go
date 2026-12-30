package kirara

import (
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

func makeKirara(t *testing.T, cons, enemyCount int) (*core.Core, *char, []*enemy.Enemy) {
	t.Helper()
	c, err := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	enemies := make([]*enemy.Enemy, 0, enemyCount)
	for range enemyCount {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    info.Coord{X: 0, Y: 0, R: 1},
		})
		c.Combat.AddEnemy(e)
		enemies = append(enemies, e)
	}
	if enemyCount > 0 {
		c.Combat.DefaultTarget = enemies[0].Key()
	}
	prof := testhelper.DefaultProfile(keys.Kirara, testhelper.TestWeaponKey)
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
		t.Fatalf("character is not kirara")
	}
	return c, k, enemies
}

func advanceFrames(c *core.Core, n int) {
	for range n {
		c.F++
		c.Tick()
	}
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) <= 0.0001
}

// C6 gives an All Elemental DMG Bonus: Physical DMG Bonus must not change.
func TestKiraraC6NoPhysicalBonus(t *testing.T) {
	_, k, _ := makeKirara(t, 6, 0)

	physBefore := k.Stat(attributes.PhyP)
	dendroBefore := k.Stat(attributes.DendroP)
	k.c6()
	if !k.StatModIsActive(c6Status) {
		t.Fatalf("expected %v to be active", c6Status)
	}
	for _, ele := range []attributes.Stat{
		attributes.PyroP,
		attributes.HydroP,
		attributes.CryoP,
		attributes.ElectroP,
		attributes.AnemoP,
		attributes.GeoP,
		attributes.DendroP,
	} {
		if got := k.c6Buff[ele]; !almostEqual(got, 0.12) {
			t.Errorf("expected C6 to give 12%% %v, got %v", ele, got)
		}
	}
	if got := k.Stat(attributes.DendroP) - dendroBefore; !almostEqual(got, 0.12) {
		t.Errorf("expected C6 to add 12%% Dendro DMG Bonus, got %v", got)
	}
	if got := k.Stat(attributes.PhyP) - physBefore; !almostEqual(got, 0) {
		t.Errorf("expected C6 to add no Physical DMG Bonus, got %v", got)
	}
}

// A1: one stack per opponent hit every 0.5s, max 3.
func TestKiraraA1CooldownIsPerOpponent(t *testing.T) {
	c, k, enemies := makeKirara(t, 0, 3)

	// one parcel impact that hits three opponents on the same frame
	for _, e := range enemies {
		k.a1StackGain(info.AttackCB{Target: e})
	}
	if k.a1Stacks != 3 {
		t.Errorf("expected 3 stacks from hitting 3 opponents at once, got %v", k.a1Stacks)
	}

	// the same opponent cannot give another stack inside 0.5s
	k.a1Stacks = 0
	k.a1StackGain(info.AttackCB{Target: enemies[0]})
	advanceFrames(c, 10)
	k.a1StackGain(info.AttackCB{Target: enemies[0]})
	if k.a1Stacks != 0 {
		t.Errorf("expected no stack from an opponent hit again inside 0.5s, got %v", k.a1Stacks)
	}

	// but it can once 0.5s have passed
	advanceFrames(c, 21)
	k.a1StackGain(info.AttackCB{Target: enemies[0]})
	if k.a1Stacks != 1 {
		t.Errorf("expected 1 stack from an opponent hit again after 0.5s, got %v", k.a1Stacks)
	}
}
