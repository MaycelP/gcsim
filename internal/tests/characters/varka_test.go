package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/pyro/aether"
	_ "github.com/genshinsim/gcsim/internal/characters/varka"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C6: each active Azure Fang's Oath stack gives 20% CRIT DMG.
func TestVarkaC6CritDmgFollowsAzureFangStacks(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Varka, testhelper.TestWeaponKey)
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
	char := c.Player.ByIndex(idx)
	advanceCoreFrame(c)

	critDmg := func() (float64, float64) {
		stats, _ := char.Stats()
		return stats[attributes.CD], char.Stat(attributes.CD)
	}
	base, _ := critDmg()

	// one swirl -> 1 stack of Azure Fang's Oath
	c.Events.Emit(event.OnSwirlPyro, trg[0], &info.AttackEvent{Info: info.AttackInfo{ActorIndex: idx}})
	advanceCoreFrame(c)
	all, single := critDmg()
	if math.Abs(all-(base+0.2)) > 1e-9 {
		t.Errorf("with 1 stack: Stats() CD %v, want %v", all, base+0.2)
	}
	if math.Abs(single-(base+0.2)) > 1e-9 {
		t.Errorf("with 1 stack: Stat(CD) %v, want %v", single, base+0.2)
	}

	// stacks last 8s; check after they expire
	for range 9 * 60 {
		advanceCoreFrame(c)
	}
	all, single = critDmg()
	if math.Abs(all-base) > 1e-9 {
		t.Errorf("after stacks expired: Stats() CD %v, want %v", all, base)
	}
	if math.Abs(single-base) > 1e-9 {
		t.Errorf("after stacks expired: Stat(CD) %v, want %v", single, base)
	}
}

func varkaA1Stats(t *testing.T, partner keys.Char) []float64 {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Varka, testhelper.TestWeaponKey)
	prof.Stats[attributes.ATK] = 5000 // enough ATK for the 25% cap
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(partner, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	for range 120 {
		advanceCoreFrame(c)
	}
	stats, _ := c.Player.ByIndex(idx).Stats()
	return stats[:]
}

// A1: no DMG bonus without a Pyro, Hydro, Electro or Cryo party member.
func TestVarkaA1DmgBonusNeedsPyroHydroElectroCryoPartyMember(t *testing.T) {
	// with a Pyro party member: 25% Anemo and 25% Pyro
	with := varkaA1Stats(t, keys.AetherPyro)
	if math.Abs(with[attributes.AnemoP]-0.25) > 1e-9 {
		t.Errorf("with a Pyro party member: Anemo DMG bonus %v, want 0.25", with[attributes.AnemoP])
	}
	if math.Abs(with[attributes.PyroP]-0.25) > 1e-9 {
		t.Errorf("with a Pyro party member: Pyro DMG bonus %v, want 0.25", with[attributes.PyroP])
	}
	if with[attributes.PhyP] != 0 {
		t.Errorf("with a Pyro party member: Physical DMG bonus %v, want 0", with[attributes.PhyP])
	}

	// the test character is Geo: no Pyro, Hydro, Electro or Cryo in the party
	without := varkaA1Stats(t, testhelper.TestCharKey)
	if without[attributes.AnemoP] != 0 {
		t.Errorf("no Pyro/Hydro/Electro/Cryo party member: Anemo DMG bonus %v, want 0", without[attributes.AnemoP])
	}
	if without[attributes.PhyP] != 0 {
		t.Errorf("no Pyro/Hydro/Electro/Cryo party member: Physical DMG bonus %v, want 0", without[attributes.PhyP])
	}
}
