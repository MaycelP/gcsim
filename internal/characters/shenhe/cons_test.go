package shenhe

import (
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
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

func newTestShenhe(t *testing.T, cons int) (*core.Core, *char, info.Target) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)
	c.Combat.DefaultTarget = e.Key()

	prof := testhelper.DefaultProfile(keys.Shenhe, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	s, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not shenhe")
	}
	return c, s, e
}

// C2 gives Cryo CRIT DMG, so of the Stellar Swirl instances only the Cryo one gets it.
func TestC2CritDMGOnlyOnCryoStellarDamage(t *testing.T) {
	c, s, e := newTestShenhe(t, 2)
	// the C2 buff on the active character, as applied by the burst field
	s.c2(s.CharWrapper, 600)

	var gotCD float64
	seen := 0
	// subscribed after the character's own hook, so it sees the final contribution stats
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		gotCD = ae.Snapshot.Stats[attributes.CD]
		seen++
	}, "shenhe-test-contrib")

	var contrib [info.MaxChars]bool
	contrib[s.Index()] = true

	cdFor := func(ele attributes.Element) float64 {
		before := seen
		ai := info.AttackInfo{
			ActorIndex:       s.Index(),
			Abil:             "Stellar Swirl",
			Mult:             0.75,
			AttackTag:        attacks.AttackTagReactionStellarSwirl,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          ele,
			IgnoreDefPercent: 1,
		}
		c.QueueSpecialReactionAttack(contrib, e, ai, 0, 0)
		if seen != before+1 {
			t.Fatalf("expected 1 contribution for %v, got %v", ele, seen-before)
		}
		return gotCD
	}

	base := s.Stat(attributes.CD)

	if got := cdFor(attributes.Anemo); math.Abs(got-base) > 1e-9 {
		t.Errorf("Anemo Stellar Swirl hit: expected CRIT DMG %v (no Cryo CRIT DMG bonus), got %v", base, got)
	}
	if got, want := cdFor(attributes.Cryo), base+0.15; math.Abs(got-want) > 1e-9 {
		t.Errorf("Cryo Stellar Swirl explosion: expected CRIT DMG %v, got %v", want, got)
	}
}
