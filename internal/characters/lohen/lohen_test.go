package lohen

// Behaviour tests for Lohen, against the game's talent tables (6 significant
// digits) and descriptions.

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/nicole"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	_ "github.com/genshinsim/gcsim/internal/weapons/spear/beginners"
	_ "github.com/genshinsim/gcsim/internal/weapons/sword/dullblade"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// ---- rig -----------------------------------------------------------------------

type rigOpt struct {
	cons        int
	talents     *info.TalentProfile // nil = 1/10/10
	params      map[string]int
	party       []keys.Char // teammates after Lohen
	mateTalents *info.TalentProfile
	hitlag      bool // hitlag and defense halt on, as in gcsim's default settings
}

type dmgRec struct {
	f    int
	info info.AttackInfo
	cd   float64 // the hit's snapshot CRIT DMG
	dmgP float64 // the hit's DMG% after attack mods
	dmg  float64
}

type rig struct {
	t         *testing.T
	c         *core.Core
	l         *char
	lIdx      int
	idx       map[keys.Char]int
	trg       *enemy.Enemy
	dmg       []dmgRec
	particles int
}

func newRig(t *testing.T, o rigOpt) *rig {
	t.Helper()
	c, _ := core.New(core.Opt{Seed: 1, Debug: true, EnableHitlag: o.hitlag, DefHalt: o.hitlag})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)

	prof := testhelper.DefaultProfile(keys.Lohen, keys.BeginnersProtector)
	prof.Weapon.Refine = 1
	prof.Base.Cons = o.cons
	prof.Talents = info.TalentProfile{Attack: 1, Skill: 10, Burst: 10}
	if o.talents != nil {
		prof.Talents = *o.talents
	}
	for k, v := range o.params {
		prof.Params[k] = v
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding lohen: %v", err)
	}
	r := &rig{t: t, c: c, lIdx: idx, idx: map[keys.Char]int{keys.Lohen: idx}, trg: e}
	for _, k := range o.party {
		p := testhelper.DefaultProfile(k, keys.DullBlade)
		p.Weapon.Refine = 1
		if o.mateTalents != nil {
			p.Talents = *o.mateTalents
		}
		i, err := c.AddChar(p)
		if err != nil {
			t.Fatalf("error adding %v: %v", k, err)
		}
		r.idx[k] = i
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	r.l = c.Player.ByIndex(idx).Character.(*char)

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		d, _ := args[2].(float64)
		r.dmg = append(r.dmg, dmgRec{c.F, ae.Info, ae.Snapshot.Stats[attributes.CD], ae.Snapshot.Stats[attributes.DmgP], d})
	}, "lohen-test-dmg")
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		if p, ok := args[0].(character.Particle); ok && p.Source == keys.Lohen.String() {
			r.particles++
		}
	}, "lohen-test-particles")
	r.tick(1)
	return r
}

func (r *rig) tick(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

func (r *rig) tickTo(f int) {
	for r.c.F < f {
		r.tick(1)
	}
}

func (r *rig) skillReady() bool {
	return r.c.Player.ReadyCheck(action.ActionSkill, keys.Lohen, map[string]int{}) == nil
}

func (r *rig) waitReady(a action.Action, k keys.Char, p map[string]int) {
	r.t.Helper()
	for i := 0; ; i++ {
		err := r.c.Player.ReadyCheck(a, k, p)
		if err == nil {
			return
		}
		if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) {
			r.t.Fatalf("unexpected ready error for %v: %v", a, err)
		}
		if i > 3000 {
			r.t.Fatalf("%v not ready after 3000 frames", a)
		}
		r.tick(1)
	}
}

// do executes an action and returns its press frame.
func (r *rig) do(a action.Action) int {
	r.t.Helper()
	return r.doChar(a, keys.Lohen)
}

func (r *rig) doChar(a action.Action, k keys.Char) int {
	r.t.Helper()
	p := map[string]int{}
	r.waitReady(a, k, p)
	f := r.c.F
	if err := r.c.Player.Exec(a, k, p); err != nil {
		r.t.Fatalf("exec %v: %v", a, err)
	}
	return f
}

func (r *rig) settle() {
	for !r.c.Player.CanQueueNextAction() {
		r.tick(1)
	}
}

func (r *rig) swapTo(k keys.Char) {
	r.t.Helper()
	r.settle()
	r.doChar(action.ActionSwap, k)
	for i := 0; r.c.Player.ActiveChar().Base.Key != k; i++ {
		if i > 120 {
			r.t.Fatalf("swap to %v did not complete", k)
		}
		r.tick(1)
	}
}

// enter presses the Skill outside the mode and returns the press frame.
func (r *rig) enter() int {
	r.t.Helper()
	r.settle()
	p := r.do(action.ActionSkill)
	if !r.l.inMode() {
		r.t.Fatalf("not in the mode right after the press")
	}
	return p
}

// noA3 removes High Spirits so the base Skill level is used.
func (r *rig) noA3() { r.l.DeleteStatus(highSpiritsKey) }

// fillJoy plays N1C until Joy is 100 (2[N1C]).
func (r *rig) fillJoy() {
	r.t.Helper()
	for i := 0; r.l.joy < joyMax; i++ {
		if i > 10 {
			r.t.Fatalf("joy stuck at %v", r.l.joy)
		}
		r.settle()
		r.do(action.ActionAttack)
		r.settle()
		r.do(action.ActionCharge)
		r.settle()
		r.tick(25) // let the CA's hits land
	}
}

