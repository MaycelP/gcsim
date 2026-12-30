package magicguide

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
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

// dmgBonusAgainstAura returns the DMG% an R5 Magic Guide adds to a physical hit on an
// enemy with the aura.
func dmgBonusAgainstAura(t *testing.T, aura attributes.Element) float64 {
	t.Helper()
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

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.MagicGuide)
	prof.Weapon.Refine = 5
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}

	const probe = "probe"
	got := math.NaN()
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.Abil == probe {
			got = ae.Snapshot.Stats[attributes.DmgP]
		}
	}, "magic-guide-test")

	if aura != attributes.NoElement {
		c.QueueAttackEvent(&info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				Abil:       "aura",
				Element:    aura,
				Durability: 25,
			},
			Pattern: combat.NewSingleTargetHit(trg.Key()),
		}, 0)
		c.F++
		c.Tick()
		if !trg.AuraContains(aura) {
			t.Fatalf("expected the enemy to carry a %v aura, got %v", aura, trg.ActiveAuraString())
		}
	}

	c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: idx,
			Abil:       probe,
			Element:    attributes.Physical,
		},
		Pattern: combat.NewSingleTargetHit(trg.Key()),
	}, 0)
	c.F++
	c.Tick()

	if math.IsNaN(got) {
		t.Fatalf("the probe hit never landed")
	}
	return got
}

// The bonus applies against Hydro or Electro (24% at R5), not Cryo or Pyro.
func TestMagicGuideBonusOnlyAgainstHydroOrElectro(t *testing.T) {
	cases := []struct {
		aura attributes.Element
		want float64
	}{
		{attributes.NoElement, 0},
		{attributes.Hydro, 0.24},
		{attributes.Electro, 0.24},
		{attributes.Cryo, 0},
		{attributes.Pyro, 0},
	}
	for _, tc := range cases {
		got := dmgBonusAgainstAura(t, tc.aura)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("R5 Magic Guide against a %v aura: expected dmg%% %v, got %v", tc.aura, tc.want, got)
		}
	}
}
