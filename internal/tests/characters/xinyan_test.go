package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/xinyan"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// xinyanSkillRun casts Sweeping Fervor once and returns the final and highest shield HP
// and the number of DoT hits.
func xinyanSkillRun(t *testing.T, trgCount int) (float64, float64, int) {
	t.Helper()
	finalHP, maxHP, dotHits := 0.0, 0.0, 0
	c, trg := makeCoreWithHitlag(trgCount, true)
	prof := testhelper.DefaultProfile(keys.Xinyan, testhelper.TestWeaponKey)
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

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Sweeping Fervor (DoT)" {
			dotHits++
		}
	}, "xinyan-dot-count")

	if err := c.Player.Exec(action.ActionSkill, keys.Xinyan, nil); err != nil {
		t.Fatalf("error executing skill: %v", err)
	}
	for range 300 {
		advanceCoreFrame(c)
		finalHP = xinyanShieldHP(c)
		if finalHP > maxHP {
			maxHP = finalHP
		}
	}
	return finalHP, maxHP, dotHits
}

func xinyanShieldHP(c *core.Core) float64 {
	shd := c.Player.Shields.Get(shield.XinyanSkill)
	if shd == nil {
		return 0
	}
	return shd.CurrentHP()
}

// A1: 2 or more opponents hit keeps Shield Level 3: Rave.
func TestXinyanSkillTwoTargetsKeepsShieldLevel3(t *testing.T) {
	finalHP, maxHP, dotHits := xinyanSkillRun(t, 2)
	if finalHP == 0 {
		t.Fatal("expected a Sweeping Fervor shield")
	}
	if finalHP != maxHP {
		t.Errorf("shield was downgraded: hp %v after cast, peak was %v", finalHP, maxHP)
	}
	if dotHits == 0 {
		t.Error("expected Shield Level 3 to deal Sweeping Fervor (DoT) damage, got none")
	}
}

// A1: 1 opponent hit keeps Shield Level 2: Lead-In.
func TestXinyanSkillOneTargetKeepsShieldLevel2(t *testing.T) {
	finalHP, maxHP, dotHits := xinyanSkillRun(t, 1)
	if finalHP == 0 {
		t.Fatal("expected a Sweeping Fervor shield")
	}
	if finalHP != maxHP {
		t.Errorf("shield was downgraded: hp %v after cast, peak was %v", finalHP, maxHP)
	}
	if dotHits != 0 {
		t.Errorf("expected no DoT at Shield Level 2, got %v hits", dotHits)
	}
}
