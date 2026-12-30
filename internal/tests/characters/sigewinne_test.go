package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/sigewinne"
	"github.com/genshinsim/gcsim/internal/template/sourcewaterdroplet"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func setupSigewinne(t *testing.T, talents info.TalentProfile) (*core.Core, *character.CharWrapper) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Sigewinne, testhelper.TestWeaponKey)
	prof.Talents = talents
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
	char.Energy = char.EnergyMax
	advanceCoreFrame(c)
	return c, char
}

func execSigewinneBurst(t *testing.T, c *core.Core) {
	for {
		err := c.Player.Exec(action.ActionBurst, keys.Sigewinne, map[string]int{})
		switch {
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		case err == nil:
			return
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
}

// The Elemental Burst Skill DMG scales with the Burst talent level.
func TestSigewinneBurstUsesBurstTalent(t *testing.T) {
	// Lv1 and Lv10 Super Saturated Syringing Skill DMG
	const burstLv1 = 0.117708
	const burstLv10 = 0.211874

	cases := []struct {
		talents info.TalentProfile
		want    float64
	}{
		{info.TalentProfile{Attack: 1, Skill: 1, Burst: 10}, burstLv10},
		{info.TalentProfile{Attack: 10, Skill: 1, Burst: 1}, burstLv1},
	}

	for _, tc := range cases {
		c, char := setupSigewinne(t, tc.talents)

		var got []float64
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae, ok := args[1].(*info.AttackEvent)
			if !ok {
				return
			}
			if ae.Info.Abil == "Super Saturated Syringing" {
				got = append(got, ae.Info.FlatDmg)
			}
		}, "sige-burst-dmg")

		execSigewinneBurst(t, c)
		for range 300 {
			advanceCoreFrame(c)
		}

		if len(got) == 0 {
			t.Fatalf("talents %+v: no burst hits recorded", tc.talents)
		}
		want := tc.want * char.MaxHP()
		for _, v := range got {
			if math.Abs(v-want) > 1e-6 {
				t.Errorf("talents %+v: expected burst flat dmg %v, got %v", tc.talents, want, v)
				break
			}
		}
	}
}

// Super Saturated Syringing absorbs up to 2 nearby Sourcewater Droplets.
func TestSigewinneBurstAbsorbsAtMostTwoDroplets(t *testing.T) {
	c, char := setupSigewinne(t, info.TalentProfile{Attack: 1, Skill: 1, Burst: 1})

	const spawned = 5
	for range spawned {
		sourcewaterdroplet.New(c, info.Point{X: 0, Y: 1}, info.GadgetTypSourcewaterDropletSigewinne)
	}

	execSigewinneBurst(t, c)
	for range 200 {
		advanceCoreFrame(c)
	}

	alive := 0
	for _, g := range c.Combat.Gadgets() {
		d, ok := g.(*sourcewaterdroplet.Gadget)
		if !ok || !d.IsAlive() {
			continue
		}
		alive++
	}
	if alive != spawned-2 {
		t.Errorf("expected %v droplets left after burst, got %v", spawned-2, alive)
	}

	wantDebt := 2 * 0.1 * char.MaxHP()
	if debt := char.CurrentHPDebt(); math.Abs(debt-wantDebt) > 1e-6 {
		t.Errorf("expected bond of life %v (2 droplets), got %v", wantDebt, debt)
	}
}
