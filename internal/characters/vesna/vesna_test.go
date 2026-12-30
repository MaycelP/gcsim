package vesna

import (
	"errors"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

type rig struct {
	t         *testing.T
	core      *core.Core
	v         *char
	hits      []info.AttackInfo
	particles int
}

// newRig sets up Vesna (talents 10/10/10) next to one Lv. 100 enemy, at
// Lv. 90/90 (ascension 6) or, with asc 0, Lv. 20/20.
func newRig(t *testing.T, cons, asc int) *rig {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Vesna, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	if asc == 0 {
		prof.Base.Level = 20
		prof.Base.MaxLevel = 20
	}
	prof.Talents = info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = trg.Key()

	r := &rig{t: t, core: c, v: c.Player.ByIndex(idx).Character.(*char)}
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		r.hits = append(r.hits, atk.Info)
	}, "vesna-test-hits")
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		r.particles++
	}, "vesna-test-particles")
	r.tick(1)
	return r
}

// toLv3 taps E, then uses Windborne Sword Lv. 1, Lv. 2 and Lv. 3 (with
// enough Sword Essence for the Lv. 3 at any constellation).
func (r *rig) toLv3() {
	r.t.Helper()
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill) // Lv. 1
	r.do(action.ActionSkill) // Lv. 2
	r.v.essence = essenceCost
	r.do(action.ActionSkill) // Lv. 3
}

func (r *rig) tick(n int) {
	for range n {
		r.core.F++
		if err := r.core.Tick(); err != nil {
			r.t.Fatal(err)
		}
	}
}

// do waits until a is ready, then executes it.
func (r *rig) do(a action.Action) {
	r.t.Helper()
	for range 2000 {
		err := r.core.Player.ReadyCheck(a, keys.Vesna, nil)
		switch {
		case err == nil:
			if err := r.core.Player.Exec(a, keys.Vesna, nil); err != nil {
				r.t.Fatal(err)
			}
			r.tick(1)
			return
		case errors.Is(err, player.ErrPlayerNotReady), errors.Is(err, player.ErrActionNotReady):
			r.tick(1)
		default:
			r.t.Fatal(err)
		}
	}
	r.t.Fatalf("action %v never became ready", a)
}

func (r *rig) ready(a action.Action) bool {
	ok, _ := r.v.ActionReady(a, nil)
	return ok
}

func (r *rig) hitsNamed(abil string) []info.AttackInfo {
	var out []info.AttackInfo
	for i := range r.hits {
		h := &r.hits[i]
		if h.Abil == abil {
			out = append(out, *h)
		}
	}
	return out
}

// near allows for the rounding of the game text (5 decimals).
func near(a, b float64) bool { return math.Abs(a-b) < 1e-5 }

