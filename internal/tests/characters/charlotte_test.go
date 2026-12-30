package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/charlotte"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C4: only the Energy restoration is limited to 5 times; every hit on a marked
// opponent deals 10% more DMG.
func TestCharlotteC4DamageBonusIsNotCapped(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Charlotte, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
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

	markedHits, bonusHits := 0, 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || ae.Info.AttackTag != attacks.AttackTagElementalBurst {
			return
		}
		// Snappy Silhouette (press) mark
		if !e.StatusIsActive("charlotte-e") {
			return
		}
		markedHits++
		if math.Abs(ae.Snapshot.Stats[attributes.DmgP]-0.1) < 1e-9 {
			bonusHits++
		}
	}, "charlotte-c4-hits")

	restores := 0
	c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		if src, ok := args[3].(string); ok && src == "charlotte-c4" {
			restores++
		}
	}, "charlotte-c4-energy")

	p := make(map[string]int)
	execWhenReady(t, c, action.ActionSkill, keys.Charlotte, p)
	execWhenReady(t, c, action.ActionBurst, keys.Charlotte, p)
	for range 300 {
		advanceCoreFrame(c)
	}

	// the cast hit plus 8 Kamera hits, all while the 6s mark from the skill is up
	if markedHits != 9 {
		t.Fatalf("test setup: expected 9 burst hits on the marked opponent, got %v", markedHits)
	}
	if bonusHits != markedHits {
		t.Errorf("expected all %v burst hits on the marked opponent to deal 10%% more DMG, got %v", markedHits, bonusHits)
	}
	if restores != 5 {
		t.Errorf("expected the Energy restoration to trigger 5 times, got %v", restores)
	}
}