func (r *rig) hitsPrefix(prefix string) []dmgRec {
	var out []dmgRec
	for i := range r.dmg {
		d := &r.dmg[i]
		if len(d.info.Abil) >= len(prefix) && d.info.Abil[:len(prefix)] == prefix && d.info.ActorIndex == r.lIdx {
			out = append(out, *d)
		}
	}
	return out
}

func (r *rig) hitsNamed(abil string) []dmgRec {
	var out []dmgRec
	for i := range r.dmg {
		d := &r.dmg[i]
		if d.info.Abil == abil && d.info.ActorIndex == r.lIdx {
			out = append(out, *d)
		}
	}
	return out
}

// mateHit emits a teammate's landed hit of dmg on the target.
func (r *rig) mateHit(k keys.Char, tag attacks.AttackTag, dmg float64) {
	ae := &info.AttackEvent{Info: info.AttackInfo{
		ActorIndex: r.idx[k],
		Abil:       "scripted",
		AttackTag:  tag,
		Element:    attributes.Hydro,
	}}
	r.c.Events.Emit(event.OnEnemyDamage, r.trg, ae, dmg, false)
}

func (r *rig) baseATK() float64 { return r.l.Stat(attributes.BaseATK) }

func approx(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func wantMult(t *testing.T, what string, got, want float64) {
	t.Helper()
	if !approx(got, want, 1e-5) {
		t.Errorf("%s: Mult %.6f, want %.6f", what, got, want)
	}
}

func wantMults(t *testing.T, r *rig, want map[string][]float64) {
	t.Helper()
	for abil, ms := range want {
		hs := r.hitsNamed(abil)
		if len(hs) != len(ms) {
			t.Fatalf("%s: %d hits, want %d", abil, len(hs), len(ms))
		}
		for i := range hs {
			h := &hs[i]
			wantMult(t, abil, h.info.Mult, ms[i])
		}
	}
}

func (r *rig) string5() {
	for range 5 {
		r.do(action.ActionAttack)
	}
	r.settle()
	r.tick(40)
}

// ---- 1. multipliers ------------------------------------------------------------

func TestMultipliers(t *testing.T) {
	r := newRig(t, rigOpt{})

	// outside the mode: Physical, NA rows, the Lohen ICD group
	r.string5()
	r.do(action.ActionCharge)
	r.settle()
	r.tick(40)
	wantMults(t, r, map[string][]float64{
		"Normal 0": {0.539917}, "Normal 1": {0.564427}, "Normal 2": {0.254199, 0.254199, 0.254199},
		"Normal 3": {0.752259}, "Normal 4": {0.368579, 0.552868}, "Charge 0": {0.65876}, "Charge 1": {0.65876},
	})
	for _, d := range r.hitsPrefix("Normal") {
		if d.info.Element != attributes.Physical || d.info.ICDGroup != attacks.ICDGroupLohenElementalArt || d.info.ICDTag != attacks.ICDTagNormalAttack {
			t.Errorf("%s outside the mode: %v %v/%v, want Physical NormalAttack/LohenElementalArt", d.info.Abil, d.info.Element, d.info.ICDTag, d.info.ICDGroup)
		}
	}

	// in the mode, A3 off
	r.enter()
	r.noA3()
	r.settle()
	r.string5()
	r.do(action.ActionCharge)
	r.settle()
	r.tick(40)
	wantMults(t, r, map[string][]float64{
		"Masterstroke 0": {1.60092}, "Masterstroke 1": {1.67359}, "Masterstroke 2": {0.753729, 0.753729, 0.753729},
		"Masterstroke 3": {2.23054}, "Masterstroke 4": {1.09288, 1.63932},
		"Masterstroke Charge 0": {1.9533}, "Masterstroke Charge 1": {1.9533},
	})
	for _, d := range r.hitsPrefix("Masterstroke") {
		if d.info.Element != attributes.Cryo || !d.info.IgnoreInfusion || d.info.ICDGroup != attacks.ICDGroupLohenElementalArt {
			t.Errorf("%s: %v IgnoreInfusion=%v group %v, want Cryo, infusion ignored, LohenElementalArt", d.info.Abil, d.info.Element, d.info.IgnoreInfusion, d.info.ICDGroup)
		}
	}

	// Etched at Will 0
	r.l.joy = joyMax
	r.do(action.ActionSkill)
	r.settle()
	r.tick(60)
	et := r.hitsPrefix(etchedAbil)
	if len(et) != 4 {
		t.Fatalf("etched: %d hits, want 4", len(et))
	}
	for _, d := range et {
		wantMult(t, d.info.Abil, d.info.Mult, 1.08)
	}

	// burst (Will 0)
	r.l.Energy = r.l.EnergyMax
	r.do(action.ActionBurst)
	r.settle()
	r.tick(120)
	bu := r.hitsPrefix(burstAbil)
	if len(bu) != 6 {
		t.Fatalf("burst: %d hits, want 6", len(bu))
	}
	for _, d := range bu {
		wantMult(t, d.info.Abil, d.info.Mult, 2.1384)
	}
}

func TestMultipliersA3(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.enter() // High Spirits on: Skill Lv11
	r.settle()
	r.do(action.ActionAttack)
	r.settle()
	r.tick(20)
	wantMult(t, "mode N1 with A3", r.hitsNamed("Masterstroke 0")[0].info.Mult, 1.71392)
	r.l.joy = joyMax
	r.do(action.ActionSkill)
	r.settle()
	r.tick(60)
	for _, d := range r.hitsPrefix(etchedAbil) {
		wantMult(t, "etched with A3", d.info.Mult, 1.14)
	}
}

func TestMultipliersC5(t *testing.T) {
	r := newRig(t, rigOpt{cons: 5, talents: &info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}})
	// burst outside the mode (C4 would max Will in the mode)
	r.l.Energy = r.l.EnergyMax
	r.do(action.ActionBurst)
	r.settle()
	r.tick(120)
	for _, d := range r.hitsPrefix(burstAbil) {
		wantMult(t, "C5 burst", d.info.Mult, 2.5245)
	}
	r.enter() // A3: Skill Lv14
	r.settle()
	r.do(action.ActionAttack)
	r.settle()
	r.tick(20)
	wantMult(t, "C5 mode N1 with A3", r.hitsNamed("Masterstroke 0")[0].info.Mult, 2.05294)
	r.l.joy = joyMax
	r.do(action.ActionSkill)
	r.settle()
	r.tick(60)
	for _, d := range r.hitsPrefix(etchedAbil) {
		wantMult(t, "C5 etched with A3", d.info.Mult, 1.35)
	}
}

