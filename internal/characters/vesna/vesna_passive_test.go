package vesna

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// A4 in Radiance: +6% ATK per Cryo or Anemo party member (Vesna alone
// counts as one), x3 at C4.
func TestA4AndC4(t *testing.T) {
	for _, tc := range []struct {
		cons int
		want float64
	}{
		{0, 0.06},
		{4, 0.18},
	} {
		r := newRig(t, tc.cons, 6)
		base := r.v.Stat(attributes.ATKP)
		r.v.AddStatus(reactable.RadianceSwirlKey, 8*60, false)
		if got := r.v.Stat(attributes.ATKP) - base; !near(got, tc.want) {
			t.Errorf("C%v: A4 ATK%% %v, want %v", tc.cons, got, tc.want)
		}
	}

	// before the 4th ascension there is no A4
	r := newRig(t, 4, 0)
	base := r.v.Stat(attributes.ATKP)
	r.v.AddStatus(reactable.RadianceSwirlKey, 8*60, false)
	if got := r.v.Stat(attributes.ATKP) - base; got != 0 {
		t.Errorf("A4 without the ascension: %v", got)
	}
}

// C1: +20% Stellar Swirl DMG (direct and reaction) in Armed for Action only.
func TestC1StellarSwirlBonusInMode(t *testing.T) {
	direct := info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarSwirl}
	reaction := info.AttackInfo{AttackTag: attacks.AttackTagReactionStellarSwirl}
	other := info.AttackInfo{AttackTag: attacks.AttackTagElementalArt}

	r := newRig(t, 1, 6)
	if got := r.v.ReactBonus(direct); got != 0 {
		t.Errorf("outside the mode: %v, want 0", got)
	}
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	if got := r.v.ReactBonus(direct); !near(got, 0.2) {
		t.Errorf("direct in the mode: %v, want 0.2", got)
	}
	if got := r.v.ReactBonus(reaction); !near(got, 0.2) {
		t.Errorf("reaction in the mode: %v, want 0.2", got)
	}
	if got := r.v.ReactBonus(other); got != 0 {
		t.Errorf("Elemental Skill DMG in the mode: %v, want 0", got)
	}

	r = newRig(t, 0, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	if got := r.v.ReactBonus(direct); got != 0 {
		t.Errorf("C0 in the mode: %v, want 0", got)
	}
}

// Stellar Jubilee: +0.7% per 100 ATK, at most 14%.
func TestJubileeCap(t *testing.T) {
	r := newRig(t, 0, 6)
	if want := r.v.TotalAtk() / 100 * jubileePer100Atk; !near(r.v.jubileeBonus(), want) || want >= jubileeMax {
		t.Errorf("below the cap: %v, want %v (< %v)", r.v.jubileeBonus(), want, jubileeMax)
	}
	buff := make([]float64, attributes.EndStatType)
	buff[attributes.ATK] = 5000
	r.v.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("test-atk", -1),
		AffectedStat: attributes.ATK,
		Amount:       func() []float64 { return buff },
	})
	if got := r.v.jubileeBonus(); got != jubileeMax {
		t.Errorf("with %v ATK: %v, want %v", r.v.TotalAtk(), got, jubileeMax)
	}
}

// The burst blade samples Radiance when its gadget appears, burstGadgetThink
// frames before the hit, not at the press or at the hit.
func TestBurstRadianceSample(t *testing.T) {
	spawn := burstHitmark - burstGadgetThink
	for _, tc := range []struct {
		name    string
		radAt   int // frames after the press when Radiance starts
		stellar bool
	}{
		{"before the gadget", spawn - 5, true},
		{"after the gadget", spawn + 5, false},
	} {
		r := newRig(t, 0, 6)
		r.v.AddEnergy("test", 60)
		r.do(action.ActionBurst)
		r.tick(tc.radAt - 1)
		r.v.AddStatus(reactable.RadianceSwirlKey, 8*60, false)
		r.tick(burstHitmark - tc.radAt + 5)
		plain := len(r.hitsNamed("For the Tsaritsa! (Spirit Blade)"))
		star := len(r.hitsNamed("For the Tsaritsa! (Spirit Blade) (Stellar Swirl)"))
		if tc.stellar && (star != 1 || plain != 0) || !tc.stellar && (star != 0 || plain != 1) {
			t.Errorf("Radiance %v: %v plain and %v Stellar blades", tc.name, plain, star)
		}
	}
}
