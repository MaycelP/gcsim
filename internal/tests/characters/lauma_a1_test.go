package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/aino"
	_ "github.com/genshinsim/gcsim/internal/characters/lauma"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Lauma A1: the Lunar-Bloom CRIT buff lasts for 20s after her Elemental Skill.
func TestLaumaA1AscendantNeedsSkill(t *testing.T) {
	c, trg := makeCore(1)
	laumaIdx, err := c.AddChar(testhelper.DefaultProfile(keys.Lauma, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding lauma: %v", err)
	}
	// a second Moonsign character brings the party to Ascendant Gleam
	ainoIdx, err := c.AddChar(testhelper.DefaultProfile(keys.Aino, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding aino: %v", err)
	}
	c.Player.SetActive(laumaIdx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	advanceCoreFrame(c)

	check := func(label string, wantCR, wantCD float64) {
		t.Helper()
		for _, idx := range []int{laumaIdx, ainoIdx} {
			ae := &info.AttackEvent{
				Info: info.AttackInfo{
					ActorIndex: idx,
					AttackTag:  attacks.AttackTagDirectLunarBloom,
				},
				Snapshot: info.Snapshot{},
			}
			c.Player.ByIndex(idx).ApplyAttackMods(ae, trg[0])
			cr := ae.Snapshot.Stats[attributes.CR]
			cd := ae.Snapshot.Stats[attributes.CD]
			if math.Abs(cr-wantCR) > 1e-9 || math.Abs(cd-wantCD) > 1e-9 {
				t.Errorf("%v (char %v): expected Lunar-Bloom crit rate +%.2f / crit dmg +%.2f, got +%.2f / +%.2f", label, idx, wantCR, wantCD, cr, cd)
			}
		}
	}

	check("before skill", 0, 0)

	if err := c.Player.Exec(action.ActionSkill, keys.Lauma, make(map[string]int)); err != nil {
		t.Fatalf("error using skill: %v", err)
	}
	for range 60 {
		advanceCoreFrame(c)
	}
	check("1s after skill", 0.1, 0.2)

	for range 18 * 60 {
		advanceCoreFrame(c)
	}
	check("19s after skill", 0.1, 0.2)

	for range 3 * 60 {
		advanceCoreFrame(c)
	}
	check("22s after skill", 0, 0)
}