// ---- 2. mode timer --------------------------------------------------------------

func TestModeTimer(t *testing.T) {
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
	p := r.enter()
	r.tickTo(p + 779)
	if !r.l.inMode() {
		t.Fatalf("mode ended before 780 f")
	}
	r.tickTo(p + 781)
	if r.l.inMode() {
		t.Fatalf("mode still live at press + 781")
	}

	// a burst at +500 moves the end by 99 f
	r.tickTo(p + 1100)
	p = r.enter()
	r.tickTo(p + 500)
	r.l.Energy = r.l.EnergyMax
	b := r.do(action.ActionBurst)
	if b != p+500 {
		t.Fatalf("burst pressed at %v, want %v", b, p+500)
	}
	r.tickTo(p + 780 + 98)
	if !r.l.inMode() {
		t.Errorf("mode ended before 780 + 99 f after a burst")
	}
	r.tickTo(p + 780 + 100)
	if r.l.inMode() {
		t.Errorf("mode still live after 780 + 99 f")
	}

	// the cap: never more than 20 s remaining
	r.tickTo(p + 1100)
	r.settle()
	r.enter()
	r.l.extendMode(5000, "test")
	if got := r.l.StatusDuration(modeKey); got != modeCap {
		t.Errorf("remaining after a huge extension %v, want %v", got, modeCap)
	}

	// swapping out ends it
	r.swapTo(keys.Xingqiu)
	if r.l.inMode() {
		t.Errorf("mode survived a swap")
	}
}

// ---- 3. Joy ---------------------------------------------------------------------

func TestJoy(t *testing.T) {
	r := newRig(t, rigOpt{})
	// out of the mode: nothing
	r.string5()
	if r.l.joy != 0 {
		t.Fatalf("joy %v outside the mode", r.l.joy)
	}

	r.enter()
	r.settle()
	// N1 + N2 + N3: N3's hits 1 and 2 are 4 f apart (one gate), hit 3 counts
	for range 3 {
		r.do(action.ActionAttack)
	}
	r.settle()
	r.tick(30)
	if want := 4 * joyNA; r.l.joy != want {
		t.Errorf("joy after N1-N3 %v, want %v (N3's first two hits share the 6 f gate)", r.l.joy, want)
	}
	if r.skillReady() {
		t.Errorf("etched ready below 100 joy")
	}

	// fresh mode: 2[N1C] = 6 hits -> ready; each CA hit counts
	r2 := newRig(t, rigOpt{})
	r2.enter()
	r2.settle()
	r2.do(action.ActionAttack)
	r2.settle()
	r2.do(action.ActionCharge)
	r2.settle()
	r2.tick(25)
	if want := 3 * joyNA; r2.l.joy != want {
		t.Errorf("joy after one N1C %v, want %v (CA hits A and B each count)", r2.l.joy, want)
	}
	r2.fillJoy()
	if !r2.skillReady() {
		t.Errorf("etched not ready at %v joy", r2.l.joy)
	}

	// after 3 Etched no more Joy
	for i := range 3 {
		r2.l.joy = joyMax
		r2.settle()
		r2.do(action.ActionSkill)
		r2.settle()
		r2.tick(40)
		_ = i
	}
	r2.settle()
	r2.do(action.ActionAttack)
	r2.settle()
	r2.tick(20)
	if r2.l.joy != 0 {
		t.Errorf("joy %v after the 3rd Etched, want 0", r2.l.joy)
	}
	if r2.skillReady() {
		t.Errorf("a 4th Etched is ready at C0")
	}
}

// ---- 4. Will to Win ---------------------------------------------------------------

