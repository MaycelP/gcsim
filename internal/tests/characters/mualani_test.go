package characters

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"

	_ "github.com/genshinsim/gcsim/internal/characters/mualani"
)

func mualaniSetup(t *testing.T, cons int) (*core.Core, *character.CharWrapper) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Mualani, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Talents = info.TalentProfile{Attack: 9, Skill: 9, Burst: 9}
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
	return c, c.Player.ByIndex(idx)
}

// mualaniExec executes the action and waits until the next one can be queued.
func mualaniExec(t *testing.T, c *core.Core, a action.Action) {
	t.Helper()
	for {
		err := c.Player.Exec(a, keys.Mualani, nil)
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

func mualaniNightsoulPoints(t *testing.T, char *character.CharWrapper) float64 {
	t.Helper()
	v, err := char.Condition([]string{"nightsoul", "points"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return v.(float64)
}

// A1: only a Surging Bite (3 Wave Momentum stacks) generates a Puffer.
func TestMualaniA1OnlySurgingBiteGeneratesPuffer(t *testing.T) {
	c, char := mualaniSetup(t, 0)

	biteHits := 0
	pointsAtHit := 0.0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if strings.HasPrefix(ae.Info.Abil, "Sharky's Bite") {
			biteHits++
			pointsAtHit = mualaniNightsoulPoints(t, char)
		}
	}, "mualani-bite")

	mualaniExec(t, c, action.ActionSkill)
	// stand still so Nightsoul points are well below max and a restore would show
	for range 150 {
		advanceCoreFrame(c)
	}
	mualaniExec(t, c, action.ActionAttack)
	for f := 0; biteHits == 0 && f < 300; f++ {
		advanceCoreFrame(c)
	}
	for range 40 {
		advanceCoreFrame(c)
	}

	if biteHits != 1 {
		t.Fatalf("expected 1 Sharky's Bite hit, got %v", biteHits)
	}
	if got := mualaniNightsoulPoints(t, char); got > pointsAtHit {
		t.Errorf("expected no Nightsoul points restored after a non-Surging bite, points went from %v to %v", pointsAtHit, got)
	}
}

// C1: a Sharky's Bite that is not a Surging Bite deals only its base DMG.
func TestMualaniC1OnlySurgingBite(t *testing.T) {
	c, char := mualaniSetup(t, 1)

	// Lv9 Sharky's Bite Base DMG (Max HP)
	const biteLv9 = 0.14756
	var ratios []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if strings.HasPrefix(ae.Info.Abil, "Sharky's Bite") {
			ratios = append(ratios, ae.Info.FlatDmg/char.MaxHP())
		}
	}, "mualani-bite")

	mualaniExec(t, c, action.ActionSkill)
	mualaniExec(t, c, action.ActionAttack)
	for f := 0; len(ratios) == 0 && f < 300; f++ {
		advanceCoreFrame(c)
	}

	if len(ratios) != 1 {
		t.Fatalf("expected 1 Sharky's Bite hit, got %v", len(ratios))
	}
	if math.Abs(ratios[0]-biteLv9) > 1e-4 {
		t.Errorf("expected a 0 momentum bite to deal %v Max HP (no C1 bonus), got %v", biteLv9, ratios[0])
	}
}

// A4: each Wavechaser's Exploits stack lasts 20s and adds 15% Max HP to Boomsharka-laka.
func TestMualaniA4StacksExpire(t *testing.T) {
	// Lv9 Boomsharka-laka Skill DMG (Max HP)
	const burstLv9 = 0.993466
	cases := []struct {
		name  string
		delay int
		want  float64
	}{
		{"expired", 25 * 60, burstLv9},
		{"active", 10 * 60, burstLv9 + 0.15},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, char := mualaniSetup(t, 0)
			c.QueueParticle("system", 1000, attributes.NoElement, 0)
			advanceCoreFrame(c)

			var ratios []float64
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				ae, ok := args[1].(*info.AttackEvent)
				if !ok {
					return
				}
				if ae.Info.Abil == "Boomsharka-laka" {
					ratios = append(ratios, ae.Info.FlatDmg/char.MaxHP())
				}
			}, "mualani-burst")

			c.Events.Emit(event.OnNightsoulBurst)
			for range tc.delay {
				advanceCoreFrame(c)
			}
			mualaniExec(t, c, action.ActionBurst)
			for f := 0; len(ratios) == 0 && f < 300; f++ {
				advanceCoreFrame(c)
			}

			if len(ratios) != 1 {
				t.Fatalf("expected 1 Boomsharka-laka hit, got %v", len(ratios))
			}
			if math.Abs(ratios[0]-tc.want) > 1e-4 {
				t.Errorf("expected Boomsharka-laka to deal %v Max HP, got %v", tc.want, ratios[0])
			}
		})
	}
}
