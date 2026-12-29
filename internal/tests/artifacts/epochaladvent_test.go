package artifacts

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/artifacts/epochaladvent"
	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/ganyu"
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

// makeEpochalCore returns a core with the wearer (active) and a partner.
func makeEpochalCore(t *testing.T, count int) (*core.Core, *character.CharWrapper, *character.CharWrapper, *enemy.Enemy) {
	t.Helper()
	c, chars, e := makeCore(t,
		profile(testhelper.TestCharKey, keys.EpochalAdvent, count),
		profile(testhelper.TestCharKey, keys.EpochalAdvent, 0),
	)
	return c, chars[0], chars[1], e
}

// epochalCR is the CRIT Rate that the set's attack mods add to a hit of the wearer.
func epochalCR(w *character.CharWrapper, tag attacks.AttackTag, ele attributes.Element) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: w.Index(), AttackTag: tag, Element: ele}}
	w.ApplyAttackMods(ae, nil)
	return ae.Snapshot.Stats[attributes.CR]
}

func epochalCryoCR(w *character.CharWrapper) float64 {
	return epochalCR(w, attacks.AttackTagElementalArt, attributes.Cryo)
}

// epochalContribCR is the CRIT Rate added to a contribution to a special reaction.
func epochalContribCR(c *core.Core, e *enemy.Enemy, actor int, tag attacks.AttackTag, ele attributes.Element) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, AttackTag: tag, Element: ele}}
	c.Events.Emit(event.OnSpecialReactionContrib, e, ae)
	return ae.Snapshot.Stats[attributes.CR]
}

func TestEpochalAdventTwoPiece(t *testing.T) {
	_, chars, _ := makeCore(t,
		profile(testhelper.TestCharKey, keys.EpochalAdvent, 2),
		profile(testhelper.TestCharKey, keys.EpochalAdvent, 0),
	)
	w := chars[0]
	if got := w.Stat(attributes.ATKP); !near(got, 0.18) {
		t.Fatalf("2pc ATK%% %v, want 0.18", got)
	}
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("2pc CRIT Rate %v, want 0", got)
	}
}

func TestEpochalAdventUndyingRadiance(t *testing.T) {
	c, w, partner, e := makeEpochalCore(t, 4)

	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v without a Starspark, want 0", got)
	}
	// another member's Skill gives none
	c.Player.SetActive(partner.Index())
	c.Events.Emit(event.OnSkill)
	c.Player.SetActive(w.Index())
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v after another member's Skill, want 0", got)
	}

	c.Events.Emit(event.OnSkill)
	// Cryo DMG +20% CRIT Rate; a further 20% if it is Stellar Glimmer reaction DMG
	if got := epochalCryoCR(w); !near(got, 0.2) {
		t.Fatalf("Cryo CRIT Rate %v, want 0.2", got)
	}
	for _, tag := range []attacks.AttackTag{attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl} {
		if got := epochalCR(w, tag, attributes.Cryo); !near(got, 0.4) {
			t.Fatalf("Cryo CRIT Rate %v on tag %v, want 0.4", got, tag)
		}
	}
	if got := epochalCR(w, attacks.AttackTagDirectStellarConduct, attributes.Electro); got != 0 {
		t.Fatalf("Electro CRIT Rate %v, want 0", got)
	}
	// Stellar Swirl reaction DMG: on the wearer's own Cryo contribution (a Detonation), not on
	// an Anemo one (the first Stellar Swirl hit) and not on the combined hit
	if got := epochalContribCR(c, e, w.Index(), attacks.AttackTagReactionStellarSwirl, attributes.Cryo); !near(got, 0.4) {
		t.Fatalf("CRIT Rate %v on her Cryo Stellar Swirl contribution, want 0.4", got)
	}
	if got := epochalContribCR(c, e, w.Index(), attacks.AttackTagReactionStellarSwirl, attributes.Anemo); got != 0 {
		t.Fatalf("CRIT Rate %v on her Anemo Stellar Swirl contribution, want 0", got)
	}
	if got := epochalContribCR(c, e, partner.Index(), attacks.AttackTagReactionStellarSwirl, attributes.Cryo); got != 0 {
		t.Fatalf("CRIT Rate %v on another member's contribution, want 0", got)
	}
	if got := epochalCR(w, attacks.AttackTagReactionStellarSwirl, attributes.Cryo); got != 0 {
		t.Fatalf("CRIT Rate %v on the combined Stellar Swirl hit, want 0", got)
	}

	// on-field she loses 1 Starspark every 3s
	advance(c, 3*60+1)
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v after her only Starspark was lost, want 0", got)
	}

	// a Normal Attack gives one too
	c.Events.Emit(event.OnActionExec, w.Index(), action.ActionAttack, map[string]int{})
	if got := epochalCryoCR(w); !near(got, 0.2) {
		t.Fatalf("CRIT Rate %v after a Normal Attack, want 0.2", got)
	}
	// a Charged Attack does not
	advance(c, 3*60+1)
	c.Events.Emit(event.OnActionExec, w.Index(), action.ActionCharge, map[string]int{})
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v after a Charged Attack, want 0", got)
	}
}