func TestWill(t *testing.T) {
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu, keys.Nicole}})
	base := r.baseATK()

	// outside the mode: nothing
	r.mateHit(keys.Xingqiu, attacks.AttackTagNormal, 10*base)
	if r.l.will != 0 {
		t.Fatalf("will %v outside the mode", r.l.will)
	}

	r.enter()
	r.mateHit(keys.Xingqiu, attacks.AttackTagNormal, 10*base)
	if r.l.will != 20 {
		t.Errorf("10 x Base ATK: will %v, want 20", r.l.will)
	}
	// same member within 6 f: the success gate holds
	r.mateHit(keys.Xingqiu, attacks.AttackTagNormal, 10*base)
	if r.l.will != 20 {
		t.Errorf("second success within 6 f: will %v, want 20", r.l.will)
	}
	// another member has its own gate; 9.99 x -> +1
	r.mateHit(keys.Nicole, attacks.AttackTagNormal, 9.99*base)
	if r.l.will != 21 {
		t.Errorf("9.99 x Base ATK: will %v, want 21", r.l.will)
	}
	// Lohen's own hits: nothing
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.lIdx, AttackTag: attacks.AttackTagNormal}}
	r.c.Events.Emit(event.OnEnemyDamage, r.trg, ae, 100*base, false)
	if r.l.will != 21 {
		t.Errorf("own hit: will %v, want 21", r.l.will)
	}
	// A1 (Lv90 = ascension 6): 30 x -> +20 +60
	r.tick(7)
	r.mateHit(keys.Xingqiu, attacks.AttackTagNormal, 30*base)
	if r.l.will != 100 {
		t.Errorf("30 x with A1: will %v, want 100 (21 + 80 capped at 100)", r.l.will)
	}

	// reaction damage does not count; a direct Lunar hit is the member's attack
	r0 := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
	r0.enter()
	r0.mateHit(keys.Xingqiu, attacks.AttackTagSuperconductDamage, 5)
	if r0.l.will != 0 {
		t.Errorf("superconduct gave %v", r0.l.will)
	}
	r0.mateHit(keys.Xingqiu, attacks.AttackTagDirectLunarCharged, 5)
	if r0.l.will != 1 {
		t.Errorf("a direct Lunar hit is the member's attack: will %v, want 1", r0.l.will)
	}
}

func TestWillC1(t *testing.T) {
	r := newRig(t, rigOpt{cons: 1, party: []keys.Char{keys.Xingqiu, keys.Nicole}})
	base := r.baseATK()
	r.enter()
	r.mateHit(keys.Xingqiu, attacks.AttackTagNormal, 10*base)
	if r.l.will != 100 {
		t.Errorf("C1 success: will %v, want 100", r.l.will)
	}
	r.mateHit(keys.Nicole, attacks.AttackTagNormal, 1)
	if r.l.will != 105 {
		t.Errorf("C1 fail: will %v, want 105", r.l.will)
	}
	for range 5 {
		r.tick(7)
		r.mateHit(keys.Xingqiu, attacks.AttackTagNormal, 30*base)
	}
	if r.l.will != 300 {
		t.Errorf("C1 cap: will %v, want 300", r.l.will)
	}
}

// ---- 5. Etched ---------------------------------------------------------------------

func TestEtched(t *testing.T) {
	for _, tc := range []struct{ w, mult float64 }{{0, 1.08}, {50, 1.296}, {100, 1.512}} {
		r := newRig(t, rigOpt{})
		r.enter()
		r.noA3()
		r.fillJoy()
		r.l.will = tc.w
		r.settle()
		p := r.do(action.ActionSkill)
		if r.l.will != 0 || r.l.joy != 0 {
			t.Errorf("W=%v: will %v joy %v right after the press, want 0 / 0", tc.w, r.l.will, r.l.joy)
		}
		r.settle()
		r.tick(60)
		et := r.hitsPrefix(etchedAbil)
		if len(et) != 4 {
			t.Fatalf("W=%v: %d etched hits, want 4", tc.w, len(et))
		}
		wantF := []int{13, 20, 32, 39}
		for i, d := range et {
			wantMult(t, d.info.Abil, d.info.Mult, tc.mult)
			if d.info.AttackTag != attacks.AttackTagElementalArt || d.info.Element != attributes.Cryo ||
				d.info.ICDTag != attacks.ICDTagLohenEtched || d.info.ICDGroup != attacks.ICDGroupDefault {
				t.Errorf("%s: %+v, want Skill DMG, Cryo, LohenEtched / default", d.info.Abil, d.info)
			}
			if !approx(float64(d.f-p), float64(wantF[i]), 1) {
				t.Errorf("%s at press + %v, want %v", d.info.Abil, d.f-p, wantF[i])
			}
			applied := d.info.Durability > 0
			if applied != (i == 0 || i == 3) {
				t.Errorf("%s applied Cryo = %v", d.info.Abil, applied)
			}
		}
	}
}

// ---- 6. burst ---------------------------------------------------------------------

func TestBurst(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.enter()
	r.l.will = 100
	r.l.Energy = r.l.EnergyMax
	r.settle()
	p := r.do(action.ActionBurst)
	r.settle()
	r.tick(200)
	bu := r.hitsPrefix(burstAbil)
	if len(bu) != 6 {
		t.Fatalf("%d burst hits, want 6", len(bu))
	}
	wantF := []int{100, 124, 130, 136, 142, 166}
	for i, d := range bu {
		wantMult(t, d.info.Abil, d.info.Mult, 2.1384*1.4)
		if !approx(float64(d.f-p), float64(wantF[i]), 1) {
			t.Errorf("%s at press + %v, want %v", d.info.Abil, d.f-p, wantF[i])
		}
		applied := d.info.Durability > 0
		if applied != (i == 0 || i == 3) {
			t.Errorf("%s applied Cryo = %v", d.info.Abil, applied)
		}
	}
	if r.l.will != 0 {
		t.Errorf("will %v after the burst gadget, want 0", r.l.will)
	}

	// outside the mode: x1
	r2 := newRig(t, rigOpt{})
	r2.l.Energy = r2.l.EnergyMax
	r2.do(action.ActionBurst)
	r2.settle()
	r2.tick(200)
	for _, d := range r2.hitsPrefix(burstAbil) {
		wantMult(t, d.info.Abil, d.info.Mult, 2.1384)
	}
}

// ---- 7. ICD ---------------------------------------------------------------------------

