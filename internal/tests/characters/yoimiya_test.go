package characters

import (
	"math"
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/yoimiya"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// yoimiyaA4Run returns the teammate's A4 ATK% gain and whether A1 stacks were active
// at the burst cast, waitFrames after building them.
func yoimiyaA4Run(t *testing.T, waitFrames int) (float64, bool) {
	t.Helper()
	c, trg := makeCore(1)
	yoi := testhelper.DefaultProfile(keys.Yoimiya, testhelper.TestWeaponKey)
	idx, err := c.AddChar(yoi)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	mate := c.Player.Chars()[1]
	base := mate.Stat(attributes.ATKP)

	execWhenReady(t, c, action.ActionSkill, keys.Yoimiya, nil)
	for range 5 {
		execWhenReady(t, c, action.ActionAttack, keys.Yoimiya, nil)
	}
	for range waitFrames {
		advanceCoreFrame(c)
	}
	yc := c.Player.ByIndex(idx)
	yc.AddEnergy("test", 1000)
	execWhenReady(t, c, action.ActionBurst, keys.Yoimiya, nil)
	a1Active := yc.StatModIsActive("yoimiya-a1")
	for range 120 {
		advanceCoreFrame(c)
	}
	return mate.Stat(attributes.ATKP) - base, a1Active
}

// A4: expired A1 stacks add nothing to the flat 10%.
func TestYoimiyaA4IgnoresExpiredA1Stacks(t *testing.T) {
	gain, a1Active := yoimiyaA4Run(t, 300)
	if a1Active {
		t.Fatal("expected the A1 stacks to have expired before the burst")
	}
	if math.Abs(gain-0.1) > 1e-9 {
		t.Errorf("expected teammate ATK%% bonus 0.1 with no A1 stacks, got %v", gain)
	}
}

// With A1 stacks active at cast, each stack adds 1% on top of the 10%.
func TestYoimiyaA4CountsActiveA1Stacks(t *testing.T) {
	gain, a1Active := yoimiyaA4Run(t, 0)
	if !a1Active {
		t.Fatal("expected the A1 stacks to be active at the burst")
	}
	if gain <= 0.1+1e-9 {
		t.Errorf("expected teammate ATK%% bonus above 0.1 with A1 stacks, got %v", gain)
	}
}

// yoimiyaKindlingRun fires a hold=4 aimed shot and counts Kindling and Aimed Shot hits.
func yoimiyaKindlingRun(t *testing.T, duringSkill bool) (int, int) {
	t.Helper()
	kindling, aimed := 0, 0
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Yoimiya, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		switch {
		case strings.HasPrefix(ae.Info.Abil, "Kindling Arrow"):
			kindling++
		case ae.Info.Abil == "Fully-Charged Aimed Shot":
			aimed++
		}
	}, "yoimiya-kindling-count")

	if duringSkill {
		execWhenReady(t, c, action.ActionSkill, keys.Yoimiya, nil)
	}
	for !c.Player.CanQueueNextAction() {
		advanceCoreFrame(c)
	}
	if duringSkill && !c.Player.ByIndex(idx).StatusIsActive("yoimiyaskill") {
		t.Fatal("expected Niwabi Fire-Dance to be active when aiming")
	}
	if err := c.Player.Exec(action.ActionAim, keys.Yoimiya, map[string]int{"hold": 4}); err != nil {
		t.Fatalf("error executing aim: %v", err)
	}
	for range 300 {
		advanceCoreFrame(c)
	}
	return kindling, aimed
}

// No Kindling Arrows at Charge Level 2 during Niwabi Fire-Dance.
func TestYoimiyaNoKindlingArrowsDuringSkill(t *testing.T) {
	kindling, aimed := yoimiyaKindlingRun(t, true)
	if aimed != 1 {
		t.Fatalf("expected 1 Fully-Charged Aimed Shot hit, got %v", aimed)
	}
	if kindling != 0 {
		t.Errorf("expected no Kindling Arrows during Niwabi Fire-Dance, got %v", kindling)
	}
}

// Outside the skill a hold=4 aimed shot still releases 3 Kindling Arrows.
func TestYoimiyaKindlingArrowsOutsideSkill(t *testing.T) {
	kindling, aimed := yoimiyaKindlingRun(t, false)
	if aimed != 1 {
		t.Fatalf("expected 1 Fully-Charged Aimed Shot hit, got %v", aimed)
	}
	if kindling != 3 {
		t.Errorf("expected 3 Kindling Arrows outside the skill, got %v", kindling)
	}
}
