package weapons

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/noelle"
	_ "github.com/genshinsim/gcsim/internal/weapons/claymore/torrentsofspring"
	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

var torrentsSC = info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct}

// torrentsATK is the wielder's ATK% without the weapon's own ATK% substat.
func torrentsATK(t *testing.T, w *character.CharWrapper) float64 {
	t.Helper()
	res, err := character.WeaponBaseStat(w.Weapon, catalog.WeaponMap[keys.TorrentsOfSpring])
	if err != nil {
		t.Fatal(err)
	}
	return w.Stat(attributes.ATKP) - res[attributes.ATKP]
}

func torrentsHit(c *core.Core, e *enemy.Enemy, actor int, tag attacks.AttackTag, ele attributes.Element) {
	c.Events.Emit(event.OnEnemyDamage, e, &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: actor, AttackTag: tag, Element: ele},
	}, 1.0, false)
}

func torrentsTrigger(c *core.Core, e *enemy.Enemy, actor int) {
	c.Events.Emit(event.OnStellarConduct, e, &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: actor, AttackTag: attacks.AttackTagElementalArt, Element: attributes.Electro},
	})
}

func TestTorrentsOfSpringLv90Stats(t *testing.T) {
	res, err := character.WeaponBaseStat(info.WeaponProfile{Level: 90, MaxLevel: 90}, catalog.WeaponMap[keys.TorrentsOfSpring])
	if err != nil {
		t.Fatal(err)
	}
	if got := math.Round(res[attributes.BaseATK]); got != 741 {
		t.Errorf("Lv90 base ATK %v, want 741", got)
	}
	if got := math.Round(res[attributes.ATKP]*1000) / 10; got != 16.5 {
		t.Errorf("Lv90 ATK%% %v, want 16.5", got)
	}
}

func TestTorrentsOfSpringMeasure(t *testing.T) {
	c, chars, e := makeCore(t, profile(keys.TorrentsOfSpring, 1), partnerProfile())
	w, partner := chars[0], chars[1]

	// ATK +16%
	if got := torrentsATK(t, w); !near(got, 0.16) {
		t.Fatalf("ATK%% %v, want 0.16", got)
	}
	if got := w.ReactBonus(torrentsSC); got != 0 {
		t.Fatalf("Stellar-Conduct bonus %v before any hit", got)
	}

	// only the wielder's Electro attacks give Attendant's Measure
	torrentsHit(c, e, w.Index(), attacks.AttackTagElementalArt, attributes.Cryo)
	torrentsHit(c, e, partner.Index(), attacks.AttackTagElementalArt, attributes.Electro)
	torrentsHit(c, e, w.Index(), attacks.AttackTagECDamage, attributes.Electro)
	if got := w.ReactBonus(torrentsSC); got != 0 {
		t.Fatalf("Stellar-Conduct bonus %v without an Electro attack of the wielder", got)
	}
	torrentsHit(c, e, w.Index(), attacks.AttackTagNormal, attributes.Electro)

	// the active party member's Stellar-Conduct reaction DMG +20%
	if got := w.ReactBonus(torrentsSC); !near(got, 0.2) {
		t.Fatalf("active Stellar-Conduct bonus %v, want 0.2", got)
	}
	if got := w.ReactBonus(info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarSwirl}); got != 0 {
		t.Fatalf("Stellar Swirl bonus %v, want 0", got)
	}
	if got := partner.ReactBonus(torrentsSC); got != 0 {
		t.Fatalf("off-field member bonus %v, want 0", got)
	}
	c.Player.SetActive(partner.Index())
	if got := partner.ReactBonus(torrentsSC); !near(got, 0.2) {
		t.Fatalf("new active member bonus %v, want 0.2", got)
	}
	if got := w.ReactBonus(torrentsSC); got != 0 {
		t.Fatalf("off-field wielder bonus %v, want 0", got)
	}
	c.Player.SetActive(w.Index())

	// another member's Stellar-Conduct hit or trigger does not enhance it
	torrentsHit(c, e, partner.Index(), attacks.AttackTagDirectStellarConduct, attributes.Electro)
	torrentsTrigger(c, e, partner.Index())
	if got := w.ReactBonus(torrentsSC); !near(got, 0.2) {
		t.Fatalf("bonus %v after another member's Stellar-Conduct, want 0.2", got)
	}

	// a hit of the wielder that deals Stellar-Conduct DMG enhances it: a further 16% ATK and a
	// further 20% Stellar-Conduct DMG
	torrentsHit(c, e, w.Index(), attacks.AttackTagDirectStellarConduct, attributes.Cryo)
	if got := w.ReactBonus(torrentsSC); !near(got, 0.4) {
		t.Fatalf("enhanced bonus %v, want 0.4", got)
	}
	if got := torrentsATK(t, w); !near(got, 0.32) {
		t.Fatalf("enhanced ATK%% %v, want 0.32", got)
	}

	// Attendant's Measure lasts 15s
	advance(c, 15*60-1)
	if got := w.ReactBonus(torrentsSC); !near(got, 0.4) {
		t.Fatalf("bonus %v just before 15s, want 0.4", got)
	}
	advance(c, 2)
	if got := w.ReactBonus(torrentsSC); got != 0 {
		t.Fatalf("bonus %v after 15s, want 0", got)
	}
	if got := torrentsATK(t, w); !near(got, 0.16) {
		t.Fatalf("ATK%% %v after 15s, want 0.16", got)
	}
}