func TestICD(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.enter()
	r.settle()
	r.string5()
	hs := r.hitsPrefix("Masterstroke")
	if len(hs) != 8 {
		t.Fatalf("%d mode NA hits, want 8", len(hs))
	}
	for i, d := range hs {
		if applied := d.info.Durability > 0; applied != (i%2 == 0) {
			t.Errorf("mode NA hit %d applied Cryo = %v, want %v", i+1, applied, i%2 == 0)
		}
	}

	// reset 5 s after the first hit: 3 hits (1,0,1), wait, the next applies
	r2 := newRig(t, rigOpt{})
	r2.enter()
	r2.settle()
	r2.do(action.ActionAttack)
	r2.do(action.ActionAttack)
	r2.settle()
	r2.tick(20)
	first := r2.hitsPrefix("Masterstroke")[0].f
	r2.do(action.ActionAttack) // N3: hits 3, 4, 5 -> 1, 0, 1
	r2.settle()
	r2.tick(30)
	n := len(r2.hitsPrefix("Masterstroke"))
	if n != 5 {
		t.Fatalf("%d hits before the wait, want 5", n)
	}
	r2.tickTo(first + 301)
	r2.do(action.ActionAttack)
	r2.settle()
	r2.tick(30)
	hs2 := r2.hitsPrefix("Masterstroke")
	if hs2[5].info.Durability <= 0 {
		t.Errorf("the first hit after the 5 s reset did not apply Cryo")
	}
}

// ---- 8. particles -------------------------------------------------------------------

func TestParticles(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.string5()
	r.l.Energy = r.l.EnergyMax
	r.do(action.ActionBurst)
	r.settle()
	r.tick(250)
	if r.particles != 0 {
		t.Fatalf("%d particles outside the mode / from the burst", r.particles)
	}
	p := r.enter()
	r.settle()
	r.do(action.ActionAttack)
	r.settle()
	r.do(action.ActionCharge)
	r.settle()
	r.tickTo(p + 400) // every hit so far landed within 120 f of the first
	if r.particles != 1 {
		t.Errorf("%d particles from hits within 120 f of the first, want 1", r.particles)
	}
	r.do(action.ActionAttack)
	r.settle()
	r.tick(200)
	if r.particles != 2 {
		t.Errorf("%d particles after a hit past the 120 f gate, want 2", r.particles)
	}
}

// ---- 9. A3 ------------------------------------------------------------------------------

func TestA3(t *testing.T) {
	ten := &info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}
	cases := []struct {
		name  string
		mates *info.TalentProfile
		dur   int
	}{
		{"no teammate qualifies", nil, 540},
		{"a teammate qualifies", ten, 900},
	}
	for _, tc := range cases {
		r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}, mateTalents: tc.mates})
		p := r.enter()
		if got := r.l.TalentLvlSkill(); got != 10 {
			t.Errorf("%s: skill level index %v with High Spirits, want 10 (Lv11)", tc.name, got)
		}
		r.tickTo(p + tc.dur - 1)
		if !r.l.StatusIsActive(highSpiritsKey) {
			t.Errorf("%s: High Spirits gone before %v f", tc.name, tc.dur)
		}
		r.tickTo(p + tc.dur + 1) // statuses are live through their expiry frame
		if r.l.StatusIsActive(highSpiritsKey) {
			t.Errorf("%s: High Spirits still up at %v f", tc.name, tc.dur)
		}
		if got := r.l.TalentLvlSkill(); got != 9 {
			t.Errorf("%s: skill level index %v after High Spirits, want 9", tc.name, got)
		}
	}

	// once per 18 s: a second mode inside the CD gets no High Spirits
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
	r.enter()
	r.swapTo(keys.Xingqiu)
	r.tick(600)
	r.l.DeleteStatus(highSpiritsKey)
	r.l.enterMode()
	if r.l.StatusIsActive(highSpiritsKey) {
		t.Errorf("High Spirits inside its 18 s CD")
	}
}

// ---- 10. A4 ----------------------------------------------------------------------------

func TestA4(t *testing.T) {
	evs := []event.Event{
		event.OnMelt, event.OnFrozen, event.OnSuperconduct, event.OnSwirlCryo,
		event.OnCrystallizeCryo, event.OnStellarConduct, event.OnStellarSwirl,
	}
	for _, ev := range evs {
		r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
		mate := r.c.Player.ByIndex(r.idx[keys.Xingqiu])
		ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.idx[keys.Xingqiu]}}

		// outside the mode: nothing
		r.c.Events.Emit(ev, r.trg, ae)
		if mate.StatModIsActive(a4OtherKey) || r.l.StatModIsActive(a4SelfKey) {
			t.Errorf("event %v: A4 outside the mode", ev)
		}
		p := r.enter()
		atk0 := mate.NonExtraStat(attributes.ATKP)
		r.c.Events.Emit(ev, r.trg, ae)
		if got := mate.NonExtraStat(attributes.ATKP) - atk0; !approx(got, 0.15, 1e-9) {
			t.Errorf("event %v: teammate ATK%% +%v, want +0.15", ev, got)
		}
		if !r.l.StatModIsActive(a4SelfKey) {
			t.Errorf("event %v: Lohen has no A4 buff", ev)
		}
		r.tickTo(p + 479)
		if !mate.StatModIsActive(a4OtherKey) {
			t.Errorf("event %v: A4 gone before 480 f", ev)
		}
		r.tickTo(p + 481)
		if mate.StatModIsActive(a4OtherKey) || r.l.StatModIsActive(a4SelfKey) {
			t.Errorf("event %v: A4 still up after 480 f", ev)
		}

		// Lohen's own reaction: nothing
		own := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.lIdx}}
		r.c.Events.Emit(ev, r.trg, own)
		if r.l.StatModIsActive(a4SelfKey) {
			t.Errorf("event %v: A4 from Lohen's own reaction", ev)
		}
	}
}

