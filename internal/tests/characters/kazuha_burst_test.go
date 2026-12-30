package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/kazuha"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The field has no deadline for absorption: an element that reaches it between
// two later ticks must still be absorbed.
func TestKazuhaBurstAbsorbWholeField(t *testing.T) {
	cases := []struct {
		name string
		// frames after the burst is used at which Pyro is applied to the enemy
		pyroAt int
	}{
		// between the 2nd and 3rd field tick
		{"pyro early in the field", 300},
		// between the 3rd and 4th field tick, two ticks still to come
		{"pyro late in the field", 400},
	}
	for _, tc := range cases {
		c, trg := makeCore(1)
		prof := testhelper.DefaultProfile(keys.KaedeharaKazuha, testhelper.TestWeaponKey)
		idx, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("%v: error adding char: %v", tc.name, err)
		}
		c.Player.SetActive(idx)
		if err := c.Init(); err != nil {
			t.Fatalf("%v: error initializing core: %v", tc.name, err)
		}
		c.Combat.DefaultTarget = trg[0].Key()
		advanceCoreFrame(c)
		c.Player.ByIndex(idx).Energy = 60

		dot := 0
		absorbDot := 0
		dotAfterPyro := 0
		pyroApplied := false
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae, ok := args[1].(*info.AttackEvent)
			if !ok {
				return
			}
			switch ae.Info.Abil {
			case "Kazuha Slash (DoT)":
				dot++
				if pyroApplied {
					dotAfterPyro++
				}
			case "Kazuha Slash (Absorb DoT)":
				if ae.Info.Element != attributes.Pyro {
					t.Errorf("%v: expected Pyro absorb DoT, got %v", tc.name, ae.Info.Element)
				}
				absorbDot++
			}
		}, "kazuha-q-absorb-count")

		if err := c.Player.Exec(action.ActionBurst, keys.KaedeharaKazuha, map[string]int{}); err != nil {
			t.Fatalf("%v: burst failed: %v", tc.name, err)
		}
		for f := 1; f <= 700; f++ {
			if f == tc.pyroAt {
				c.QueueAttack(info.AttackInfo{
					ActorIndex: idx,
					Abil:       "test pyro application",
					AttackTag:  attacks.AttackTagNone,
					ICDTag:     attacks.ICDTagNone,
					ICDGroup:   attacks.ICDGroupDefault,
					StrikeType: attacks.StrikeTypeDefault,
					Element:    attributes.Pyro,
					Durability: 50,
				}, combat.NewSingleTargetHit(trg[0].Key()), 0, 0)
				pyroApplied = true
			}
			advanceCoreFrame(c)
		}

		if dot != 5 {
			t.Errorf("%v: expected 5 field ticks, got %v", tc.name, dot)
		}
		if dotAfterPyro == 0 {
			t.Fatalf("%v: no field tick after the Pyro application, test is not valid", tc.name)
		}
		if absorbDot != dotAfterPyro {
			t.Errorf("%v: %v field ticks came after Pyro touched the field, expected as many absorb DoT hits, got %v", tc.name, dotAfterPyro, absorbDot)
		}
	}
}
