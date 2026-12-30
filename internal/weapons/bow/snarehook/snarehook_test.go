package snarehook

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/internal/template/dendrocore"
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
	testhelper.RegisterTestWeapon()
}

const emKey = "snarehook-em"

// Hyperbloom and Burgeon, triggered on a Dendro Core, must grant the buff too.
func TestSnareHookTriggersOnDendroCoreReactions(t *testing.T) {
	tests := []struct {
		name string
		ele  attributes.Element
		evt  event.Event
	}{
		{"hyperbloom", attributes.Electro, event.OnHyperbloom},
		{"burgeon", attributes.Pyro, event.OnBurgeon},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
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

			// char 0 makes the Dendro Core, char 1 holds Snare Hook (R1)
			_, err = c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
			if err != nil {
				t.Fatalf("error adding character: %v", err)
			}
			p := testhelper.DefaultProfile(testhelper.TestCharKey, keys.SnareHook)
			p.Weapon.Refine = 1
			wielder, err := c.AddChar(p)
			if err != nil {
				t.Fatalf("error adding character: %v", err)
			}
			c.Player.SetActive(0)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			char := c.Player.ByIndex(wielder)
			baseEM := char.Stat(attributes.EM)

			advance := func(n int) {
				for range n {
					c.F++
					c.Tick()
				}
			}

			triggered := 0
			c.Events.Subscribe(tc.evt, func(args ...any) {
				if args[1].(*info.AttackEvent).Info.ActorIndex == wielder {
					triggered++
				}
			}, "snarehook-test")

			c.QueueAttackEvent(&info.AttackEvent{
				Info:    info.AttackInfo{ActorIndex: 0, Element: attributes.Dendro, Durability: 25},
				Pattern: combat.NewSingleTargetHit(trg.Key()),
			}, 0)
			advance(1)
			c.QueueAttackEvent(&info.AttackEvent{
				Info:    info.AttackInfo{ActorIndex: 0, Element: attributes.Hydro, Durability: 50},
				Pattern: combat.NewSingleTargetHit(trg.Key()),
			}, 0)
			advance(dendrocore.Delay + 1)
			if c.Combat.GadgetCount() != 1 {
				t.Fatalf("expected 1 dendro core, got %v", c.Combat.GadgetCount())
			}
			if char.StatModIsActive(emKey) {
				t.Fatalf("snare hook buff active before the wielder caused any reaction")
			}

			// the wielder hits only the core: no reaction on the enemy itself
			c.QueueAttackEvent(&info.AttackEvent{
				Info:    info.AttackInfo{ActorIndex: wielder, Element: tc.ele, Durability: 25},
				Pattern: combat.NewSingleTargetHit(c.Combat.Gadget(0).Key()),
			}, 0)
			advance(1)

			if triggered != 1 {
				t.Fatalf("expected the wielder to trigger 1 %v, got %v", tc.name, triggered)
			}
			if !char.StatModIsActive(emKey) {
				t.Errorf("expected snare hook EM buff after the wielder caused %v, but it is not active", tc.name)
			}
			if got := char.Stat(attributes.EM) - baseEM; math.Abs(got-60) > 1e-9 {
				t.Errorf("expected +60 EM after the wielder caused %v, got %v", tc.name, got)
			}
		})
	}
}