// ---- 11. Hexerei ----------------------------------------------------------------------

func TestHexerei(t *testing.T) {
	cases := []struct {
		name   string
		party  []keys.Char
		params map[string]int
		will   float64
		want   bool
	}{
		{"Nicole, 50 Will", []keys.Char{keys.Nicole}, nil, 50, true},
		{"Nicole, 49 Will", []keys.Char{keys.Nicole}, nil, 49, false},
		{"one Hexerei only", []keys.Char{keys.Xingqiu}, nil, 100, false},
		{"quest not done", []keys.Char{keys.Nicole}, map[string]int{"hexerei": 0}, 100, false},
	}
	for _, tc := range cases {
		r := newRig(t, rigOpt{party: tc.party, params: tc.params})
		r.enter()
		r.settle()
		r.do(action.ActionAttack) // a mode N1 without Secret Rite
		r.settle()
		r.l.joy = joyMax
		r.l.will = tc.will
		r.do(action.ActionSkill)
		r.settle()
		r.tick(20)
		if got := r.l.StatusIsActive(hexKey); got != tc.want {
			t.Errorf("%s: Secret Rite %v, want %v", tc.name, got, tc.want)
		}
		r.do(action.ActionAttack)
		r.settle()
		r.tick(20)
		n1 := r.hitsNamed("Masterstroke 0")
		if len(n1) != 2 {
			t.Fatalf("%s: %d mode N1 hits, want 2", tc.name, len(n1))
		}
		want := 0.0
		if tc.want {
			want = 0.4
		}
		if got := n1[1].dmgP - n1[0].dmgP; !approx(got, want, 1e-9) {
			t.Errorf("%s: N1 DMG%% +%v with the Etched, want +%v", tc.name, got, want)
		}
	}
}

// ---- 12. C2 -----------------------------------------------------------------------------

func TestC2(t *testing.T) {
	r := newRig(t, rigOpt{cons: 2, party: []keys.Char{keys.Xingqiu}})
	mate := r.c.Player.ByIndex(r.idx[keys.Xingqiu])
	r.enter()
	r.l.joy = joyMax
	r.do(action.ActionSkill)
	r.settle()
	r.tick(5)
	if !r.l.StatusIsActive(evilsbaneKey) {
		t.Fatalf("no Evilsbane Blade after the Etched's 4th hit")
	}
	em0 := mate.NonExtraStat(attributes.EM)
	lem0 := r.l.NonExtraStat(attributes.EM)
	r.do(action.ActionAttack)
	r.settle()
	r.tick(10)
	eb := r.hitsNamed(evilsbaneAbil)
	if len(eb) != 1 {
		t.Fatalf("%d Evilsbane hits, want 1", len(eb))
	}
	if eb[0].info.Element != attributes.Cryo || eb[0].info.Mult != 5 || eb[0].info.AttackTag != attacks.AttackTagNone {
		t.Errorf("Evilsbane hit %+v, want Cryo 5.0 x ATK, no tag", eb[0].info)
	}
	if got := mate.NonExtraStat(attributes.EM) - em0; got != 200 {
		t.Errorf("teammate EM +%v, want +200", got)
	}
	if got := r.l.NonExtraStat(attributes.EM) - lem0; got != 0 {
		t.Errorf("Lohen EM +%v, want 0", got)
	}

	// the burst end within 240 f of the arm cannot re-arm it
	r.l.Energy = r.l.EnergyMax
	r.do(action.ActionBurst)
	r.settle()
	r.tick(110)
	r.do(action.ActionAttack)
	r.settle()
	r.tick(20)
	if n := len(r.hitsNamed(evilsbaneAbil)); n != 1 {
		t.Errorf("%d Evilsbane hits, want 1 (once per 4 s)", n)
	}
}

// ---- 13. C4 -----------------------------------------------------------------------------

func TestC4(t *testing.T) {
	r := newRig(t, rigOpt{cons: 4})
	r.l.Energy = 0
	r.enter()
	if r.l.Energy != 15 {
		t.Errorf("C4 entry with empty energy: %v, want 15", r.l.Energy)
	}

	r2 := newRig(t, rigOpt{cons: 4})
	r2.l.Energy = r2.l.EnergyMax
	r2.enter()
	r2.settle()
	r2.do(action.ActionBurst)
	r2.settle()
	r2.tick(200)
	if r2.l.Energy != 15 {
		t.Errorf("C4 full-energy entry then burst: energy %v, want 15", r2.l.Energy)
	}
	// in-mode burst at Will 0: max Will (C1: 300) -> factor 2.2
	for _, d := range r2.hitsPrefix(burstAbil) {
		wantMult(t, d.info.Abil, d.info.Mult, 2.1384*2.2)
	}
}

// At full Energy, a burst pressed in the last burstGadget frames of the C4
// window gives nothing.
func TestC4BurstWindow(t *testing.T) {
	for _, tc := range []struct {
		after int
		want  float64
	}{{700, 15}, {c4Dur*60 - burstGadget - 5, 15}, {c4Dur*60 - burstGadget + 5, 0}} {
		r := newRig(t, rigOpt{cons: 4})
		r.l.Energy = r.l.EnergyMax
		p := r.enter()
		r.settle()
		r.tickTo(p + tc.after)
		r.l.Energy = r.l.EnergyMax
		r.do(action.ActionBurst)
		r.settle()
		r.tick(200)
		if r.l.Energy != tc.want {
			t.Errorf("burst %d f after the entry: energy %v, want %v", tc.after, r.l.Energy, tc.want)
		}
	}
}

// ---- 14. C6 -----------------------------------------------------------------------------

