package wriothesley

import (
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const rebukeAbil = "Rebuke: Vaulting Fist"

// C1: only the fifth Repelling Fist hit creates a Gracious Rebuke; HP below 60%
// without it gives none.
func TestC1LowHPWithoutN5GivesNoRebuke(t *testing.T) {
	c, wrio := makeWrioWith(t, func(p *info.CharacterProfile) {
		p.Base.Cons = 1
	})
	hits := recordHits(c)
	wrio.SetHPByRatio(0.55)

	// one Repelling Fist, not the fifth
	if _, err := wrio.Attack(nil); err != nil {
		t.Fatalf("attack: %v", err)
	}
	advance(c, 30)

	if wrio.graciousRebukeReady() {
		t.Errorf("expected no Gracious Rebuke below 60%% HP before the fifth Repelling Fist hit")
	}
	if stam := wrio.ActionStam(action.ActionCharge, nil); stam <= 0 {
		t.Errorf("expected the Charged Attack to cost Stamina without a Gracious Rebuke, got %v", stam)
	}

	if _, err := wrio.ChargeAttack(nil); err != nil {
		t.Fatalf("charge: %v", err)
	}
	advance(c, chargeHitmark+5)

	if slices.Contains(*hits, rebukeAbil) {
		t.Errorf("expected a plain Charged Attack, got a Rebuke without the fifth hit: %v", *hits)
	}
}

// Below 60% HP, outside Chilling Penalty, the fifth hit does create one.
func TestC1LowHPN5GivesRebuke(t *testing.T) {
	c, wrio := makeWrioWith(t, func(p *info.CharacterProfile) {
		p.Base.Cons = 1
	})
	hits := recordHits(c)
	wrio.SetHPByRatio(0.55)

	for i := range normalHitNum {
		if i == normalHitNum-1 && wrio.graciousRebukeReady() {
			t.Errorf("expected no Gracious Rebuke before the fifth Repelling Fist hit")
		}
		if _, err := wrio.Attack(nil); err != nil {
			t.Fatalf("attack %v: %v", i+1, err)
		}
		advance(c, 60)
	}
	if wrio.StatusIsActive(skillKey) {
		t.Fatalf("test expects Chilling Penalty to be inactive")
	}
	if !wrio.graciousRebukeReady() {
		t.Fatalf("expected a Gracious Rebuke after the fifth Repelling Fist hit below 60%% HP")
	}

	if _, err := wrio.ChargeAttack(nil); err != nil {
		t.Fatalf("charge: %v", err)
	}
	advance(c, chargeHitmark+5)

	if !slices.Contains(*hits, rebukeAbil) {
		t.Errorf("expected Rebuke: Vaulting Fist after the fifth hit below 60%% HP, got %v", *hits)
	}
}
