package weapons

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/ganyu"
	_ "github.com/genshinsim/gcsim/internal/weapons/bow/silverdawn"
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

// makeSilverdawnCore returns a core with the wielder (active, no Energy) and a partner.
func makeSilverdawnCore(t *testing.T, refine int) (*core.Core, *character.CharWrapper, *character.CharWrapper, *enemy.Enemy) {
	t.Helper()
	c, chars, e := makeCore(t, profile(keys.Silverdawn, refine), partnerProfile())
	w := chars[0]
	w.EnergyMax = 100
	w.Energy = 0
	return c, w, chars[1], e
}

// silverdawnATK is the wielder's ATK% (the weapon's substat is CRIT DMG).
func silverdawnATK(w *character.CharWrapper) float64 { return w.Stat(attributes.ATKP) }

// silverdawnCD is the CRIT DMG that the weapon's attack mods add to a hit of the wielder.
func silverdawnCD(w *character.CharWrapper, tag attacks.AttackTag) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: w.Index(), AttackTag: tag, Element: attributes.Cryo}}
	w.ApplyAttackMods(ae, nil)
	return ae.Snapshot.Stats[attributes.CD]
}

// silverdawnContribCD is the CRIT DMG added to a contribution to a special reaction.
func silverdawnContribCD(c *core.Core, e *enemy.Enemy, actor int, tag attacks.AttackTag) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, AttackTag: tag, Element: attributes.Cryo}}
	c.Events.Emit(event.OnSpecialReactionContrib, e, ae)
	return ae.Snapshot.Stats[attributes.CD]
}

func dealStellar(c *core.Core, e *enemy.Enemy, actor int) {
	c.Events.Emit(event.OnEnemyDamage, e, &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: actor, AttackTag: attacks.AttackTagDirectStellarConduct},
	}, 1.0, false)
}

func TestSilverdawnLv90Stats(t *testing.T) {
	res, err := character.WeaponBaseStat(info.WeaponProfile{Level: 90, MaxLevel: 90}, catalog.WeaponMap[keys.Silverdawn])
	if err != nil {
		t.Fatal(err)
	}
	if got := math.Round(res[attributes.BaseATK]); got != 674 {
		t.Errorf("Lv90 base ATK %v, want 674", got)
	}
	if got := math.Round(res[attributes.CD]*1000) / 10; got != 44.1 {
		t.Errorf("Lv90 CRIT DMG %v, want 44.1", got)
	}
}

func TestSilverdawnBequest(t *testing.T) {
	c, w, partner, e := makeSilverdawnCore(t, 1)

	// another member's Skill does nothing
	c.Player.SetActive(partner.Index())
	c.Events.Emit(event.OnSkill)
	c.Player.SetActive(w.Index())
	if got := silverdawnATK(w); got != 0 {
		t.Fatalf("ATK%% %v after another member's Skill, want 0", got)
	}

	// 6s after an Elemental Skill: ATK +40% and Stellar Glimmer CRIT DMG +40%
	c.Events.Emit(event.OnSkill)
	if got := silverdawnATK(w); !near(got, 0.4) {
		t.Fatalf("ATK%% %v after her Skill, want 0.4", got)
	}
	for _, tag := range []attacks.AttackTag{attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl} {
		if got := silverdawnCD(w, tag); !near(got, 0.4) {
			t.Fatalf("CRIT DMG %v on tag %v, want 0.4", got, tag)
		}
	}
	if got := silverdawnCD(w, attacks.AttackTagElementalArt); got != 0 {
		t.Fatalf("CRIT DMG %v on a Skill hit, want 0", got)
	}
	// Stellar Swirl reaction DMG: on the wielder's own contribution only
	if got := silverdawnContribCD(c, e, w.Index(), attacks.AttackTagReactionStellarSwirl); !near(got, 0.4) {
		t.Fatalf("CRIT DMG %v on her Stellar Swirl contribution, want 0.4", got)
	}
	if got := silverdawnContribCD(c, e, partner.Index(), attacks.AttackTagReactionStellarSwirl); got != 0 {
		t.Fatalf("CRIT DMG %v on another member's contribution, want 0", got)
	}
	if got := silverdawnContribCD(c, e, w.Index(), attacks.AttackTagReactionLunarCharge); got != 0 {
		t.Fatalf("CRIT DMG %v on a Lunar-Charged contribution, want 0", got)
	}

	advance(c, 6*60+1)
	if got := silverdawnATK(w); got != 0 {
		t.Fatalf("ATK%% %v after 6s, want 0", got)
	}
	if got := silverdawnCD(w, attacks.AttackTagDirectStellarConduct); got != 0 {
		t.Fatalf("CRIT DMG %v after 6s, want 0", got)
	}

	// an Elemental Burst gives it too
	c.Events.Emit(event.OnBurst)
	if got := silverdawnATK(w); !near(got, 0.4) {
		t.Fatalf("ATK%% %v after her Burst, want 0.4", got)
	}
}

