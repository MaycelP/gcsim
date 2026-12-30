package characters

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"

	_ "github.com/genshinsim/gcsim/internal/characters/mizuki"
)

const (
	mizukiActivationAbil = "Aisa Utamakura Pilgrimage"
	mizukiCloudAbil      = "Dreamdrifter Continuous Attack"
)

func mizukiSetup(t *testing.T, cons int, params map[string]int) (*core.Core, int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.YumemizukiMizuki, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Stats[attributes.EM] = 300
	for k, v := range params {
		prof.Params[k] = v
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	return c, idx
}

// mizukiExec executes the action and waits until the next one can be queued.
func mizukiExec(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	for {
		err := c.Player.Exec(a, keys.YumemizukiMizuki, p)
		if err == nil {
			break
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	for !c.Player.CanQueueNextAction() {
		advanceCoreFrame(c)
	}
}

// mizukiApplyPyro puts a Pyro aura on every enemy so that her Anemo hits Swirl.
func mizukiApplyPyro(c *core.Core, idx int) {
	c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: idx,
			Abil:       "test pyro aura",
			Element:    attributes.Pyro,
			Durability: 100,
		},
		Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
	}, 0)
	advanceCoreFrame(c)
}

type mizukiHit struct {
	abil    string
	tag     attacks.AttackTag
	flatDmg float64
	mult    float64
}

// mizukiRecordHits records every hit Mizuki lands on an enemy.
func mizukiRecordHits(c *core.Core, idx int) *[]mizukiHit {
	hits := &[]mizukiHit{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.ActorIndex != idx {
			return
		}
		*hits = append(*hits, mizukiHit{
			abil:    ae.Info.Abil,
			tag:     ae.Info.AttackTag,
			flatDmg: ae.Info.FlatDmg,
			mult:    ae.Info.Mult,
		})
	}, "mizuki-test-hits")
	return hits
}

func mizukiHitsByAbil(hits []mizukiHit, abil string) []mizukiHit {
	var out []mizukiHit
	for _, h := range hits {
		if h.abil == abil {
			out = append(out, h)
		}
	}
	return out
}

func mizukiCountSwirls(hits []mizukiHit) int {
	n := 0
	for _, h := range hits {
		if h.tag == attacks.AttackTagSwirlPyro {
			n++
		}
	}
	return n
}

// A Swirl in the Dreamdrifter state boosts the next Dreamdrifter Continuous Attack.
func TestMizukiRevelationSwirlInDreamdrifter(t *testing.T) {
	c, idx := mizukiSetup(t, 0, nil)
	hits := mizukiRecordHits(c, idx)
	mizukiApplyPyro(c, idx)

	// the activation hit Swirls while in the Dreamdrifter state
	mizukiExec(t, c, action.ActionSkill, nil)
	for range 120 {
		advanceCoreFrame(c)
	}

	activation := mizukiHitsByAbil(*hits, mizukiActivationAbil)
	if len(activation) != 1 {
		t.Fatalf("expected 1 activation hit, got %v", len(activation))
	}
	if activation[0].flatDmg != 0 {
		t.Errorf("expected no bonus on the activation hit, got flat dmg %v", activation[0].flatDmg)
	}
	clouds := mizukiHitsByAbil(*hits, mizukiCloudAbil)
	if len(clouds) == 0 {
		t.Fatalf("expected a Dreamdrifter Continuous Attack hit, got none")
	}
	want := 10 * c.Player.ByIndex(idx).Stat(attributes.EM)
	if math.Abs(clouds[0].flatDmg-want) > 1e-6 {
		t.Errorf("expected the first Continuous Attack after the Swirl to gain %v flat dmg, got %v", want, clouds[0].flatDmg)
	}
}