func TestC6(t *testing.T) {
	r := newRig(t, rigOpt{cons: 6})
	p := r.enter()
	r.noA3()
	r.l.joy = joyMax
	r.l.will = 50
	r.do(action.ActionSkill)
	if r.l.will != 50 {
		t.Errorf("C6 first Etched consumed Will: %v", r.l.will)
	}
	r.settle()
	r.tick(5)
	if r.l.joy != joyMax {
		t.Errorf("C6 refill: joy %v, want 100", r.l.joy)
	}
	// the first (unmarked) Etched adds only its hitlag to the mode
	end := r.l.StatusExpiry(modeKey)
	if end < p+modeFrames || end >= p+modeFrames+c6Extend {
		t.Fatalf("mode expiry %v after the first Etched, want %v plus hitlag only", end, p+modeFrames)
	}
	r.settle()
	f2 := r.do(action.ActionSkill) // the marked Etched: +75 f, consumes
	if r.l.will != 0 {
		t.Errorf("second Etched kept Will %v", r.l.will)
	}
	r.tickTo(f2 + raidStart + 1) // its hit state has started, no hit yet
	if got := r.l.StatusExpiry(modeKey); got != end+c6Extend {
		t.Errorf("mode expiry %v after the marked Etched's hit state starts, want %v", got, end+c6Extend)
	}
	r.settle()
	et := r.hitsPrefix(etchedAbil)
	for _, d := range et {
		// C3: Skill Lv13 -> 1.275, x (1 + 0.004 x 50)
		wantMult(t, d.info.Abil, d.info.Mult, 1.275*1.2)
	}
	// +175% CRIT DMG vs a mode NA
	r.do(action.ActionAttack)
	r.settle()
	r.tick(20)
	na := r.hitsNamed("Masterstroke 0")
	if len(na) == 0 || len(et) == 0 {
		t.Fatalf("missing hits")
	}
	if got := et[0].cd - na[0].cd; !approx(got, 1.75, 1e-9) {
		t.Errorf("Etched CRIT DMG - NA CRIT DMG = %v, want 1.75", got)
	}

	// five Etched per mode
	r2 := newRig(t, rigOpt{cons: 6})
	r2.enter()
	for range 5 {
		r2.l.joy = joyMax
		r2.settle()
		r2.do(action.ActionSkill) // fails the test if never ready
	}
	r2.settle()
	r2.tick(60)
	r2.l.joy = joyMax
	if r2.skillReady() {
		t.Errorf("a 6th Etched is ready at C6")
	}
}

// ---- 15. N1C cycle ------------------------------------------------------------------

// The Masterstroke N1C cycle stays within 46-51 frames with default hitlag and
// defense halt.
func TestN1CCycle(t *testing.T) {
	r := newRig(t, rigOpt{hitlag: true})
	r.enter()
	r.settle()
	var cycles []int
	n1 := r.do(action.ActionAttack)
	for range 4 {
		ca := r.do(action.ActionCharge)
		if d := ca - n1; d != 18 {
			t.Errorf("N1 -> CA %d f, want 18", d)
		}
		next := r.do(action.ActionAttack) // the next N1 (the CA ends the string)
		cycles = append(cycles, next-n1)
		n1 = next
	}
	for _, d := range cycles {
		if d < 46 || d > 51 {
			t.Errorf("N1C cycle %d f with hitlag and defense halt on, want 46-51 (counted on footage)", d)
		}
	}
	t.Logf("N1C cycles with default settings: %v", cycles)
}

// n1c plays one N1C and reports whether Masterstroke is still up after it.
func (r *rig) n1c() bool {
	r.do(action.ActionAttack)
	r.do(action.ActionCharge)
	return r.l.inMode()
}

// Pins the module's own N1C counts in one Masterstroke (not published). Both
// depend on hitlag extending Masterstroke (unknown in game), the second also on
// the estimated Etched length, probably too short.
func TestN1CPerMasterstroke(t *testing.T) {
	// pure string: N1C until the mode ends.
	r := newRig(t, rigOpt{hitlag: true})
	r.enter()
	n1c := 0
	for i := 0; r.l.inMode() && i < 100; i++ {
		if r.n1c() {
			n1c++
		}
	}
	t.Logf("pure string: %d N1C completed inside Masterstroke", n1c)
	if n1c < 17 || n1c > 19 {
		t.Errorf("pure string: %d N1C, pinned at 17-19 (published 15-17)", n1c)
	}

	// standard string: E 2[N1C] E/Q 4[N1C] E 5[N1C] E, then N1C to the end.
	r = newRig(t, rigOpt{hitlag: true})
	r.enter()
	r.l.Energy = r.l.EnergyMax
	played := 0
	step := func(n int) {
		for range n {
			r.n1c()
			played++
		}
	}
	step(2)
	r.do(action.ActionSkill)
	r.do(action.ActionBurst)
	step(4)
	r.do(action.ActionSkill)
	step(5)
	r.do(action.ActionSkill)
	r.settle()
	if !r.l.inMode() {
		t.Fatalf("the standard string did not fit in one Masterstroke")
	}
	left := r.l.StatusDuration(modeKey)
	extra := 0
	for i := 0; r.l.inMode() && i < 100; i++ {
		if r.n1c() {
			extra++
		}
	}
	t.Logf("standard string: %d N1C, Etched %d, %d frames left, %d more N1C fit", played, r.l.etchedUsed, left, extra)
	if played != 11 || r.l.etchedUsed != 3 {
		t.Errorf("played %d N1C and %d Etched, want 11 and 3", played, r.l.etchedUsed)
	}
	if left < 100 {
		t.Errorf("%d frames left after the standard string, pinned at 100 or more", left)
	}
}

