package characters

import (
	"errors"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"

	_ "github.com/genshinsim/gcsim/internal/characters/mavuika"
)

func mavuikaSetup(t *testing.T, cons int, talents info.TalentProfile) (*core.Core, []*enemy.Enemy, int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Mavuika, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Talents = talents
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
	return c, trg, idx
}

// mavuikaExec executes the action and waits until the next one can be queued.
func mavuikaExec(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	for {
		err := c.Player.Exec(a, keys.Mavuika, p)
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

// The Flamestrider Normal Attacks scale with the Elemental Skill level.
func TestMavuikaFlamestriderNormalScalesWithSkillLevel(t *testing.T) {
	c, _, _ := mavuikaSetup(t, 0, info.TalentProfile{Attack: 1, Skill: 9, Burst: 9})

	// Lv9 Flamestrider Normal Attack 1-Hit DMG
	const want = 1.052075
	var got []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Flamestrider Normal 0" {
			got = append(got, ae.Info.Mult)
		}
	}, "mavuika-bike-na")

	mavuikaExec(t, c, action.ActionSkill, map[string]int{"hold": 1})
	mavuikaExec(t, c, action.ActionAttack, nil)
	for range 120 {
		advanceCoreFrame(c)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 Flamestrider Normal 0 hit, got %v", len(got))
	}
	if math.Abs(got[0]-want) > 1e-6 {
		t.Errorf("expected Flamestrider Normal 0 mult %v (Lv9 skill), got %v", want, got[0])
	}
}

// C2: the Ring of Searing Radiance decreases DEF, also right after tapping the Skill.
func TestMavuikaC2RingShredAfterTap(t *testing.T) {
	c, trg, _ := mavuikaSetup(t, 2, info.TalentProfile{Attack: 9, Skill: 9, Burst: 9})

	mavuikaExec(t, c, action.ActionSkill, nil)
	for range 120 {
		advanceCoreFrame(c)
	}

	if !trg[0].DefModIsActive("mavuika-c2") {
		t.Errorf("expected C2 DEF shred to be active while the Ring of Searing Radiance is out")
	}
}

// C6: the Flamestrider's Scorching Ring shreds DEF only during Nightsoul's Blessing.
func TestMavuikaC6ShredFollowsBlessing(t *testing.T) {
	t.Run("bike", func(t *testing.T) {
		c, trg, _ := mavuikaSetup(t, 6, info.TalentProfile{Attack: 9, Skill: 9, Burst: 9})
		mavuikaExec(t, c, action.ActionSkill, map[string]int{"hold": 1})
		for range 60 {
			advanceCoreFrame(c)
		}
		if !trg[0].DefModIsActive("mavuika-c2") {
			t.Errorf("expected C6 DEF shred to be active while riding the Flamestrider")
		}
	})
	t.Run("blessing end", func(t *testing.T) {
		c, trg, idx := mavuikaSetup(t, 6, info.TalentProfile{Attack: 9, Skill: 9, Burst: 9})
		mavuikaExec(t, c, action.ActionSkill, nil)
		char := c.Player.ByIndex(idx)
		for f := 0; ; f++ {
			if f > 60*60 {
				t.Fatalf("Nightsoul's Blessing did not end within 60s")
			}
			v, err := char.Condition([]string{"nightsoul", "state"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !v.(bool) {
				break
			}
			advanceCoreFrame(c)
		}
		for range 120 {
			advanceCoreFrame(c)
		}
		if trg[0].DefModIsActive("mavuika-c2") {
			t.Errorf("expected DEF shred to end after Nightsoul's Blessing ended")
		}
	})
}

// C6: the Scorching Ring deals 500% of ATK once every 3s.
func TestMavuikaC6ScorchingRingMult(t *testing.T) {
	c, _, _ := mavuikaSetup(t, 6, info.TalentProfile{Attack: 9, Skill: 9, Burst: 9})

	var got []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Rings of Searing Radiance (C6)" {
			got = append(got, ae.Info.Mult)
		}
	}, "mavuika-c6-ring")

	mavuikaExec(t, c, action.ActionSkill, map[string]int{"hold": 1})
	for range 240 {
		advanceCoreFrame(c)
	}

	if len(got) == 0 {
		t.Fatalf("expected a Rings of Searing Radiance (C6) hit, got none")
	}
	for _, m := range got {
		if m != 5.0 {
			t.Errorf("expected C6 Scorching Ring mult 5.0, got %v", m)
		}
	}
}

// mavuikaPlungeHits plunges from a Xianyun-style airborne state and returns the hits.
func mavuikaPlungeHits(t *testing.T, c *core.Core, plunge action.Action) []info.AttackInfo {
	t.Helper()
	var got []info.AttackInfo
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.AttackTag == attacks.AttackTagPlunge {
			got = append(got, ae.Info)
		}
	}, "mavuika-plunge-hits")

	// set directly: only Mavuika's own plunge branch is under test
	if err := c.Player.SetAirborne(player.AirborneXianyun); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	mavuikaExec(t, c, plunge, nil)
	for range 120 {
		advanceCoreFrame(c)
	}
	return got
}

// A weapon infusion must not change the element of the Flamestrider plunge.
func TestMavuikaFlamestriderPlungeIgnoresInfusion(t *testing.T) {
	cases := []struct {
		name   string
		plunge action.Action
	}{
		{"low plunge", action.ActionLowPlunge},
		{"high plunge", action.ActionHighPlunge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _, idx := mavuikaSetup(t, 0, info.TalentProfile{Attack: 9, Skill: 9, Burst: 9})
			// hold: Flamestrider
			mavuikaExec(t, c, action.ActionSkill, map[string]int{"hold": 1})
			c.Player.AddWeaponInfuse(
				idx,
				"test-cryo-infusion",
				attributes.Cryo,
				600,
				true,
				attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
			)

			got := mavuikaPlungeHits(t, c, tc.plunge)
			if len(got) != 1 {
				t.Fatalf("expected 1 plunge hit, got %v", len(got))
			}
			if got[0].Abil != "Flamestrider Plunge" {
				t.Fatalf("expected a Flamestrider Plunge, got %q", got[0].Abil)
			}
			if got[0].Element != attributes.Pyro {
				t.Errorf("expected the Flamestrider Plunge to stay pyro under a cryo infusion, got %v", got[0].Element)
			}
		})
	}
}

// Only the Hold form converts her attacks: with the Ring out the plunge is physical.
func TestMavuikaRingPlungeIsNotFlamestriderPlunge(t *testing.T) {
	cases := []struct {
		name   string
		plunge action.Action
		abil   string
	}{
		{"low plunge", action.ActionLowPlunge, "Low Plunge"},
		{"high plunge", action.ActionHighPlunge, "High Plunge"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _, _ := mavuikaSetup(t, 0, info.TalentProfile{Attack: 9, Skill: 9, Burst: 9})
			// tap: Ring of Searing Radiance
			mavuikaExec(t, c, action.ActionSkill, nil)

			got := mavuikaPlungeHits(t, c, tc.plunge)
			if len(got) != 1 {
				t.Fatalf("expected 1 plunge hit, got %v", len(got))
			}
			if got[0].Abil != tc.abil {
				t.Errorf("expected %q with the Ring out, got %q", tc.abil, got[0].Abil)
			}
			if got[0].Element != attributes.Physical {
				t.Errorf("expected a physical plunge with the Ring out, got %v", got[0].Element)
			}
		})
	}
}
