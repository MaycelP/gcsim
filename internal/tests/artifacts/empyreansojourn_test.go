package artifacts

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/artifacts/empyreansojourn"
	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func makeEmpyreanChar(t *testing.T, count int) *character.CharWrapper {
	t.Helper()
	_, chars, _ := makeCore(t, profile(testhelper.TestCharKey, keys.EmpyreanSojourn, count))
	return chars[0]
}

func empyreanDmgBonus(w *character.CharWrapper, tag attacks.AttackTag) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: w.Index(), AttackTag: tag, Element: attributes.Cryo}}
	w.ApplyAttackMods(ae, nil)
	return ae.Snapshot.Stats[attributes.DmgP]
}

func TestEmpyreanSojournTwoPiece(t *testing.T) {
	w := makeEmpyreanChar(t, 2)
	if got := w.Stat(attributes.ER) - makeEmpyreanChar(t, 0).Stat(attributes.ER); !near(got, 0.2) {
		t.Fatalf("2pc Energy Recharge %v, want 0.2", got)
	}
	if got := empyreanDmgBonus(w, attacks.AttackTagElementalBurst); got != 0 {
		t.Fatalf("2pc Burst DMG%% %v, want 0", got)
	}
}

func TestEmpyreanSojournFourPiece(t *testing.T) {
	w := makeEmpyreanChar(t, 4)
	for _, tag := range []attacks.AttackTag{
		attacks.AttackTagElementalArt,
		attacks.AttackTagElementalArtHold,
		attacks.AttackTagElementalBurst,
	} {
		if got := empyreanDmgBonus(w, tag); !near(got, 0.25) {
			t.Fatalf("tag %v DMG%% %v, want 0.25", tag, got)
		}
	}
	for _, tag := range []attacks.AttackTag{
		attacks.AttackTagNormal,
		attacks.AttackTagExtra,
		attacks.AttackTagPlunge,
		attacks.AttackTagDirectStellarConduct,
	} {
		if got := empyreanDmgBonus(w, tag); got != 0 {
			t.Fatalf("tag %v DMG%% %v, want 0", tag, got)
		}
	}
}

// End to end: Beidou's Elemental Skill hit gets the 4pc's DMG bonus.
func TestEmpyreanSojournBeidouSkill(t *testing.T) {
	skillDmgP := func(count int) float64 {
		c, chars, _ := makeCore(t, profile(keys.Beidou, keys.EmpyreanSojourn, count))
		beidou := chars[0]
		dmgP := -1.0
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae, ok := args[1].(*info.AttackEvent)
			if !ok || ae.Info.ActorIndex != beidou.Index() || ae.Info.AttackTag != attacks.AttackTagElementalArt {
				return
			}
			if dmgP < 0 {
				dmgP = ae.Snapshot.Stats[attributes.DmgP]
			}
		}, "empyrean-test-beidou-skill")
		exec(t, c, action.ActionSkill, keys.Beidou, nil)
		advance(c, 60)
		if dmgP < 0 {
			t.Fatal("Beidou's Skill did not hit")
		}
		return dmgP
	}
	if got := skillDmgP(4) - skillDmgP(2); !near(got, 0.25) {
		t.Fatalf("4pc DMG%% on Beidou's Skill hit %v, want 0.25", got)
	}
}
