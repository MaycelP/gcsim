package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/baizhu"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

const (
	baizhuSkillAbil = "Universal Diagnosis"
	baizhuSkillHeal = "Universal Diagnosis Healing"
)

type baizhuSkillResult struct {
	hits  map[info.TargetKey]int // Universal Diagnosis hits per enemy
	heals []float64              // Src of every Universal Diagnosis heal received by Baizhu
}

// runBaizhuSkill casts one Universal Diagnosis and records the Sprite's hits and heals.
func runBaizhuSkill(t *testing.T, trgCount int, talents info.TalentProfile) (*core.Core, int, *baizhuSkillResult) {
	t.Helper()
	c, trg := makeCore(trgCount)
	prof := testhelper.DefaultProfile(keys.Baizhu, testhelper.TestWeaponKey)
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

	res := baizhuSkillResult{hits: make(map[info.TargetKey]int)}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == baizhuSkillAbil {
			res.hits[e.Key()]++
		}
	}, "baizhu-skill-hits")
	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		hi, ok := args[0].(*info.HealInfo)
		if !ok {
			return
		}
		if args[1].(int) != idx {
			return
		}
		if hi.Message == baizhuSkillHeal {
			res.heals = append(res.heals, hi.Src)
		}
	}, "baizhu-skill-heals")

	p := make(map[string]int)
	for {
		err := c.Player.Exec(action.ActionSkill, keys.Baizhu, p)
		if err == nil {
			break
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	// 600f covers the whole Sprite and is shorter than the 10s skill CD
	for range 600 {
		advanceCoreFrame(c)
	}
	return c, idx, &res
}

// Universal Diagnosis healing must scale with the Skill level.
func TestBaizhuSkillHealUsesSkillTalentLevel(t *testing.T) {
	c, idx, res := runBaizhuSkill(t, 1, info.TalentProfile{Attack: 1, Skill: 1, Burst: 10})
	if len(res.heals) != 1 {
		t.Fatalf("expecting 1 Universal Diagnosis heal, got %v", len(res.heals))
	}
	maxhp := c.Player.ByIndex(idx).MaxHP()
	want := 0.08*maxhp + 770.3755
	if math.Abs(res.heals[0]-want) > 1e-6 {
		t.Errorf("expecting Skill Lv1 heal %v (8%% of %v + 770.3755), got %v", want, maxhp, res.heals[0])
	}
}

// One Sprite attacks 3 times and heals once, even with several opponents in its
// hit circle. The 3 enemies overlap: 3 hits each.
func TestBaizhuSkillChainOverlappingEnemies(t *testing.T) {
	_, _, res := runBaizhuSkill(t, 3, info.TalentProfile{Attack: 1, Skill: 1, Burst: 1})
	if len(res.hits) != 3 {
		t.Errorf("expecting all 3 enemies to be hit, got %v", len(res.hits))
	}
	for k, n := range res.hits {
		if n != 3 {
			t.Errorf("expecting enemy %v to take 3 Universal Diagnosis hits, got %v", k, n)
		}
	}
	if len(res.heals) != 1 {
		t.Errorf("expecting 1 Universal Diagnosis heal, got %v", len(res.heals))
	}
}

// A new Seamless Shield generated while one is up heals the active character,
// including a C6 shield.
func TestBaizhuC6ShieldHealsWhenReplacingShield(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Baizhu, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	var healFrames []int
	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		hi, ok := args[0].(*info.HealInfo)
		if !ok {
			return
		}
		if hi.Message == "Seamless Shield Healing" {
			healFrames = append(healFrames, c.F)
		}
	}, "baizhu-shield-heals")
	spiritveins := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Spiritvein Damage" {
			spiritveins++
		}
	}, "baizhu-spiritveins")

	execWhenReady(t, c, action.ActionBurst, keys.Baizhu, nil)
	burstF := c.F
	// The Skill is used before the Burst's first refresh, so its Sprite and C2
	// Splice hits each generate a C6 shield on top of the existing one.
	const firstRefresh = 81 + 142 // first shield + refresh interval
	execWhenReady(t, c, action.ActionSkill, keys.Baizhu, nil)
	for c.F < burstF+firstRefresh-1 {
		advanceCoreFrame(c)
	}

	if spiritveins != 2 {
		t.Fatalf("expecting 2 Spiritveins from the 2 C6 shields before the first Burst refresh, got %v", spiritveins)
	}
	if len(healFrames) != 2 {
		t.Errorf("expecting 2 Seamless Shield heals from the 2 C6 shields before the first Burst refresh, got %v", len(healFrames))
	}
}

// The Burst's first shield also heals when generated on top of a C6 shield.
func TestBaizhuFirstBurstShieldHealsWhenReplacingC6Shield(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Baizhu, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	healFrames := make(map[int]bool)
	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		hi, ok := args[0].(*info.HealInfo)
		if !ok {
			return
		}
		if hi.Message == "Seamless Shield Healing" {
			healFrames[c.F] = true
		}
	}, "baizhu-shield-heals")

	// the Sprite and the C2 Splice each generate a C6 shield (152f) right away
	execWhenReady(t, c, action.ActionSkill, keys.Baizhu, nil)
	execWhenReady(t, c, action.ActionBurst, keys.Baizhu, nil)
	burstF := c.F
	for range 81 + 1 {
		advanceCoreFrame(c)
	}
	if !healFrames[burstF+81] {
		t.Errorf("expecting a Seamless Shield heal when the first Burst shield (frame %v) replaces the C6 shield, got heals at %v", burstF+81, healFrames)
	}
}
