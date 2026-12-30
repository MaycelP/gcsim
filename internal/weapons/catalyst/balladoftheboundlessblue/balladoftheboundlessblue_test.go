package balladoftheboundlessblue

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
}

// Azure Skies: only Normal or Charged Attack hits grant a stack.
func TestBalladStacksOnlyFromNormalOrChargedHits(t *testing.T) {
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.BalladOfTheBoundlessBlue)
	prof.Weapon.Refine = 5
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}

	// DMG% each hit was dealt with, in order
	var seen []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		seen = append(seen, ae.Snapshot.Stats[attributes.DmgP])
	}, "ballad-test")

	// one hit with the given tag, then 30 frames (0.5s) so the 0.3s ICD is over
	hit := func(tag attacks.AttackTag) float64 {
		n := len(seen)
		c.QueueAttackEvent(&info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				AttackTag:  tag,
				Element:    attributes.Physical,
			},
			Pattern: combat.NewSingleTargetHit(trg.Key()),
		}, 0)
		for range 30 {
			c.F++
			c.Tick()
		}
		if len(seen) != n+1 {
			t.Fatalf("expected exactly one hit to land, got %v", len(seen)-n)
		}
		return seen[n]
	}
	check := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%v: expected dmg%% %v, got %v", what, want, got)
		}
	}

	check("first Normal Attack hit (no stacks yet)", hit(attacks.AttackTagNormal), 0)
	// Skill and Burst hits get no bonus and add no stack
	check("Elemental Skill hit", hit(attacks.AttackTagElementalArt), 0)
	check("Elemental Burst hit", hit(attacks.AttackTagElementalBurst), 0)
	check("Normal Attack hit after 1 Normal hit, 1 Skill hit and 1 Burst hit (1 stack)", hit(attacks.AttackTagNormal), 0.16)
	check("Charged Attack hit after 2 Normal hits (2 stacks)", hit(attacks.AttackTagExtra), 0.24)
	check("Normal Attack hit after 2 Normal hits and 1 Charged hit (3 stacks)", hit(attacks.AttackTagNormal), 0.48)
	check("Normal Attack hit at the 3-stack cap", hit(attacks.AttackTagNormal), 0.48)
}