func TestTorrentsOfSpringEnhancedByTrigger(t *testing.T) {
	c, chars, e := makeCore(t, profile(keys.TorrentsOfSpring, 5), partnerProfile())
	w := chars[0]

	// a trigger without Attendant's Measure does nothing
	torrentsTrigger(c, e, w.Index())
	torrentsHit(c, e, w.Index(), attacks.AttackTagElementalArt, attributes.Electro)
	if got := w.ReactBonus(torrentsSC); !near(got, 0.4) {
		t.Fatalf("R5 bonus %v, want 0.4", got)
	}
	if got := torrentsATK(t, w); !near(got, 0.32) {
		t.Fatalf("R5 ATK%% %v, want 0.32", got)
	}

	// triggering Stellar-Conduct while it is active enhances it
	torrentsTrigger(c, e, w.Index())
	if got := w.ReactBonus(torrentsSC); !near(got, 0.8) {
		t.Fatalf("R5 enhanced bonus %v, want 0.8", got)
	}
	if got := torrentsATK(t, w); !near(got, 0.64) {
		t.Fatalf("R5 enhanced ATK%% %v, want 0.64", got)
	}

	// the enhancement needs an active Measure, but is kept: the next Measure starts enhanced
	advance(c, 15*60+1)
	if got := w.ReactBonus(torrentsSC); got != 0 {
		t.Fatalf("bonus %v without Attendant's Measure", got)
	}
	if got := torrentsATK(t, w); !near(got, 0.32) {
		t.Fatalf("ATK%% %v without Attendant's Measure, want 0.32", got)
	}
	torrentsHit(c, e, w.Index(), attacks.AttackTagElementalArt, attributes.Electro)
	if got := w.ReactBonus(torrentsSC); !near(got, 0.8) {
		t.Fatalf("bonus %v of a new Measure, want 0.8", got)
	}
	if got := torrentsATK(t, w); !near(got, 0.64) {
		t.Fatalf("ATK%% %v of a new Measure, want 0.64", got)
	}
}

// The first Electro hit that also triggers Stellar-Conduct and deals Stellar-Conduct DMG grants
// the Measure but does not enhance it: the reaction comes before the damage event.
func TestTorrentsOfSpringSameHitDoesNotEnhance(t *testing.T) {
	c, chars, e := makeCore(t, profile(keys.TorrentsOfSpring, 1), partnerProfile())
	w := chars[0]

	torrentsTrigger(c, e, w.Index())
	torrentsHit(c, e, w.Index(), attacks.AttackTagDirectStellarConduct, attributes.Electro)
	if got := w.ReactBonus(torrentsSC); !near(got, 0.2) {
		t.Fatalf("bonus %v after the first Stellar-Conduct hit, want 0.2 (not enhanced)", got)
	}
	torrentsHit(c, e, w.Index(), attacks.AttackTagDirectStellarConduct, attributes.Electro)
	if got := w.ReactBonus(torrentsSC); !near(got, 0.4) {
		t.Fatalf("bonus %v after the second Stellar-Conduct hit, want 0.4", got)
	}
}

// Two wielders: each one's Attendant's Measure gives its own bonus to the active member, and a
// wielder without a Measure does not hide the other's.
func TestTorrentsOfSpringTwoWielders(t *testing.T) {
	// distinct characters: weapon subscriptions and modifiers are keyed by character
	first := testhelper.DefaultProfile(keys.Beidou, keys.TorrentsOfSpring)
	first.Weapon.Refine = 1
	second := testhelper.DefaultProfile(keys.Noelle, keys.TorrentsOfSpring)
	second.Weapon.Refine = 5
	c, chars, e := makeCore(t, partnerProfile(), first, second)
	active, w1, w2 := chars[0], chars[1], chars[2]

	torrentsHit(c, e, w1.Index(), attacks.AttackTagElementalArt, attributes.Electro)
	if got := active.ReactBonus(torrentsSC); !near(got, 0.2) {
		t.Fatalf("bonus %v with the first wielder's Measure only, want 0.2", got)
	}

	torrentsHit(c, e, w2.Index(), attacks.AttackTagElementalArt, attributes.Electro)
	if got := active.ReactBonus(torrentsSC); !near(got, 0.6) {
		t.Fatalf("bonus %v with both Measures, want 0.6", got)
	}

	// the first Measure ends; the second wielder's alone remains
	advance(c, 10*60)
	torrentsHit(c, e, w2.Index(), attacks.AttackTagElementalArt, attributes.Electro)
	advance(c, 5*60+1)
	if got := active.ReactBonus(torrentsSC); !near(got, 0.4) {
		t.Fatalf("bonus %v with the second wielder's Measure only, want 0.4", got)
	}
}

// End to end: Beidou's Elemental Skill is an Electro attack, so its hit gives Attendant's Measure.
func TestTorrentsOfSpringBeidouSkill(t *testing.T) {
	prof := testhelper.DefaultProfile(keys.Beidou, keys.TorrentsOfSpring)
	prof.Weapon.Refine = 1
	// real characters only: an action resets every member's normal counter, which the test
	// character does not implement
	c, chars, _ := makeCore(t, prof, testhelper.DefaultProfile(keys.Noelle, testhelper.TestWeaponKey))
	beidou := chars[0]

	hit := false
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if ok && ae.Info.ActorIndex == beidou.Index() && ae.Info.Element == attributes.Electro {
			hit = true
		}
	}, "torrents-test-beidou-hit")

	exec(t, c, action.ActionSkill, keys.Beidou, nil)
	advance(c, 60)
	if !hit {
		t.Fatal("Beidou's Skill did not hit")
	}
	if got := beidou.ReactBonus(torrentsSC); !near(got, 0.2) {
		t.Fatalf("Stellar-Conduct bonus %v after Beidou's Skill hit, want 0.2", got)
	}
}