func TestSilverdawnEnergy(t *testing.T) {
	c, w, partner, e := makeSilverdawnCore(t, 1)

	// no Bequest needed; another member's Stellar Glimmer DMG does nothing
	dealStellar(c, e, partner.Index())
	if w.Energy != 0 {
		t.Fatalf("energy %v after another member's Stellar-Conduct DMG, want 0", w.Energy)
	}
	dealStellar(c, e, w.Index())
	if !near(w.Energy, 10) {
		t.Fatalf("energy %v, want 10", w.Energy)
	}
	// once every 18s
	advance(c, 18*60-1)
	dealStellar(c, e, w.Index())
	if !near(w.Energy, 10) {
		t.Fatalf("energy %v inside 18s, want 10", w.Energy)
	}
	advance(c, 2)
	// triggering a Stellar Glimmer reaction counts too
	c.Events.Emit(event.OnStellarSwirl, e, &info.AttackEvent{Info: info.AttackInfo{ActorIndex: w.Index()}})
	if !near(w.Energy, 20) {
		t.Fatalf("energy %v after 18s, want 20", w.Energy)
	}

	c5, w5, _, e5 := makeSilverdawnCore(t, 5)
	c5.Events.Emit(event.OnStellarConduct, e5, &info.AttackEvent{Info: info.AttackInfo{ActorIndex: w5.Index()}})
	if !near(w5.Energy, 12) {
		t.Fatalf("R5 energy %v, want 12", w5.Energy)
	}
}

func TestSilverdawnExtensions(t *testing.T) {
	c, w, _, e := makeSilverdawnCore(t, 1)

	// nothing to extend without a Bequest
	dealStellar(c, e, w.Index())
	if got := silverdawnATK(w); got != 0 {
		t.Fatalf("ATK%% %v without a Bequest, want 0", got)
	}

	// +3s per proc, once every 0.1s, up to 8 times: 6s + 8 x 3s = 30s
	start := c.F
	c.Events.Emit(event.OnSkill)
	for range 12 {
		advance(c, 7)
		dealStellar(c, e, w.Index())
	}
	advance(c, start+30*60-1-c.F)
	if got := silverdawnATK(w); !near(got, 0.4) {
		t.Fatalf("ATK%% %v just before 30s, want 0.4", got)
	}
	advance(c, 2)
	if got := silverdawnATK(w); got != 0 {
		t.Fatalf("ATK%% %v after 30s, want 0 (at most 8 extensions)", got)
	}

	// procs inside 0.1s extend once
	start = c.F
	c.Events.Emit(event.OnSkill)
	dealStellar(c, e, w.Index())
	advance(c, 5)
	dealStellar(c, e, w.Index())
	advance(c, start+9*60-1-c.F)
	if got := silverdawnATK(w); !near(got, 0.4) {
		t.Fatalf("ATK%% %v just before 9s, want 0.4", got)
	}
	advance(c, 2)
	if got := silverdawnATK(w); got != 0 {
		t.Fatalf("ATK%% %v after 9s, want 0 (one extension inside 0.1s)", got)
	}

	// a new Skill gives a fresh Bequest with 8 new extensions
	c.Events.Emit(event.OnSkill)
	for range 8 {
		advance(c, 7)
		dealStellar(c, e, w.Index())
	}
	start = c.F
	c.Events.Emit(event.OnSkill)
	for range 8 {
		advance(c, 7)
		dealStellar(c, e, w.Index())
	}
	advance(c, start+30*60-1-c.F)
	if got := silverdawnATK(w); !near(got, 0.4) {
		t.Fatalf("ATK%% %v just before 30s of a fresh Bequest, want 0.4", got)
	}
	advance(c, 2)
	if got := silverdawnATK(w); got != 0 {
		t.Fatalf("ATK%% %v after 30s of a fresh Bequest, want 0", got)
	}
}

// End to end: Ganyu's Elemental Skill action gives White Crown's Bequest.
func TestSilverdawnGanyuSkill(t *testing.T) {
	prof := testhelper.DefaultProfile(keys.Ganyu, keys.Silverdawn)
	prof.Weapon.Refine = 1
	c, chars, _ := makeCore(t, prof, testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey))
	ganyu := chars[0]

	before := ganyu.Stat(attributes.ATKP)
	exec(t, c, action.ActionSkill, keys.Ganyu, nil)
	if got := ganyu.Stat(attributes.ATKP) - before; !near(got, 0.4) {
		t.Fatalf("ATK%% gained from Ganyu's Skill %v, want 0.4", got)
	}
}
