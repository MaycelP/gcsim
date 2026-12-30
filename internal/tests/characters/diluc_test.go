package characters

import (
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/diluc"
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// dilucExecWhenReady advances the core until the action can be used, uses it
// and returns the frame it was used on.
func dilucExecWhenReady(t *testing.T, c *core.Core, a action.Action) int {
	t.Helper()
	p := make(map[string]int)
	for range 1000 {
		if c.Player.ReadyCheck(a, keys.Diluc, p) == nil {
			if err := c.Player.Exec(a, keys.Diluc, p); err != nil {
				t.Fatalf("error executing %v: %v", a, err)
			}
			return c.F
		}
		advanceCoreFrame(c)
	}
	t.Fatalf("%v never became ready", a)
	return 0
}

// C6: the first Normal Attack right after the skill must be sped up too.
func TestDilucC6SpeedsUpFirstNormalAttackAfterSkill(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	// out of reach, so no hit adds hitlag to the measured animation
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 100, Y: 100, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Diluc, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)

	dilucExecWhenReady(t, c, action.ActionSkill)
	start := dilucExecWhenReady(t, c, action.ActionAttack)
	end := dilucExecWhenReady(t, c, action.ActionAttack)

	// Diluc N1 -> N2 takes 32 frames without ATK SPD
	expected := frames.AtkSpdAdjust(32, 0.3)
	if end-start != expected {
		t.Errorf("expected N1 -> N2 right after the skill to take %v frames with C6, got %v", expected, end-start)
	}
}

// dilucNormalAfter has C6 Diluc use two Normal Attacks, then the given steps
// ("skill", "dash", "wait" or "swap" out and back in) and one more Normal
// Attack. It returns the name of that last Normal Attack hit.
func dilucNormalAfter(t *testing.T, steps ...string) string {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Diluc, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	if _, err := c.AddChar(prof); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)

	last := ""
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex == 0 && ae.Info.AttackTag == attacks.AttackTagNormal {
			last = ae.Info.Abil
		}
	}, "test-diluc-normals")

	swapTo := func(k keys.Char, idx int) {
		p := make(map[string]int)
		for range 1000 {
			if c.Player.Active() == idx {
				return
			}
			if c.Player.ReadyCheck(action.ActionSwap, k, p) == nil {
				if err := c.Player.Exec(action.ActionSwap, k, p); err != nil {
					t.Fatalf("error executing swap: %v", err)
				}
			}
			advanceCoreFrame(c)
		}
		t.Fatalf("swap to %v never happened", k)
	}

	dilucExecWhenReady(t, c, action.ActionAttack)
	dilucExecWhenReady(t, c, action.ActionAttack)
	for _, step := range steps {
		switch step {
		case "skill":
			dilucExecWhenReady(t, c, action.ActionSkill)
		case "dash":
			dilucExecWhenReady(t, c, action.ActionDash)
		case "wait":
			// longer than the 1st and 2nd skill animations, shorter than the 4s recast window
			for range 60 {
				advanceCoreFrame(c)
			}
		case "swap":
			swapTo(keys.Bennett, 1)
			for range 120 {
				advanceCoreFrame(c)
			}
			swapTo(keys.Diluc, 0)
		default:
			t.Fatalf("unknown step %v", step)
		}
	}
	dilucExecWhenReady(t, c, action.ActionAttack)
	for range 80 {
		advanceCoreFrame(c)
	}
	return last
}

// C6: "Searing Onslaught will not interrupt the Normal Attack combo."
func TestDilucC6SkillKeepsNormalAttackCombo(t *testing.T) {
	for _, steps := range [][]string{
		{"skill"},
		{"skill", "skill"},
		{"wait", "skill"},
		// C4 rewards waiting between the casts
		{"skill", "wait", "skill"},
		{"skill", "wait", "skill", "skill"},
	} {
		if got := dilucNormalAfter(t, steps...); got != "Normal 2" {
			t.Errorf("expected N1, N2, %v to continue with the 3rd Normal Attack (Normal 2), got %q", steps, got)
		}
	}
}

// A combo ended by something else is not resumed by a later skill.
func TestDilucC6SkillDoesNotResumeEndedCombo(t *testing.T) {
	for _, steps := range [][]string{
		{"swap", "skill"},
		{"dash", "skill"},
		{"skill", "dash", "skill"},
	} {
		if got := dilucNormalAfter(t, steps...); got != "Normal 0" {
			t.Errorf("expected N1, N2, %v to continue with the 1st Normal Attack (Normal 0), got %q", steps, got)
		}
	}
}
