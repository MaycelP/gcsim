package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/lauma"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Lauma A4: each point of EM increases Skill DMG by 0.04%, up to 32%, following current EM.
func TestLaumaA4SkillDmgScalesWithEM(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Lauma, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	char := c.Player.ByIndex(idx)

	skillDmgP := func() float64 {
		ae := &info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				AttackTag:  attacks.AttackTagElementalArt,
			},
			Snapshot: info.Snapshot{},
		}
		char.ApplyAttackMods(ae, trg[0])
		return ae.Snapshot.Stats[attributes.DmgP]
	}

	check := func(label string) {
		em := char.Stat(attributes.EM)
		want := math.Min(0.0004*em, 0.32)
		got := skillDmgP()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%v: EM %.1f: expected skill dmg%% %.4f, got %.4f", label, em, want, got)
		}
	}

	check("base EM")

	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = 300
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("test-em", -1),
		AffectedStat: attributes.EM,
		Amount: func() []float64 {
			return m
		},
	})
	check("after +300 EM")

	// cap at 32%
	m[attributes.EM] = 1000
	check("capped")
}
