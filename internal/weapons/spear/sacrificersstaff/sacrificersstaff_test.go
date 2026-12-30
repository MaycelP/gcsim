package sacrificersstaff

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
}

// For 6s after an Elemental Skill hits an opponent, ATK is increased by 8% and Energy Recharge is increased by 6%.
func TestSacrificersStaffBuffLasts6s(t *testing.T) {
	c, err := core.New(core.Opt{})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.SacrificersStaff)
	prof.Weapon.Refine = 1
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	char := c.Player.ByIndex(idx)

	advance := func(frames int) {
		for range frames {
			c.F++
			c.Tick()
		}
	}
	bonus := func(stat attributes.Stat) float64 {
		return char.Stat(stat) - prof.Stats[stat]
	}
	baseATKP := bonus(attributes.ATKP)
	baseER := bonus(attributes.ER)

	atk := &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: idx, AttackTag: attacks.AttackTagElementalArt},
	}
	c.Events.Emit(event.OnEnemyDamage, nil, atk, 0.0, false)

	if got := bonus(attributes.ATKP) - baseATKP; math.Abs(got-0.08) > 1e-9 {
		t.Fatalf("right after the skill hit: expected ATK%% +0.08, got %v", got)
	}
	if got := bonus(attributes.ER) - baseER; math.Abs(got-0.06) > 1e-9 {
		t.Fatalf("right after the skill hit: expected ER +0.06, got %v", got)
	}

	// 5.5s after the hit: still inside the 6s duration
	advance(330)
	if got := bonus(attributes.ATKP) - baseATKP; math.Abs(got-0.08) > 1e-9 {
		t.Errorf("5.5s after the skill hit: expected ATK%% +0.08 (buff lasts 6s), got %v", got)
	}
	if got := bonus(attributes.ER) - baseER; math.Abs(got-0.06) > 1e-9 {
		t.Errorf("5.5s after the skill hit: expected ER +0.06 (buff lasts 6s), got %v", got)
	}

	// 6.5s after the hit: expired
	advance(60)
	if got := bonus(attributes.ATKP) - baseATKP; math.Abs(got) > 1e-9 {
		t.Errorf("6.5s after the skill hit: expected no ATK%% bonus, got %v", got)
	}
	if got := bonus(attributes.ER) - baseER; math.Abs(got) > 1e-9 {
		t.Errorf("6.5s after the skill hit: expected no ER bonus, got %v", got)
	}
}