// A Swirl outside the state boosts nothing.
func TestMizukiRevelationSwirlOutsideDreamdrifter(t *testing.T) {
	c, idx := mizukiSetup(t, 0, nil)
	hits := mizukiRecordHits(c, idx)
	mizukiApplyPyro(c, idx)

	mizukiExec(t, c, action.ActionAttack, nil)
	for range 60 {
		advanceCoreFrame(c)
	}
	if mizukiCountSwirls(*hits) == 0 {
		t.Fatalf("expected the Normal Attack to trigger a Swirl")
	}

	mizukiExec(t, c, action.ActionSkill, nil)
	for range 10 {
		advanceCoreFrame(c)
	}
	activation := mizukiHitsByAbil(*hits, mizukiActivationAbil)
	if len(activation) != 1 {
		t.Fatalf("expected 1 activation hit, got %v", len(activation))
	}
	if activation[0].flatDmg != 0 {
		t.Errorf("expected no bonus from a Swirl outside the Dreamdrifter state, got flat dmg %v on the activation hit", activation[0].flatDmg)
	}
}

// An unused boost does not carry into the next Dreamdrifter state.
func TestMizukiRevelationDoesNotCarryToNextDreamdrifter(t *testing.T) {
	c, idx := mizukiSetup(t, 0, nil)
	hits := mizukiRecordHits(c, idx)
	mizukiApplyPyro(c, idx)

	// skip_ticks delays the first Continuous Attack so the state ends before the boost is used
	mizukiExec(t, c, action.ActionSkill, map[string]int{"skip_ticks": 8})
	mizukiExec(t, c, action.ActionSkill, nil) // end the Dreamdrifter state
	if mizukiCountSwirls(*hits) == 0 {
		t.Fatalf("expected the activation hit to trigger a Swirl")
	}
	if n := len(mizukiHitsByAbil(*hits, mizukiCloudAbil)); n != 0 {
		t.Fatalf("expected no Continuous Attack in the first state, got %v", n)
	}

	// wait for the skill CD and for the Pyro aura to be gone
	for range 20 * 60 {
		advanceCoreFrame(c)
	}
	*hits = nil

	mizukiExec(t, c, action.ActionSkill, nil)
	for range 120 {
		advanceCoreFrame(c)
	}
	if n := mizukiCountSwirls(*hits); n != 0 {
		t.Fatalf("expected no Swirl in the second state, got %v", n)
	}
	activation := mizukiHitsByAbil(*hits, mizukiActivationAbil)
	clouds := mizukiHitsByAbil(*hits, mizukiCloudAbil)
	if len(activation) != 1 || len(clouds) == 0 {
		t.Fatalf("expected 1 activation hit and a Continuous Attack, got %v and %v", len(activation), len(clouds))
	}
	if activation[0].flatDmg != 0 {
		t.Errorf("expected no carried-over bonus on the activation hit, got flat dmg %v", activation[0].flatDmg)
	}
	for _, h := range clouds {
		if h.flatDmg != 0 {
			t.Errorf("expected no carried-over bonus on a Continuous Attack, got flat dmg %v", h.flatDmg)
		}
	}
}

// A Swirl right at the end of a state must not boost the next one: the boost takes 0.25s
// to arrive and a Skill CD reset (e.g. Sacrificial Fragments) allows an early recast.
func TestMizukiRevelationPendingBoostDoesNotReachNextDreamdrifter(t *testing.T) {
	const stateKey = "dreamdrifter-state"
	for _, gap := range []int{10, 13} {
		t.Run(fmt.Sprintf("recast %vf after the Swirl", gap), func(t *testing.T) {
			c, idx := mizukiSetup(t, 0, nil)
			hits := mizukiRecordHits(c, idx)
			char := c.Player.ByIndex(idx)

			// applies Pyro and Swirls it at once; no Pyro aura is left over
			swirl := func() {
				mizukiApplyPyro(c, idx)
				c.QueueAttackEvent(&info.AttackEvent{
					Info: info.AttackInfo{
						ActorIndex: idx,
						Abil:       "test swirl",
						Element:    attributes.Anemo,
						Durability: 200,
					},
					Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
				}, 0)
				advanceCoreFrame(c)
			}

			mizukiExec(t, c, action.ActionSkill, map[string]int{"travel": 0})
			// use up both A1 extensions of the state
			for range 2 {
				swirl()
				for range 160 {
					advanceCoreFrame(c)
				}
			}
			for char.StatusDuration(stateKey) > 8 {
				advanceCoreFrame(c)
			}

			// Swirl just before the state runs out
			swirl()
			if n := mizukiCountSwirls(*hits); n != 3 {
				t.Fatalf("expected 3 Swirls in the first state, got %v", n)
			}
			for range gap {
				advanceCoreFrame(c)
			}
			if char.StatusIsActive(stateKey) {
				t.Fatalf("expected the first Dreamdrifter state to be over")
			}

			*hits = nil
			char.ResetActionCooldown(action.ActionSkill)
			mizukiExec(t, c, action.ActionSkill, nil)
			for range 120 {
				advanceCoreFrame(c)
			}
			if n := mizukiCountSwirls(*hits); n != 0 {
				t.Fatalf("expected no Swirl in the second state, got %v", n)
			}
			activation := mizukiHitsByAbil(*hits, mizukiActivationAbil)
			clouds := mizukiHitsByAbil(*hits, mizukiCloudAbil)
			if len(activation) != 1 || len(clouds) == 0 {
				t.Fatalf("expected 1 activation hit and a Continuous Attack, got %v and %v", len(activation), len(clouds))
			}
			for _, h := range append(activation, clouds...) {
				if h.flatDmg != 0 {
					t.Errorf("expected no bonus from the previous state on %v, got flat dmg %v", h.abil, h.flatDmg)
				}
			}
		})
	}
}