func TestEpochalAdventStarsparkLoss(t *testing.T) {
	c, w, partner, _ := makeEpochalCore(t, 4)

	// at most 2 Starsparks; a second one does not restart the 3s timer
	c.Events.Emit(event.OnSkill)
	advance(c, 2*60)
	c.Events.Emit(event.OnBurst)
	c.Events.Emit(event.OnSkill)
	advance(c, 60+1)
	if got := epochalCryoCR(w); !near(got, 0.2) {
		t.Fatalf("CRIT Rate %v with 1 of 2 Starsparks left, want 0.2", got)
	}
	advance(c, 3*60)
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v after 6s, want 0 (at most 2 Starsparks)", got)
	}

	// off-field no Starspark is lost, and Undying Radiance holds
	c.Events.Emit(event.OnSkill)
	advance(c, 60)
	swap(c, partner)
	advance(c, 20*60)
	if got := epochalCryoCR(w); !near(got, 0.2) {
		t.Fatalf("CRIT Rate %v after 20s off-field, want 0.2", got)
	}

	// back on-field, a new 3s timer starts
	swap(c, w)
	advance(c, 3*60-1)
	if got := epochalCryoCR(w); !near(got, 0.2) {
		t.Fatalf("CRIT Rate %v just before 3s back on-field, want 0.2", got)
	}
	advance(c, 2)
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v after 3s back on-field, want 0", got)
	}
}

// The loss timer is extended by the wearer's hitlag.
func TestEpochalAdventLossTimerHitlag(t *testing.T) {
	c, w, _, _ := makeEpochalCore(t, 4)
	c.Events.Emit(event.OnSkill)
	advance(c, 60)
	w.ApplyHitlag(0, 60) // 60 frames frozen
	advance(c, 150)
	if got := epochalCryoCR(w); !near(got, 0.2) {
		t.Fatalf("CRIT Rate %v 3.5s after the Starspark with 1s of hitlag, want 0.2", got)
	}
	advance(c, 31)
	if got := epochalCryoCR(w); got != 0 {
		t.Fatalf("CRIT Rate %v 4s after the Starspark with 1s of hitlag, want 0", got)
	}
}

// Two wearers each hold their own Starsparks.
func TestEpochalAdventTwoWearers(t *testing.T) {
	c, chars, _ := makeCore(t,
		profile(testhelper.TestCharKey, keys.EpochalAdvent, 4),
		profile(keys.Ganyu, keys.EpochalAdvent, 4),
	)
	first, second := chars[0], chars[1]

	c.Events.Emit(event.OnSkill)
	if got := epochalCryoCR(first); !near(got, 0.2) {
		t.Fatalf("active wearer CRIT Rate %v after her Skill, want 0.2", got)
	}
	if got := epochalCryoCR(second); got != 0 {
		t.Fatalf("other wearer CRIT Rate %v after the active wearer's Skill, want 0", got)
	}

	c.Events.Emit(event.OnActionExec, second.Index(), action.ActionAttack, map[string]int{})
	if got := epochalCryoCR(second); !near(got, 0.2) {
		t.Fatalf("other wearer CRIT Rate %v after her Normal Attack, want 0.2", got)
	}
}

// End to end: Ganyu's Elemental Skill action gives a Starspark, and her Cryo Skill hit gets the
// CRIT Rate.
func TestEpochalAdventGanyuSkill(t *testing.T) {
	skillCR := func(count int) float64 {
		c, chars, _ := makeCore(t,
			profile(keys.Ganyu, keys.EpochalAdvent, count),
			profile(keys.Beidou, keys.EpochalAdvent, 0),
		)
		ganyu := chars[0]
		cr := -1.0
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae, ok := args[1].(*info.AttackEvent)
			if !ok || ae.Info.ActorIndex != ganyu.Index() || ae.Info.AttackTag != attacks.AttackTagElementalArt {
				return
			}
			if cr < 0 {
				cr = ae.Snapshot.Stats[attributes.CR]
			}
		}, "epochal-test-ganyu-skill")
		exec(t, c, action.ActionSkill, keys.Ganyu, nil)
		advance(c, 30)
		if cr < 0 {
			t.Fatal("Ganyu's Skill did not hit")
		}
		return cr
	}
	if got := skillCR(4) - skillCR(2); !near(got, 0.2) {
		t.Fatalf("4pc CRIT Rate on Ganyu's Skill hit %v, want 0.2", got)
	}
}