// ---- 16. timing details ------------------------------------------------------------

// Masterstroke is a status on Lohen, so the hitlag of his own hits extends
// it.
func TestModeHitlag(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.c.Combat.EnableHitlag = true
	p := r.enter()
	r.settle()
	r.do(action.ActionAttack) // N1: no hitlag
	r.do(action.ActionAttack) // N2: hitlag 0.02 s
	r.settle()
	r.tick(20)
	if len(r.hitsNamed("Masterstroke 1")) == 0 {
		t.Fatalf("no N2 hit")
	}
	if got := r.l.StatusExpiry(modeKey); got <= p+modeFrames {
		t.Errorf("mode expiry %v after a hit with hitlag, want later than %v", got, p+modeFrames)
	}
}

// N5 -> CA is the whole N5 animation: the CA starts from standby, as N5 -> N1.
func TestN5Charge(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.settle()
	for range 4 {
		r.do(action.ActionAttack)
	}
	n5 := r.do(action.ActionAttack)
	ca := r.do(action.ActionCharge)
	// N5's two hits add at most 2 + 2 frames of hitlag
	if d := ca - n5; d < attackFrames[4][action.ActionAttack] || d > attackFrames[4][action.ActionAttack]+4 {
		t.Errorf("N5 -> CA %d f, want %d (+ at most 4 f hitlag)", d, attackFrames[4][action.ActionAttack])
	}
}

// Plunges need a Xianyun jump, as for every other character; in Masterstroke
// they are Cryo off the Skill's rows.
func TestPlunge(t *testing.T) {
	r := newRig(t, rigOpt{})
	if err := r.c.Player.Exec(action.ActionLowPlunge, keys.Lohen, map[string]int{}); err == nil {
		t.Errorf("a low plunge from the ground was allowed")
	}
	r.tick(1)
	r.c.Player.SetAirborne(player.AirborneStellarSwirl)
	if err := r.c.Player.Exec(action.ActionLowPlunge, keys.Lohen, map[string]int{}); err == nil {
		t.Errorf("a low plunge after a Stellar Swirl jump was allowed")
	}
	r.tick(1)

	r.enter()
	r.settle()
	r.c.Player.SetAirborne(player.AirborneXianyun)
	if err := r.c.Player.Exec(action.ActionLowPlunge, keys.Lohen, map[string]int{}); err != nil {
		t.Fatalf("low plunge after a Xianyun jump: %v", err)
	}
	r.settle()
	r.tick(10)
	pl := r.hitsNamed("Low Plunge")
	if len(pl) != 1 {
		t.Fatalf("%d low plunge hits, want 1", len(pl))
	}
	if pl[0].info.Element != attributes.Cryo {
		t.Errorf("Masterstroke low plunge element %v, want Cryo", pl[0].info.Element)
	}
	wantMult(t, "Masterstroke low plunge", pl[0].info.Mult, modeLowPlunge[r.l.TalentLvlSkill()])
}

// c6BaseCD returns the CRIT DMG of a C6 burst hit cast outside Masterstroke
// (no C6 bonus).
func c6BaseCD(t *testing.T) float64 {
	t.Helper()
	r := newRig(t, rigOpt{cons: 6})
	r.l.Energy = r.l.EnergyMax
	r.do(action.ActionBurst)
	r.settle()
	r.tick(200)
	bu := r.hitsPrefix(burstAbil)
	if len(bu) != 6 {
		t.Fatalf("%d burst hits outside the mode, want 6", len(bu))
	}
	return bu[0].cd
}

// C6's CRIT DMG is decided at the press: swapping out right after a burst keeps
// the bonus on all six hits.
func TestC6CritBurstSwap(t *testing.T) {
	base := c6BaseCD(t)
	r := newRig(t, rigOpt{cons: 6, party: []keys.Char{keys.Xingqiu}})
	r.enter()
	r.l.Energy = r.l.EnergyMax
	r.settle()
	r.do(action.ActionBurst)
	r.swapTo(keys.Xingqiu)
	if r.l.inMode() {
		t.Fatalf("mode survived the swap")
	}
	r.tick(200)
	bu := r.hitsPrefix(burstAbil)
	if len(bu) != 6 {
		t.Fatalf("%d burst hits, want 6", len(bu))
	}
	for _, d := range bu {
		if got := d.cd - base; !approx(got, c6CritDmg, 1e-9) {
			t.Errorf("%s: CRIT DMG +%v over a burst outside the mode, want +%v", d.info.Abil, got, c6CritDmg)
		}
	}
}

// The same for an Etched whose hits land after the Masterstroke timer ran
// out.
func TestC6CritEtchedTimer(t *testing.T) {
	base := c6BaseCD(t)
	r := newRig(t, rigOpt{cons: 6})
	p := r.enter()
	r.tickTo(p + modeFrames - 10)
	r.l.joy = joyMax
	r.do(action.ActionSkill)
	r.settle()
	r.tick(30)
	if r.l.inMode() {
		t.Fatalf("mode still live")
	}
	et := r.hitsPrefix(etchedAbil)
	if len(et) != 4 {
		t.Fatalf("%d Etched hits, want 4", len(et))
	}
	if et[0].f <= p+modeFrames {
		t.Fatalf("first Etched hit at %v, want after the mode ended at %v", et[0].f, p+modeFrames)
	}
	for _, d := range et {
		if got := d.cd - base; !approx(got, c6CritDmg, 1e-9) {
			t.Errorf("%s: CRIT DMG +%v, want +%v", d.info.Abil, got, c6CritDmg)
		}
	}
}