// The C1 additional attack belongs to the upgraded C1 only.
func TestMizukiC1AdditionalAttackNeedsUpgrade(t *testing.T) {
	cases := []struct {
		name       string
		params     map[string]int
		additional int
	}{
		{"not upgraded", map[string]int{"revelation": 0}, 0},
		{"upgraded", nil, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, idx := mizukiSetup(t, 1, tc.params)
			hits := mizukiRecordHits(c, idx)
			mizukiApplyPyro(c, idx)

			mizukiExec(t, c, action.ActionSkill, nil)
			for range 90 {
				advanceCoreFrame(c)
			}

			// the C1 Swirl DMG increase itself applies with and without the upgrade
			procs := 0
			for _, h := range *hits {
				if h.tag == attacks.AttackTagSwirlPyro && strings.HasSuffix(h.abil, "(Mizuki C1)") {
					procs++
				}
			}
			if procs != 1 {
				t.Fatalf("expected 1 Swirl with the C1 DMG increase, got %v", procs)
			}

			additional := mizukiHitsByAbil(*hits, "Mizuki C1 (Anemo)")
			if len(additional) != tc.additional {
				t.Fatalf("expected %v additional C1 attack(s), got %v", tc.additional, len(additional))
			}
			for _, h := range additional {
				if h.mult != 10 {
					t.Errorf("expected the additional C1 attack at 1000%% EM, got mult %v", h.mult)
				}
			}
		})
	}
}

// Upgraded C6: each EM above 500 gives 0.04% CRIT Rate and 0.16% CRIT DMG, up to 20% and 80%.
func TestMizukiC6RevelationCritCap(t *testing.T) {
	cases := []struct {
		name string
		em   float64 // EM from artifacts, on top of her ascension EM
	}{
		{"no excess EM", 0},
		{"some excess EM", 600},
		{"capped", 3000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, trg := makeCore(1)
			prof := testhelper.DefaultProfile(keys.YumemizukiMizuki, testhelper.TestWeaponKey)
			prof.Base.Cons = 6
			prof.Stats[attributes.EM] = tc.em
			idx, err := c.AddChar(prof)
			if err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			c.Player.SetActive(idx)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.Combat.DefaultTarget = trg[0].Key()
			for range 60 {
				advanceCoreFrame(c)
			}

			char := c.Player.ByIndex(idx)
			em := char.NonExtraStat(attributes.EM)
			excess := max(em-500, 0)
			wantCR := min(excess*0.0004, 0.2)
			wantCD := min(excess*0.0016, 0.8)
			// the C6 bonus is the difference to the stats without it
			gotCR := char.Stat(attributes.CR) - char.NonExtraStat(attributes.CR)
			gotCD := char.Stat(attributes.CD) - char.NonExtraStat(attributes.CD)
			if math.Abs(gotCR-wantCR) > 1e-9 {
				t.Errorf("expected C6 CRIT Rate bonus %v at %v EM, got %v", wantCR, em, gotCR)
			}
			if math.Abs(gotCD-wantCD) > 1e-9 {
				t.Errorf("expected C6 CRIT DMG bonus %v at %v EM, got %v", wantCD, em, gotCD)
			}
		})
	}
}
