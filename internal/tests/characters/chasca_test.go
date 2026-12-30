package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/chasca"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Multitarget Fire Tap DMG must scale with the Skill talent level.
func TestChascaTapUsesSkillTalent(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Chasca, testhelper.TestWeaponKey)
	prof.Talents = info.TalentProfile{Attack: 1, Skill: 10, Burst: 10}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()

	var mults []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.AttackTag == attacks.AttackTagNormal && ae.Info.Element == attributes.Anemo {
			mults = append(mults, ae.Info.Mult)
		}
	}, "chasca-tap-mult")

	p := make(map[string]int)
	execWhenReady(t, c, action.ActionSkill, keys.Chasca, p)
	execWhenReady(t, c, action.ActionAttack, keys.Chasca, p)
	for range 100 {
		advanceCoreFrame(c)
	}

	if len(mults) != 1 {
		t.Fatalf("expected 1 Multitarget Fire Tap hit, got %v", len(mults))
	}
	// Skill Lv10 Multitarget Fire Tap DMG: 64.8%
	if math.Abs(mults[0]-0.648) > 1e-9 {
		t.Errorf("expected Multitarget Fire Tap mult 0.648 (Skill Lv10), got %v", mults[0])
	}
}

// C4: only Radiant Soulseeker Shells restore energy.
func TestChascaC4EnergyOnlyFromRadiantShells(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Chasca, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	// one Pyro teammate: 2 Radiant Soulseeker Shells and 4 Anemo Soulseeker Shells
	mate := testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)
	if _, err := c.AddChar(mate); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	radiant, anemo := 0, 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		switch {
		case ae.Info.Abil == "Soulseeker Shell":
			anemo++
		case ae.Info.AttackTag == attacks.AttackTagElementalBurst && ae.Info.Element == attributes.Pyro:
			radiant++
		}
	}, "chasca-c4-shells")

	p := make(map[string]int)
	execWhenReady(t, c, action.ActionBurst, keys.Chasca, p)
	for range 250 {
		advanceCoreFrame(c)
	}

	if radiant != 2 || anemo != 4 {
		t.Fatalf("expected 2 Radiant and 4 Anemo shell hits, got %v and %v", radiant, anemo)
	}
	energy := c.Player.ByIndex(idx).Energy
	if math.Abs(energy-3) > 1e-9 {
		t.Errorf("expected 3 energy from C4 (2 Radiant shells x 1.5), got %v", energy)
	}
}

// Multitarget Fire (Hold) with no opponent in range must not crash.
func TestChascaMultitargetFireHoldWithNoEnemyInRange(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Chasca, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	// far outside the range in which Shadowhunt Shells pick their targets
	trg[0].SetPos(info.Point{X: 0, Y: 50})

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Multitarget Fire (Hold) with no enemy in range panicked: %v", r)
		}
	}()

	p := make(map[string]int)
	execWhenReady(t, c, action.ActionSkill, keys.Chasca, p)
	execWhenReady(t, c, action.ActionAim, keys.Chasca, p)
	for range 200 {
		advanceCoreFrame(c)
	}
}

// The 3rd shot lands two hits (14 and 20 frames plus arrow travel), the 4th
// three hits.
func TestChascaNormalAttackHitCountAndTiming(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Chasca, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()

	hits := make(map[string][]int)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.AttackTag == attacks.AttackTagNormal {
			hits[ae.Info.Abil] = append(hits[ae.Info.Abil], c.F)
		}
	}, "chasca-normal-hits")

	const travel = 10
	p := map[string]int{"travel": travel}
	n3Start := 0
	for i := range 4 {
		execWhenReady(t, c, action.ActionAttack, keys.Chasca, p)
		if i == 2 {
			n3Start = c.F
		}
	}
	for range 150 {
		advanceCoreFrame(c)
	}

	n3 := hits["Normal 2"]
	if len(n3) != 2 {
		t.Fatalf("expected 2 hits from the 3rd normal attack, got %v", len(n3))
	}
	// N3 follows N2, so there is no windup: hits land at 14 and 20 frames, plus travel
	if n3[0]-n3Start != 14+travel || n3[1]-n3Start != 20+travel {
		t.Errorf("expected the 3rd normal attack to hit %v and %v frames after it starts, got %v and %v",
			14+travel, 20+travel, n3[0]-n3Start, n3[1]-n3Start)
	}
	if n4 := hits["Normal 3"]; len(n4) != 3 {
		t.Errorf("expected 3 hits from the 4th normal attack (4-Hit DMG x3), got %v", len(n4))
	}
}
