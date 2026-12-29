package weapons

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/noelle"
	_ "github.com/genshinsim/gcsim/internal/weapons/claymore/blazinglionfang"
	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// lionfangATK is the wielder's ATK% (the weapon's substat is Energy Recharge).
func lionfangATK(w *character.CharWrapper) float64 { return w.Stat(attributes.ATKP) }

type lionfangHits struct {
	count int
	ai    info.AttackInfo
}

func countLionfangHits(c *core.Core) *lionfangHits {
	h := &lionfangHits{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || ae.Info.Abil != "Song of Our Covenant" {
			return
		}
		h.count++
		h.ai = ae.Info
	}, "count-song-of-our-covenant")
	return h
}

func TestBlazingLionfangLv90Stats(t *testing.T) {
	res, err := character.WeaponBaseStat(info.WeaponProfile{Level: 90, MaxLevel: 90}, catalog.WeaponMap[keys.BlazingLionfang])
	if err != nil {
		t.Fatal(err)
	}
	if got := math.Round(res[attributes.BaseATK]); got != 510 {
		t.Errorf("Lv90 base ATK %v, want 510", got)
	}
	if got := math.Round(res[attributes.ER]*1000) / 10; got != 45.9 {
		t.Errorf("Lv90 Energy Recharge %v, want 45.9", got)
	}
}

func TestBlazingLionfangRevitalizingSpark(t *testing.T) {
	c, chars, _ := makeCore(t, profile(keys.BlazingLionfang, 1), partnerProfile())
	w, partner := chars[0], chars[1]
	h := countLionfangHits(c)

	// on-field from the start: no Spark
	advance(c, 400)
	if got := lionfangATK(w); got != 0 {
		t.Fatalf("ATK%% %v on-field, want 0", got)
	}

	// at least 5s off-field in one stay: 3s off, back on, 3s off again is not enough
	swap(c, partner)
	advance(c, 180)
	swap(c, w)
	advance(c, 60)
	if h.count != 0 {
		t.Fatal("switching in without Revitalizing Spark dealt DMG")
	}
	swap(c, partner)
	advance(c, 180)
	if got := lionfangATK(w); got != 0 {
		t.Fatalf("ATK%% %v after two 3s stays off-field, want 0", got)
	}
	advance(c, 120)
	if got := lionfangATK(w); !near(got, 0.2) {
		t.Fatalf("ATK%% %v after 5s off-field, want 0.2", got)
	}

	// switching in: AoE DMG equal to 280% ATK, once every 14s
	swap(c, w)
	advance(c, 2)
	if h.count != 1 {
		t.Fatalf("%v hits on switching in, want 1", h.count)
	}
	if !near(h.ai.Mult, 2.8) || h.ai.AttackTag != attacks.AttackTagWeaponSkill || h.ai.Element != attributes.Physical {
		t.Fatalf("hit %+v, want 280%% Physical weapon DMG", h.ai)
	}

	// out and back inside 14s: no second hit, and the Spark is kept
	advance(c, 6*60)
	swap(c, partner)
	advance(c, 10)
	swap(c, w)
	advance(c, 2)
	if h.count != 1 {
		t.Fatal("a second hit inside 14s")
	}

	// 10s on-field in one stay cancels it; two stays of 6s do not
	advance(c, 6*60)
	if got := lionfangATK(w); !near(got, 0.2) {
		t.Fatalf("ATK%% %v 6s into the second stay, want 0.2", got)
	}
	advance(c, 4*60)
	if got := lionfangATK(w); got != 0 {
		t.Fatalf("ATK%% %v after 10s on-field, want 0", got)
	}

	// past the 14s cooldown but without the Spark: nothing
	swap(c, partner)
	advance(c, 60)
	swap(c, w)
	advance(c, 2)
	if h.count != 1 {
		t.Fatal("switching in after the Spark was canceled dealt DMG")
	}
}

func TestBlazingLionfangRefinement5(t *testing.T) {
	c, chars, _ := makeCore(t, profile(keys.BlazingLionfang, 5), partnerProfile())
	w, partner := chars[0], chars[1]
	h := countLionfangHits(c)
	swap(c, partner)
	advance(c, 5*60)
	if got := lionfangATK(w); !near(got, 0.4) {
		t.Fatalf("R5 ATK%% %v, want 0.4", got)
	}
	swap(c, w)
	advance(c, 2)
	if h.count != 1 || !near(h.ai.Mult, 5.6) {
		t.Fatalf("R5: %v hits at %v, want 1 at 560%%", h.count, h.ai.Mult)
	}
}

// The on-field timer is extended by the wielder's hitlag.
func TestBlazingLionfangOnFieldTimerHitlag(t *testing.T) {
	c, chars, _ := makeCore(t, profile(keys.BlazingLionfang, 1), partnerProfile())
	w, partner := chars[0], chars[1]
	swap(c, partner)
	advance(c, 5*60)
	swap(c, w)
	advance(c, 60)
	w.ApplyHitlag(0, 60) // 60 frames frozen
	advance(c, 570)
	if got := lionfangATK(w); !near(got, 0.2) {
		t.Fatalf("ATK%% %v 10.5s on-field with 1s of hitlag, want 0.2", got)
	}
	advance(c, 31)
	if got := lionfangATK(w); got != 0 {
		t.Fatalf("ATK%% %v 11s on-field with 1s of hitlag, want 0", got)
	}
}

// End to end: real swaps through the action handler.
func TestBlazingLionfangSwapAction(t *testing.T) {
	prof := testhelper.DefaultProfile(keys.Beidou, keys.BlazingLionfang)
	prof.Weapon.Refine = 1
	c, _, _ := makeCore(t, testhelper.DefaultProfile(keys.Noelle, testhelper.TestWeaponKey), prof)
	h := countLionfangHits(c)

	advance(c, 5*60)
	exec(t, c, action.ActionSwap, keys.Beidou, nil)
	advance(c, 10)
	if h.count != 1 {
		t.Fatalf("%v hits after swapping in with Revitalizing Spark, want 1", h.count)
	}
}