// Lv. 10 values from the talent tables of the game text.
func TestTalentValuesMatchGameText(t *testing.T) {
	const lv10 = 9
	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"N1", attack[0][0][lv10], 0.799},
		{"N3 (x2)", attack[2][0][lv10], 0.55505},
		{"N6", attack[5][0][lv10], 1.428},
		{"Charged Attack", charge[lv10], 2.6299},
		{"Plunge", collision[lv10], 1.26378},
		{"Low Plunge", lowPlunge[lv10], 2.52703},
		{"High Plunge", highPlunge[lv10], 3.15639},
		{"Skill", skill[lv10], 0.72},
		{"Windborne Lv. 1", windborne[0][lv10], 0.72},
		{"Windborne Lv. 2", windborne[1][lv10], 1.08},
		{"Lv. 2 Spirit Blade", spiritBladeLv2[lv10], 2.016},
		{"Lv. 3 Spirit Blade", spiritBladeLv3[lv10], 0.8064},
		{"Lv. 3 final hit", spiritBladeLv3Final[lv10], 2.8224},
		{"Lv. 2 Spirit Blade Stellar Swirl", spiritBladeLv2SSw[lv10], 2.016},
		{"Lv. 3 Spirit Blade Stellar Swirl", spiritBladeLv3SSw[lv10], 0.8064},
		{"Lv. 3 final hit Stellar Swirl", spiritBladeLv3FinalSSw[lv10], 2.8224},
		{"Wind Pinion", pinion[lv10], 0.1872},
		{"Burst Spirit Blade", burst[lv10], 4.7376},
		{"Burst Spirit Blade Stellar Swirl", burstSSw[lv10], 4.7376},
		{"Armed for Action duration", skillModeDuration, 15},
		{"Skill CD", skillCD, 18},
		{"A1 duration", a1Duration, 20},
		{"A1 max stacks", a1MaxStacks, 6},
		{"A1 per stack", a1PerStack, 0.1},
		{"A4 ATK", a4AtkPerCryoAnemo, 0.06},
		{"A4 EM", a4EMPerOther, 25},
		{"C1", c1StellarSwirlBonus, 0.2},
		{"C2", c2AtkBonus, 0.4},
		{"C4 (x3)", 1 + c4A4Multiplier, 3},
		{"C6 window", c6Window, 5},
		{"C6 Transpose", c6TransposeDMG, 1.5},
		{"C6 Transpose Spirit Blade", c6TransposeBladeDMG, 2},
		{"C6 elevation", c6StellarSwirlElevate, 0.2},
	}
	for _, tc := range cases {
		if !near(tc.got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

// The tap skill enters Armed for Action with 60 Sword Essence; each Windborne
// Sword costs 30 and raises the level; the third level needs 30 more.
func TestSwordEssenceAndWindborneLevels(t *testing.T) {
	r := newRig(t, 0, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	if !r.v.inMode() || r.v.essence != 60 || r.v.wsLevel != 1 {
		t.Fatalf("after E: mode %v essence %v level %v, want true 60 1", r.v.inMode(), r.v.essence, r.v.wsLevel)
	}
	if len(r.hitsNamed("The Art of Victory")) != 1 {
		t.Errorf("want one tap skill hit")
	}

	r.do(action.ActionSkill)
	if r.v.essence != 30 || r.v.wsLevel != 2 {
		t.Errorf("after Lv. 1: essence %v level %v, want 30 2", r.v.essence, r.v.wsLevel)
	}
	r.do(action.ActionSkill)
	if r.v.essence != 0 || r.v.wsLevel != 3 {
		t.Errorf("after Lv. 2: essence %v level %v, want 0 3", r.v.essence, r.v.wsLevel)
	}
	r.tick(60)
	if r.ready(action.ActionSkill) {
		t.Errorf("Lv. 3 must not be ready with 0 Sword Essence")
	}

	// the burst adds 30 Sword Essence
	r.v.AddEnergy("test", 60)
	r.do(action.ActionBurst)
	if r.v.essence != 30 || !r.ready(action.ActionSkill) {
		t.Errorf("after burst: essence %v, Lv. 3 ready %v; want 30 true", r.v.essence, r.ready(action.ActionSkill))
	}
}

// Each Wind Pinion summon in Armed for Action gives 5 Sword Essence; N1
// summons one.
func TestPinionGivesEssence(t *testing.T) {
	r := newRig(t, 0, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionAttack)
	r.tick(attackHitmarks[0][0])
	if r.v.essence != 65 {
		t.Errorf("essence after N1 %v, want 65", r.v.essence)
	}
	r.tick(pinionTravel + 5)
	p := r.hitsNamed("Wind Pinion")
	if len(p) != 1 || !near(p[0].Mult, 0.1872) {
		t.Errorf("want one Wind Pinion at 18.72%%, got %v", p)
	}
	n := r.hitsNamed("Normal 0")
	if len(n) != 1 || n[0].Element != attributes.Anemo {
		t.Errorf("want one Anemo N1 in Armed for Action, got %v", n)
	}
}

// Using Windborne Sword at Lv. 3 three times ends Armed for Action and clears
// Sword Essence (four times at C1, whose first Lv. 3 is free).
func TestLv3CapEndsMode(t *testing.T) {
	for _, tc := range []struct {
		cons, uses int
		essence    float64
	}{
		{0, 3, 30 * 3},
		{1, 4, 30 * 3},
	} {
		r := newRig(t, tc.cons, 6)
		r.do(action.ActionSkill)
		r.tick(tapAbilityStart)
		r.do(action.ActionSkill) // Lv. 1
		r.do(action.ActionSkill) // Lv. 2
		r.v.essence = tc.essence
		for i := range tc.uses {
			if !r.v.inMode() {
				t.Fatalf("C%v: mode ended before Lv. 3 use %v", tc.cons, i+1)
			}
			r.do(action.ActionSkill)
		}
		r.tick(lv3CapExit + 1)
		if r.v.inMode() || r.v.essence != 0 {
			t.Errorf("C%v: after %v Lv. 3: mode %v essence %v, want false 0", tc.cons, tc.uses, r.v.inMode(), r.v.essence)
		}
		if got := len(r.hitsNamed("Spirit Blade (Lv. 3 Final Hit)")); got != tc.uses {
			t.Errorf("C%v: %v Lv. 3 final hits, want %v", tc.cons, got, tc.uses)
		}
	}
}

// Armed for Action lasts 15 s.
func TestModeDuration(t *testing.T) {
	r := newRig(t, 0, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.tick(15*60 - 2)
	if !r.v.inMode() {
		t.Fatal("mode ended before 15 s")
	}
	r.tick(3)
	if r.v.inMode() {
		t.Fatal("mode still on after 15 s")
	}
}

// Spirit Blades deal (100% + 10% x Disciplinary Action stacks) of their
// damage; each Windborne Sword gives a stack before its blades land.
func TestA1MultipliesSpiritBlades(t *testing.T) {
	r := newRig(t, 0, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill) // Lv. 1: 1 stack
	r.do(action.ActionSkill) // Lv. 2: 2 stacks
	r.tick(60)
	b := r.hitsNamed("Spirit Blade (Lv. 2)")
	if len(b) != 1 || !near(b[0].Mult, 2.016*1.2) {
		t.Errorf("want one Lv. 2 Spirit Blade at 201.6%% x 1.2, got %v", b)
	}
	if b[0].AttackTag != attacks.AttackTagElementalArt {
		t.Errorf("Spirit Blade outside Radiance must be Elemental Skill DMG")
	}

	// without A1 there is no bonus
	r = newRig(t, 0, 0)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill)
	r.do(action.ActionSkill)
	r.tick(60)
	if b := r.hitsNamed("Spirit Blade (Lv. 2)"); len(b) != 1 || !near(b[0].Mult, 2.016) {
		t.Errorf("want one Lv. 2 Spirit Blade at 201.6%% without A1, got %v", b)
	}
}

// C2: 6 stacks on entering Armed for Action and +40% ATK at 6 stacks.
func TestC2(t *testing.T) {
	r := newRig(t, 2, 6)
	atkp := r.v.Stat(attributes.ATKP)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	if r.v.a1.Count() != 6 {
		t.Fatalf("stacks %v, want 6", r.v.a1.Count())
	}
	if got := r.v.Stat(attributes.ATKP) - atkp; !near(got, 0.4) {
		t.Errorf("ATK%% gain %v, want 0.4", got)
	}
}

// C6: after a Lv. 3 Windborne Sword, a Normal Attack unleashes Windborne
// Sword: Transpose: 150% ATK, plus a Spirit Blade at 200% ATK (with the A1
// bonus) and a Wind Pinion in Armed for Action. One Transpose per Lv. 3.
func TestC6Transpose(t *testing.T) {
	r := newRig(t, 6, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill) // Lv. 1
	r.do(action.ActionSkill) // Lv. 2
	r.do(action.ActionSkill) // Lv. 3 (C1 free)
	if v, _ := r.v.Condition([]string{"transpose"}); v != 1 {
		t.Fatalf("transpose window not open after Lv. 3")
	}
	r.do(action.ActionAttack)
	stacks := r.v.a1.Count()
	essence := r.v.essence
	r.tick(transposeBladeHitmark + 10)

	tr := r.hitsNamed("Windborne Sword: Transpose")
	if len(tr) != 1 || !near(tr[0].Mult, 1.5) || tr[0].AttackTag != attacks.AttackTagNone || tr[0].Element != attributes.Anemo {
		t.Errorf("want one Anemo Transpose hit at 150%%, got %v", tr)
	}
	bl := r.hitsNamed("Windborne Sword: Transpose (Spirit Blade)")
	want := 2 * (1 + 0.1*float64(stacks))
	if len(bl) != 1 || !near(bl[0].Mult, want) {
		t.Errorf("want one Transpose Spirit Blade at %v, got %v", want, bl)
	}
	if len(r.hitsNamed("Normal 0")) != 0 {
		t.Errorf("the Normal Attack press must not deal N1")
	}
	if r.v.essence != essence+essencePinion {
		t.Errorf("essence %v, want %v (one Wind Pinion)", r.v.essence, essence+essencePinion)
	}
	if v, _ := r.v.Condition([]string{"transpose"}); v != 0 {
		t.Errorf("transpose window still open after Transpose")
	}

	// below C6 the same press is N1
	r = newRig(t, 5, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill)
	r.do(action.ActionSkill)
	r.do(action.ActionSkill)
	r.do(action.ActionAttack)
	r.tick(60)
	if len(r.hitsNamed("Windborne Sword: Transpose")) != 0 || len(r.hitsNamed("Normal 0")) != 1 {
		t.Errorf("below C6 a Normal Attack after Lv. 3 must be N1")
	}
}

// C6: the window lasts 5 s.
func TestC6WindowExpires(t *testing.T) {
	r := newRig(t, 6, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill)
	r.do(action.ActionSkill)
	r.do(action.ActionSkill)
	r.tick(5*60 + 1)
	if r.v.transposeReady() {
		t.Errorf("transpose window open after 5 s")
	}
}

// In Radiance: Stellar Swirl, Spirit Blades become Stellar Swirl DMG (no
// Elemental Gauge, DEF ignored) and get Stellar Jubilee: +0.7% Base DMG per
// 100 ATK, max 14%.
func TestRadianceSpiritBlades(t *testing.T) {
	r := newRig(t, 0, 6)
	r.do(action.ActionSkill)
	r.tick(tapAbilityStart)
	r.do(action.ActionSkill) // Lv. 1
	r.v.AddStatus(reactable.RadianceSwirlKey, 8*60, false)
	r.do(action.ActionSkill) // Lv. 2
	r.tick(60)
	b := r.hitsNamed("Spirit Blade (Lv. 2) (Stellar Swirl)")
	if len(b) != 1 {
		t.Fatalf("want one Stellar Swirl Lv. 2 Spirit Blade, got %v", r.hits)
	}
	h := b[0]
	if h.AttackTag != attacks.AttackTagDirectStellarSwirl || h.Durability != 0 || h.IgnoreDefPercent != 1 {
		t.Errorf("tag %v durability %v def ignore %v", h.AttackTag, h.Durability, h.IgnoreDefPercent)
	}
	if !near(h.Mult, 2.016*1.2) {
		t.Errorf("mult %v, want %v", h.Mult, 2.016*1.2)
	}
	if want := min(r.v.TotalAtk()/100*0.007, 0.14); !near(h.BaseDmgBonus, want) {
		t.Errorf("base DMG bonus %v, want %v", h.BaseDmgBonus, want)
	}
}
