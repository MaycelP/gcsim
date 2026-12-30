package kinich

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// C4: "When in Nightsoul's Blessing, Kinich will restore 5 Energy after using
// his Loop Shots or after unleashing the Scalespiker Cannon. Energy can be
// regenerated this way once every 2.8s."
func TestKinichC4NoEnergyAtInit(t *testing.T) {
	c, k := makeKinichWithCons(t, 4)

	// nothing has been fired yet, so the energy restore must not be on cooldown
	if k.StatusIsActive(c4IcdKey) {
		t.Errorf("C4 energy cooldown is running at frame 0, before any Loop Shot or Scalespiker Cannon")
	}

	// the first proc must therefore restore 5 energy
	k.Energy = 0
	k.c4()
	if !almostEqual(k.Energy, 5) {
		t.Errorf("expected the first C4 proc to restore 5 energy, got %v", k.Energy)
	}
	// and a second one inside 2.8s must not
	advanceFrames(c, 60)
	k.c4()
	if !almostEqual(k.Energy, 5) {
		t.Errorf("expected no C4 energy inside the 2.8s cooldown, got %v", k.Energy)
	}

	// the permanent part of C4 is registered at init
	atk := &info.AttackEvent{Info: info.AttackInfo{
		ActorIndex: k.Index(),
		AttackTag:  attacks.AttackTagElementalBurst,
	}}
	k.ApplyAttackMods(atk, nil)
	if got := atk.Snapshot.Stats[attributes.DmgP]; !almostEqual(got, 0.7) {
		t.Errorf("expected C4 to add 70%% DMG to the burst, got %v", got)
	}
}
