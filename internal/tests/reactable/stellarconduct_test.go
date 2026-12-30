package reactable_test

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

func makeStellarCore(t *testing.T) (*core.Core, *enemy.Enemy) {
	t.Helper()
	c, trgs := makeCore(1)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Flags.Custom[reactable.StellarConductEnableKey] = 1
	return c, trgs[0]
}

func queueEleHit(c *core.Core, ele attributes.Element) {
	c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			Element:    ele,
			Durability: 25,
		},
		Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
	}, 0)
}

func advanceFrames(c *core.Core, count int) {
	for range count {
		advanceCoreFrame(c)
	}
}

// directStellarConductDmg returns the damage of a fixed Direct Stellar-Conduct hit
// (1000 ATK, 100% talent, no crit) against trg at the current frame
func directStellarConductDmg(trg *enemy.Enemy) float64 {
	atk := &info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex:  0,
			Abil:        "Test Direct Stellar-Conduct",
			AttackTag:   attacks.AttackTagDirectStellarConduct,
			Element:     attributes.Cryo,
			Mult:        1,
			SourceIsSim: true,
		},
	}
	atk.Snapshot.Stats[attributes.BaseATK] = 1000
	return trg.HandleAttack(atk)
}

// The field releases its energies every 4s, raising the base coefficient for 4s. Once
// the field is gone and that 4s has run out, the coefficient is back to base.
func TestPolestarFieldCoefficientExpires(t *testing.T) {
	c, trg := makeStellarCore(t)

	base := directStellarConductDmg(trg)
	if base <= 0 {
		t.Fatalf("expected positive base damage, got %v", base)
	}

	// cryo aura, then electro: Stellar-Conduct creates a Polestar Field
	queueEleHit(c, attributes.Cryo)
	advanceCoreFrame(c)
	queueEleHit(c, attributes.Electro)
	advanceCoreFrame(c)

	for range 10 {
		advanceFrames(c, 10)
		queueEleHit(c, attributes.Electro)
	}

	advanceFrames(c, 300-c.F)
	stacks := c.Player.ByIndex(0).Tags[reactable.PolestarFieldStacksKey]
	if stacks == 0 {
		t.Fatalf("expected the field to have released stored stacks, got 0")
	}
	live := directStellarConductDmg(trg)
	if math.Abs(live/base-reactable.StellarconductMult[stacks]) > 1e-9 {
		t.Errorf("inside the field: expected coefficient x%v, got x%v", reactable.StellarconductMult[stacks], live/base)
	}

	advanceFrames(c, 1200-c.F)
	if c.Player.ByIndex(0).StatusIsActive(reactable.PolestarFieldKey) {
		t.Fatalf("expected the polestar field buff to have expired")
	}
	after := directStellarConductDmg(trg)
	if math.Abs(after/base-1) > 1e-9 {
		t.Errorf("after the field expired: expected coefficient x1, got x%v", after/base)
	}
}
