package kachina

// Package-internal tests for Kachina. Multipliers and other numbers are
// from the game text; frames from config.yml docs.frames.

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/artifacts/scrolloftheheroofcindercity"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	"github.com/genshinsim/gcsim/internal/template/crystallize"
	"github.com/genshinsim/gcsim/internal/template/nightsoul"
	_ "github.com/genshinsim/gcsim/internal/weapons/spear/beginners"
	_ "github.com/genshinsim/gcsim/internal/weapons/sword/dullblade"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/conditional"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

const (
	abilIndependent = "Turbo Twirly Independent Slam"
	abilMounted     = "Turbo Twirly Mounted Slam"
	abilBurst       = "Time to Get Serious!"
	abilC6          = "This Time, I've Gotta Win (C6)"
)

// rig

type rigOpt struct {
	cons    int
	talents *info.TalentProfile // nil = 1/9/9
	party   []keys.Char         // teammates after Kachina
	enemies []info.Coord
	sets    map[keys.Set]int
	quiet   bool // no debug log (the long particle run)
}

type dmgRec struct {
	f    int
	trg  info.TargetKey
	info info.AttackInfo
	def  float64 // Kachina's live DEF at the hit
}

type rig struct {
	t         *testing.T
	c         *core.Core
	k         *char
	kIdx      int
	idx       map[keys.Char]int
	trgs      []*enemy.Enemy
	dmg       []dmgRec
	particles []int // frames a Kachina particle arrived
	partNum   []float64
	skillEv   []int // frames of OnSkill
	attackEv  []int // frames of OnAttack
	consumed  []float64
	swapF     int
}

func newRig(t *testing.T, o rigOpt) *rig {
	t.Helper()
	r, err := buildRig(t, o)
	if err != nil {
		t.Fatalf("error adding kachina: %v", err)
	}
	return r
}

func buildRig(t *testing.T, o rigOpt) (*rig, error) {
	t.Helper()
	c, _ := core.New(core.Opt{Seed: 1, Debug: !o.quiet})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	coords := o.enemies
	if len(coords) == 0 {
		coords = []info.Coord{{X: 0, Y: 2, R: 1}}
	}
	var trgs []*enemy.Enemy
	for _, pos := range coords {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    pos,
		})
		c.Combat.AddEnemy(e)
		trgs = append(trgs, e)
	}

	prof := testhelper.DefaultProfile(keys.Kachina, keys.BeginnersProtector)
	prof.Weapon.Refine = 1
	prof.Base.Cons = o.cons
	prof.Talents = info.TalentProfile{Attack: 1, Skill: 9, Burst: 9}
	if o.talents != nil {
		prof.Talents = *o.talents
	}
	for k, v := range o.sets {
		prof.Sets[k] = v
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		return nil, err
	}
	r := &rig{t: t, c: c, kIdx: idx, idx: map[keys.Char]int{keys.Kachina: idx}, trgs: trgs, swapF: -1}
	for _, k := range o.party {
		p := testhelper.DefaultProfile(k, keys.DullBlade)
		p.Weapon.Refine = 1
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
	c.Combat.DefaultTarget = trgs[0].Key()
	r.k = c.Player.ByIndex(idx).Character.(*char)

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		trg, _ := args[0].(info.Target)
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || trg == nil {
			return
		}
		r.dmg = append(r.dmg, dmgRec{c.F, trg.Key(), ae.Info, r.k.TotalDef(false)})
	}, "kachina-test-dmg")
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		if p, ok := args[0].(character.Particle); ok && p.Source == keys.Kachina.String() {
			r.particles = append(r.particles, c.F)
			r.partNum = append(r.partNum, p.Num)
		}
	}, "kachina-test-particles")
	c.Events.Subscribe(event.OnSkill, func(args ...any) {
		r.skillEv = append(r.skillEv, c.F)
	}, "kachina-test-skill")
	c.Events.Subscribe(event.OnAttack, func(args ...any) {
		r.attackEv = append(r.attackEv, c.F)
	}, "kachina-test-attack")
	c.Events.Subscribe(event.OnNightsoulConsume, func(args ...any) {
		if args[0].(int) == idx {
			r.consumed = append(r.consumed, args[1].(float64))
		}
	}, "kachina-test-consume")
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		r.swapF = c.F
	}, "kachina-test-swap")
	r.tick(1)
	return r, nil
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

func (r *rig) ready(a action.Action) bool {
	return r.c.Player.ReadyCheck(a, keys.Kachina, map[string]int{}) == nil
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

// do executes an action for Kachina and returns its press frame.
func (r *rig) do(a action.Action, p map[string]int) int {
	r.t.Helper()
	return r.doChar(a, keys.Kachina, p)
}

func (r *rig) doChar(a action.Action, k keys.Char, p map[string]int) int {
	r.t.Helper()
	if p == nil {
		p = map[string]int{}
	}
	r.waitReady(a, k, p)
	f := r.c.F
	if err := r.c.Player.Exec(a, k, p); err != nil {
		r.t.Fatalf("exec %v: %v", a, err)
	}
	return f
}

func (r *rig) settle() {
	for i := 0; !r.c.Player.CanQueueNextAction(); i++ {
		if i > 3000 {
			r.t.Fatalf("action never ended")
		}
		r.tick(1)
	}
}

func (r *rig) swapTo(k keys.Char) {
	r.t.Helper()
	r.settle()
	r.doChar(action.ActionSwap, k, nil)
	for i := 0; r.c.Player.ActiveChar().Base.Key != k; i++ {
		if i > 120 {
			r.t.Fatalf("swap to %v did not complete", k)
		}
		r.tick(1)
	}
}

func (r *rig) cond(fields ...string) any {
	r.t.Helper()
	v, err := r.k.Condition(fields)
	if err != nil {
		r.t.Fatalf("condition %v: %v", fields, err)
	}
	return v
}

func (r *rig) twirly() int     { return r.cond("twirly").(int) }
func (r *rig) points() float64 { return r.cond("nightsoul", "points").(float64) }
func (r *rig) blessing() bool  { return r.cond("nightsoul", "state").(bool) }
func (r *rig) fieldLeft() int  { return r.cond("field").(int) }

func (r *rig) hitsNamed(abil string) []dmgRec {
	var out []dmgRec
	for i := range r.dmg {
		d := &r.dmg[i]
		if d.info.Abil == abil {
			out = append(out, *d)
		}
	}
	return out
}

// slamFrames returns the distinct frames of the named hits.
func (r *rig) slamFrames(abil string) []int {
	var out []int
	hits := r.hitsNamed(abil)
	for i := range hits {
		d := &hits[i]
		if len(out) == 0 || out[len(out)-1] != d.f {
			out = append(out, d.f)
		}
	}
	return out
}

func approx(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func wantMult(t *testing.T, what string, got, want float64) {
	t.Helper()
	// the game text rounds to 6 significant digits
	if !approx(got, want, 1e-5) {
		t.Errorf("%s: Mult %.7f, want %.7f", what, got, want)
	}
}

func wantInts(t *testing.T, what string, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %v, want %v", what, got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("%s: %v, want %v", what, got, want)
		}
	}
}

// tapE presses a tap E and returns the press frame.
func (r *rig) tapE() int {
	r.t.Helper()
	r.settle()
	return r.do(action.ActionSkill, nil)
}

// ride presses a hold E; the action is settled.
func (r *rig) ride() {
	r.t.Helper()
	r.settle()
	r.do(action.ActionSkill, map[string]int{"hold": 1})
	r.settle()
	if r.twirly() != 2 {
		r.t.Fatalf("not riding after hold E (twirly %v)", r.twirly())
	}
}

// multipliers (game text, talent tables) and hit data

func TestMultipliersLv10NALv9Skill(t *testing.T) {
	r := newRig(t, rigOpt{talents: &info.TalentProfile{Attack: 10, Skill: 9, Burst: 9}})
	for range 4 {
		r.do(action.ActionAttack, nil)
	}
	r.settle()
	r.do(action.ActionAttack, nil)
	r.do(action.ActionCharge, nil)
	r.settle()
	r.tick(60)
	want := map[string][]float64{
		"Normal 0": {0.97648, 0.97648}, "Normal 1": {0.544969, 0.605523},
		"Normal 2": {1.39216}, "Normal 3": {1.53071}, "Charge": {2.227},
	}
	for abil, ms := range want {
		hs := r.hitsNamed(abil)
		if len(hs) != len(ms) {
			t.Fatalf("%s: %d hits, want %d", abil, len(hs), len(ms))
		}
		for i, h := range hs {
			wantMult(t, abil, h.info.Mult, ms[i])
			if h.info.Element != attributes.Physical || h.info.UseDef {
				t.Errorf("%s: %v UseDef=%v, want Physical ATK", abil, h.info.Element, h.info.UseDef)
			}
		}
	}
	for _, abil := range []string{"Normal 0", "Normal 1", "Normal 2", "Normal 3"} {
		h := r.hitsNamed(abil)[0].info
		if h.StrikeType != attacks.StrikeTypeSlash || h.AttackTag != attacks.AttackTagNormal || h.ICDTag != attacks.ICDTagNormalAttack {
			t.Errorf("%s: strike %v tag %v icd %v, want Slash / Normal / NormalAttack", abil, h.StrikeType, h.AttackTag, h.ICDTag)
		}
	}
	ca := r.hitsNamed("Charge")[0].info
	if ca.StrikeType != attacks.StrikeTypeSpear || ca.AttackTag != attacks.AttackTagExtra ||
		ca.ICDTag != attacks.ICDTagExtraAttack || ca.ICDGroup != attacks.ICDGroupPoleExtraAttack {
		t.Errorf("CA: %+v, want Spear / Extra / ExtraAttack / PoleExtraAttack", ca)
	}

	p := r.tapE()
	r.tickTo(p + 150)
	ind := r.hitsNamed(abilIndependent)
	if len(ind) != 1 {
		t.Fatalf("%d independent slams by press + 150, want 1", len(ind))
	}
	wantMult(t, "independent Lv9", ind[0].info.Mult, 1.08392)
	r.settle()
	r.do(action.ActionSkill, nil) // mount
	r.settle()
	r.do(action.ActionAttack, nil)
	r.settle()
	r.tick(20)
	mt := r.hitsNamed(abilMounted)
	if len(mt) != 1 {
		t.Fatalf("%d mounted slams, want 1", len(mt))
	}
	wantMult(t, "mounted Lv9", mt[0].info.Mult, 1.49192)
	r.k.Energy = r.k.EnergyMax
	r.do(action.ActionBurst, nil)
	r.settle()
	r.tick(30)
	b := r.hitsNamed(abilBurst)
	if len(b) != 1 {
		t.Fatalf("%d burst hits, want 1", len(b))
	}
	wantMult(t, "burst Lv9", b[0].info.Mult, 6.5416)

	// hit data
	iv := ind[0].info
	if iv.Element != attributes.Geo || !iv.UseDef || iv.AttackTag != attacks.AttackTagElementalArt ||
		iv.ICDTag != attacks.ICDTagElementalArt || iv.ICDGroup != attacks.ICDGroupDefault ||
		iv.StrikeType != attacks.StrikeTypeBlunt || iv.PoiseDMG != 50 || !iv.IsDeployable || iv.Durability != 25 {
		t.Errorf("independent slam hit data: %+v", iv)
	}
	mv := mt[0].info
	if mv.Element != attributes.Geo || !mv.UseDef || mv.AttackTag != attacks.AttackTagElementalArt ||
		mv.ICDTag != attacks.ICDTagElementalArt || mv.ICDGroup != attacks.ICDGroupDefault ||
		mv.StrikeType != attacks.StrikeTypeBlunt || mv.PoiseDMG != 75 || mv.IsDeployable ||
		!approx(mv.HitlagHaltFrames, 1.2, 1e-9) || mv.HitlagFactor != 0.01 || mv.CanBeDefenseHalted {
		t.Errorf("mounted slam hit data: %+v", mv)
	}
	for _, s := range []info.AttackInfo{iv, mv} {
		found := false
		for _, tag := range s.AdditionalTags {
			found = found || tag == attacks.AttackTagNightsoul
		}
		if !found {
			t.Errorf("%s: not Nightsoul-aligned", s.Abil)
		}
	}
	bv := b[0].info
	if bv.Element != attributes.Geo || !bv.UseDef || bv.AttackTag != attacks.AttackTagElementalBurst ||
		bv.ICDTag != attacks.ICDTagNone || bv.PoiseDMG != 150 || !approx(bv.HitlagHaltFrames, 1.2, 1e-9) ||
		bv.HitlagFactor != 0.05 || bv.CanBeDefenseHalted || bv.FlatDmg != 0 {
		t.Errorf("burst hit data: %+v (A4 is not on the burst)", bv)
	}
}

func TestMultipliersC5(t *testing.T) {
	r := newRig(t, rigOpt{cons: 5, talents: &info.TalentProfile{Attack: 1, Skill: 10, Burst: 10}})
	p := r.tapE()
	r.tickTo(p + 150)
	r.settle()
	r.do(action.ActionSkill, nil) // mount
	r.settle()
	r.do(action.ActionAttack, nil)
	r.settle()
	r.tick(20)
	r.k.Energy = r.k.EnergyMax
	r.do(action.ActionBurst, nil)
	r.settle()
	r.tick(30)
	wantMult(t, "independent Lv13", r.hitsNamed(abilIndependent)[0].info.Mult, 1.3549)
	wantMult(t, "mounted Lv13", r.hitsNamed(abilMounted)[0].info.Mult, 1.8649)
	wantMult(t, "burst Lv13", r.hitsNamed(abilBurst)[0].info.Mult, 8.177)
}

// plunge rows and the CA stamina cost (game text, talent table)
func TestPlungeRowsAndStamina(t *testing.T) {
	for _, c := range []struct {
		what string
		got  float64
		want float64
	}{
		{"collision Lv1", collision[0], 0.639324},
		{"collision Lv10", collision[9], 1.26378},
		{"low plunge Lv1", lowPlunge[0], 1.27838},
		{"low plunge Lv10", lowPlunge[9], 2.52703},
		{"high plunge Lv1", highPlunge[0], 1.59676},
		{"high plunge Lv10", highPlunge[9], 3.15639},
		{"high plunge Lv15", highPlunge[14], 4.27041},
	} {
		if !approx(c.got, c.want, 1e-5) {
			t.Errorf("%s: %v, want %v", c.what, c.got, c.want)
		}
	}
	if chargeStam != 25 {
		t.Errorf("CA stamina %v, want 25", chargeStam)
	}
	if r := newRig(t, rigOpt{}); r.k.ActionStam(action.ActionCharge, nil) != 25 {
		t.Errorf("CA stamina cost %v, want 25", r.k.ActionStam(action.ActionCharge, nil))
	}
}

// tap-E timeline

func TestTapTimeline(t *testing.T) {
	r := newRig(t, rigOpt{})
	p := r.tapE()
	r.tickTo(p + 7)
	if r.blessing() {
		t.Fatalf("in Nightsoul's Blessing at press + 7")
	}
	r.tick(1)
	if !r.blessing() || r.points() != 60 {
		t.Fatalf("press + 8: blessing %v points %v, want true 60", r.blessing(), r.points())
	}
	if !r.k.StatusIsActive(nightsoul.NightsoulBlessingStatus) {
		t.Fatalf("template Nightsoul status not set")
	}
	r.tickTo(p + 11)
	if cd := r.k.Cooldown(action.ActionSkill); cd < 1198 || cd > 1200 {
		t.Fatalf("Skill CD at press + 11: %v, want 1199 (20 s from press + 10)", cd)
	}
	pts := map[int]float64{}
	for r.c.F < p+900 {
		r.tick(1)
		if r.c.F == p+732 && (r.twirly() != 1 || !r.blessing()) {
			t.Fatalf("Twirly or blessing gone before the 6th slam")
		}
		pts[r.c.F] = r.points()
	}
	var want []int
	for k := range 6 {
		want = append(want, p+143+118*k)
	}
	got := r.slamFrames(abilIndependent)
	wantInts(t, "independent slam frames", got, want)
	for k, f := range got {
		if w := 60 - 10*float64(k+1); !approx(pts[f], w, 1e-9) {
			t.Errorf("points after slam %d: %v, want %v", k+1, pts[f], w)
		}
	}
	if got[5] != p+733 {
		t.Fatalf("6th slam at %d, want press + 733", got[5]-p)
	}
	r.tickTo(p + 733)
	if r.blessing() || r.twirly() != 0 {
		t.Fatalf("after the 6th slam: blessing %v twirly %v, want both gone", r.blessing(), r.twirly())
	}
	if len(r.consumed) != 6 {
		t.Fatalf("%d OnNightsoulConsume events, want 6", len(r.consumed))
	}
	for _, v := range r.consumed {
		if v != 10 {
			t.Errorf("consume event %v, want 10", v)
		}
	}
	if len(r.skillEv) != 1 || r.skillEv[0] != p {
		t.Errorf("OnSkill at %v, want once at the press %d", r.skillEv, p)
	}
}

// cost per slam, hit or miss

func TestCostPerSlamNotPerHit(t *testing.T) {
	r := newRig(t, rigOpt{enemies: []info.Coord{{X: 0, Y: 2, R: 1}, {X: 1.5, Y: 2, R: 1}, {X: -1.5, Y: 2.5, R: 1}}})
	p := r.tapE()
	r.tickTo(p + 900)
	fr := r.slamFrames(abilIndependent)
	if len(fr) != 6 {
		t.Fatalf("%d slams with 3 enemies, want 6", len(fr))
	}
	if n := len(r.hitsNamed(abilIndependent)); n != 18 {
		t.Fatalf("%d slam hits, want 18 (3 enemies x 6 slams)", n)
	}
	if len(r.consumed) != 6 {
		t.Fatalf("%d point payments, want 6 (one per slam)", len(r.consumed))
	}
}

func TestCostOnMiss(t *testing.T) {
	r := newRig(t, rigOpt{enemies: []info.Coord{{X: 0, Y: 60, R: 1}}})
	p := r.tapE()
	r.tickTo(p + 142)
	if r.points() != 60 {
		t.Fatalf("points %v before the first slam, want 60", r.points())
	}
	for k := range 6 {
		r.tickTo(p + 143 + 118*k)
		if w := 60 - 10*float64(k+1); !approx(r.points(), w, 1e-9) {
			t.Fatalf("points after missed slam %d: %v, want %v", k+1, r.points(), w)
		}
	}
	if r.blessing() || r.twirly() != 0 {
		t.Fatalf("Twirly survived 6 missed slams")
	}
	r.tick(200)
	if len(r.dmg) != 0 || len(r.particles) != 0 {
		t.Fatalf("missed slams dealt %d hits and %d particles", len(r.dmg), len(r.particles))
	}
}

// particles

func TestParticles(t *testing.T) {
	r := newRig(t, rigOpt{enemies: []info.Coord{{X: 0, Y: 2, R: 1}, {X: 1.5, Y: 2, R: 1}, {X: -1.5, Y: 2.5, R: 1}}, quiet: true})
	slams := 0
	for slams < 2000 {
		r.settle()
		r.k.ResetActionCooldown(action.ActionSkill)
		r.do(action.ActionSkill, map[string]int{"hold": 1})
		r.settle()
		for r.twirly() == 2 {
			r.do(action.ActionAttack, nil)
			r.settle()
		}
		if len(r.dmg) > 6000 {
			slams = len(r.slamFrames(abilMounted))
		}
	}
	slams = len(r.slamFrames(abilMounted))
	r.tick(300)
	rate := float64(len(r.particles)) / float64(slams)
	if !approx(rate, 0.667, 0.03) {
		t.Fatalf("particle rate %.4f over %d slams, want 0.667 +- 0.03", rate, slams)
	}
	for i, n := range r.partNum {
		if n != 1 {
			t.Fatalf("particle drop %d carried %v particles, want 1", i, n)
		}
	}
	for i := 1; i < len(r.particles); i++ {
		if r.particles[i]-r.particles[i-1] < 12 {
			t.Fatalf("two particle drops %d f apart", r.particles[i]-r.particles[i-1])
		}
	}

	// none from NA / CA / burst
	r2 := newRig(t, rigOpt{})
	for range 5 {
		r2.do(action.ActionAttack, nil)
	}
	r2.do(action.ActionCharge, nil)
	r2.settle()
	r2.k.Energy = r2.k.EnergyMax
	r2.do(action.ActionBurst, nil)
	r2.settle()
	r2.tick(300)
	if len(r2.dmg) == 0 || len(r2.particles) != 0 {
		t.Fatalf("NA/CA/burst: %d hits, %d particles; want hits and no particles", len(r2.dmg), len(r2.particles))
	}
}

// shared ICD

func TestSlamICD(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.ride()
	for range 4 {
		r.do(action.ActionAttack, nil)
	}
	r.settle()
	r.tick(20)
	hs := r.hitsNamed(abilMounted)
	if len(hs) != 4 || hs[3].f-hs[0].f >= 150 {
		t.Fatalf("setup: %d mounted slams spanning %d f", len(hs), hs[len(hs)-1].f-hs[0].f)
	}
	var got []int
	for _, h := range hs {
		got = append(got, int(h.info.Durability))
	}
	wantInts(t, "mounted slam gauges", got, []int{25, 0, 0, 25})

	// independent and mounted slams share the counter
	r2 := newRig(t, rigOpt{})
	p := r2.tapE()
	r2.tickTo(p + 144)
	r2.settle()
	r2.do(action.ActionSkill, nil) // mount
	r2.settle()
	r2.do(action.ActionAttack, nil)
	r2.settle()
	r2.tick(20)
	ind, mt := r2.hitsNamed(abilIndependent), r2.hitsNamed(abilMounted)
	if len(ind) != 1 || len(mt) != 1 || mt[0].f-ind[0].f >= 150 {
		t.Fatalf("setup: %d independent, %d mounted slams", len(ind), len(mt))
	}
	if ind[0].info.Durability != 25 || mt[0].info.Durability != 0 {
		t.Fatalf("gauges %v then %v, want 25 then 0 (shared ICD)", ind[0].info.Durability, mt[0].info.Durability)
	}
}

// hold E and riding

func TestHoldAndRiding(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.settle()
	p := r.do(action.ActionSkill, map[string]int{"hold": 1})
	r.tickTo(p + 22)
	if r.blessing() {
		t.Fatalf("blessing before press + 23")
	}
	r.tick(1)
	if !r.blessing() || r.points() != 60 {
		t.Fatalf("press + 23: blessing %v points %v", r.blessing(), r.points())
	}
	r.settle()
	if r.c.F != p+51 || r.twirly() != 2 {
		t.Fatalf("riding usable at press + %d (twirly %v), want 51 and riding", r.c.F-p, r.twirly())
	}
	if r.ready(action.ActionCharge) || r.ready(action.ActionDash) {
		t.Fatalf("CA or dash ready while riding")
	}
	a1 := r.do(action.ActionAttack, nil)
	a2 := r.do(action.ActionAttack, nil)
	// 34 f between mounted slams with no enemy hit
	if a2-a1 != 34 {
		t.Fatalf("mounted slam cadence %d f, want 34", a2-a1)
	}
	r.tickTo(a2 + 13)
	wantInts(t, "mounted slam hits", r.slamFrames(abilMounted), []int{a1 + 12, a2 + 12})
	if !approx(r.points(), 40, 1e-9) {
		t.Fatalf("points after 2 mounted slams: %v, want 40 (no drain during slams)", r.points())
	}
	r.settle()
	if len(r.hitsNamed("Normal 0")) != 0 {
		t.Fatalf("attack while riding played a Normal Attack")
	}
	x := r.points()
	r.tick(60)
	if d := x - r.points(); !approx(d, 9.23, 1e-6) {
		t.Fatalf("idle riding drained %v in 60 f, want 9.23", d)
	}
	// idle until the points run out: 60 - 18.23 left, 0.923 per 6 f
	for i := 0; r.twirly() == 2; i++ {
		if i > 600 {
			t.Fatalf("riding never ended")
		}
		r.tick(1)
	}
	if r.blessing() || r.points() >= 0.2 {
		t.Fatalf("riding ended with blessing %v points %v", r.blessing(), r.points())
	}
	if !r.ready(action.ActionCharge) || !r.ready(action.ActionDash) {
		t.Fatalf("CA and dash still refused after riding ended")
	}
}

// swap out

func TestSwapOutWhileRiding(t *testing.T) {
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
	r.ride()
	r.swapTo(keys.Xingqiu)
	s := r.swapF
	if r.twirly() != 1 || !r.blessing() {
		t.Fatalf("after swapping out while riding: twirly %v blessing %v, want independent", r.twirly(), r.blessing())
	}
	r.tickTo(s + 132 + 118 + 1)
	wantInts(t, "slams after the swap", r.slamFrames(abilIndependent), []int{s + 132, s + 132 + 118})
}

func TestSwapOutWhileIndependent(t *testing.T) {
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
	p := r.tapE()
	r.swapTo(keys.Xingqiu)
	r.tickTo(p + 900)
	if n := len(r.slamFrames(abilIndependent)); n != 6 {
		t.Fatalf("%d slams with Kachina off field, want 6", n)
	}
}

// dismount

func TestDismount(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.ride()
	x := r.points()
	d := r.do(action.ActionSkill, nil)
	if !approx(r.points(), x-2, 1e-9) || r.twirly() != 1 {
		t.Fatalf("dismount: points %v -> %v twirly %v, want -2 and independent", x, r.points(), r.twirly())
	}
	r.settle()
	if r.c.F != d+30 {
		t.Fatalf("dismount can be cancelled at press + %d, want 30", r.c.F-d)
	}
	r.tickTo(d + 132)
	wantInts(t, "first slam after dismount", r.slamFrames(abilIndependent), []int{d + 132})
}

// mount, dismount and the mounted slam emit the events of their buttons
// (OnSkill, OnAttack) like any other press; whether the game counts them as
// Skill or Normal Attack use is unknown (config.yml issues).
func TestRidingActionEvents(t *testing.T) {
	r := newRig(t, rigOpt{})
	p := r.tapE()
	r.tickTo(p + 60)
	r.settle()
	m := r.do(action.ActionSkill, nil) // mount
	r.settle()
	a := r.do(action.ActionAttack, nil) // mounted slam
	r.settle()
	d := r.do(action.ActionSkill, nil) // dismount
	r.settle()
	wantInts(t, "OnSkill", r.skillEv, []int{p, m, d})
	wantInts(t, "OnAttack", r.attackEv, []int{a})
	if n := len(r.hitsNamed("Normal 0")); n != 0 {
		t.Fatalf("the mounted slam played a Normal Attack (%d hits)", n)
	}
}

// burst

func TestBurstResummon(t *testing.T) {
	r := newRig(t, rigOpt{enemies: []info.Coord{{X: 0, Y: 2, R: 1}, {X: 0, Y: 9.2, R: 1}}})
	p := r.tapE()
	r.tickTo(p + 150)
	r.settle()
	r.k.Energy = r.k.EnergyMax
	b := r.do(action.ActionBurst, nil)
	r.tickTo(b + 5)
	if r.k.Energy != 70 {
		t.Fatalf("energy %v at burst + 5, want 70", r.k.Energy)
	}
	r.tick(1)
	if r.k.Energy != 0 {
		t.Fatalf("energy %v at burst + 6, want 0", r.k.Energy)
	}
	r.tickTo(b + 35)
	bh := r.hitsNamed(abilBurst)
	if len(bh) != 2 || bh[0].f != b+35 {
		t.Fatalf("burst hits %v, want both enemies at press + 35 (r6 at 2.5 ahead)", bh)
	}
	if r.fieldLeft() != 720 {
		t.Fatalf("field left %v at the strike, want 720", r.fieldLeft())
	}
	r.tickTo(b + 35 + 132)
	fr := r.slamFrames(abilIndependent)
	wantInts(t, "slams around the burst", fr, []int{p + 143, b + 35 + 132})
	if !r.blessing() || !approx(r.points(), 40, 1e-9) {
		t.Fatalf("after the re-summoned slam: blessing %v points %v, want 40", r.blessing(), r.points())
	}
}

func TestBurstNoTwirlyC0(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.k.Energy = r.k.EnergyMax
	b := r.do(action.ActionBurst, nil)
	r.tickTo(b + 500)
	if r.twirly() != 0 || r.blessing() || len(r.hitsNamed(abilIndependent)) != 0 {
		t.Fatalf("C0 burst without a Twirly summoned one")
	}
}

func TestBurstWhileRidingKeepsRiding(t *testing.T) {
	r := newRig(t, rigOpt{})
	r.ride()
	r.k.Energy = r.k.EnergyMax
	b := r.do(action.ActionBurst, nil)
	r.tickTo(b + 40)
	if r.twirly() != 2 {
		t.Fatalf("burst while riding: twirly %v, want still riding", r.twirly())
	}
}

func TestBurstC2(t *testing.T) {
	r := newRig(t, rigOpt{cons: 2})
	r.k.Energy = r.k.EnergyMax
	b := r.do(action.ActionBurst, nil)
	r.tickTo(b + 1)
	if !r.blessing() || r.points() != 20 {
		t.Fatalf("C2 burst without a Twirly: blessing %v points %v, want 20", r.blessing(), r.points())
	}
	r.tickTo(b + 900)
	wantInts(t, "C2 slams", r.slamFrames(abilIndependent), []int{b + 35 + 132, b + 35 + 132 + 118})
	if r.blessing() || r.twirly() != 0 {
		t.Fatalf("C2 Twirly survived 2 slams")
	}

	r2 := newRig(t, rigOpt{cons: 2})
	p := r2.tapE()
	r2.tickTo(p + 150)
	r2.settle()
	if r2.points() != 50 {
		t.Fatalf("setup: points %v", r2.points())
	}
	r2.k.Energy = r2.k.EnergyMax
	b2 := r2.do(action.ActionBurst, nil)
	r2.tickTo(b2 + 1)
	if r2.points() != 60 {
		t.Fatalf("C2 burst with 50 points: %v, want 60 (cap)", r2.points())
	}
}

// frames

func wantFrames(t *testing.T, what string, ai action.Info, want map[action.Action]int, length int) {
	t.Helper()
	for a, f := range want {
		if ai.Frames(a) != f {
			t.Errorf("%s -> %v: %d, want %d", what, a, ai.Frames(a), f)
		}
	}
	if ai.AnimationLength != length {
		t.Errorf("%s length %d, want %d", what, ai.AnimationLength, length)
	}
}

func TestFrames(t *testing.T) {
	r := newRig(t, rigOpt{})
	ai, err := r.k.Skill(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	wantFrames(t, "tap E", ai, map[action.Action]int{
		action.ActionAttack: 56, action.ActionSkill: 25, action.ActionBurst: 30, action.ActionDash: 55,
		action.ActionJump: 56, action.ActionWalk: 45, action.ActionSwap: 44, action.ActionCharge: 56,
	}, 56)

	// tap E -> mount at +25 (an upper bound)
	r = newRig(t, rigOpt{})
	p := r.tapE()
	m := r.do(action.ActionSkill, nil)
	if m-p != 25 || r.twirly() != 2 {
		t.Fatalf("tap E -> mount at press + %d (twirly %v), want 25 and riding", m-p, r.twirly())
	}
	// mount press -> first mounted slam impact 68 f: mount 56 + hitmark 12, the
	// split estimated
	a := r.do(action.ActionAttack, nil)
	if a-m != 56 {
		t.Fatalf("mount -> mounted slam press at + %d, want 56", a-m)
	}
	r.tickTo(m + 69)
	wantInts(t, "mount -> first mounted slam", r.slamFrames(abilMounted), []int{m + 68})

	r = newRig(t, rigOpt{})
	r.k.Energy = r.k.EnergyMax
	ai, err = r.k.Burst(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	wantFrames(t, "burst", ai, map[action.Action]int{
		action.ActionAttack: 55, action.ActionSkill: 53, action.ActionDash: 53, action.ActionJump: 53,
		action.ActionWalk: 59, action.ActionSwap: 50,
	}, 59)

	r = newRig(t, rigOpt{})
	r.k.NormalCounter = 3
	ai, _ = r.k.Attack(map[string]int{})
	wantFrames(t, "N4", ai, map[action.Action]int{action.ActionAttack: 51, action.ActionWalk: 49}, ai.AnimationLength)

	r = newRig(t, rigOpt{})
	ai, _ = r.k.ChargeAttack(map[string]int{})
	wantFrames(t, "CA", ai, map[action.Action]int{
		action.ActionAttack: 54, action.ActionSkill: 50, action.ActionBurst: 50, action.ActionSwap: 49, action.ActionWalk: 56,
	}, ai.AnimationLength)

	// hitmarks
	r = newRig(t, rigOpt{})
	var press []int
	for range 4 {
		press = append(press, r.do(action.ActionAttack, nil))
	}
	r.settle()
	c := r.do(action.ActionAttack, nil)
	ca := r.do(action.ActionCharge, nil)
	r.settle()
	r.tick(30)
	wantInts(t, "N1 hits", []int{r.hitsNamed("Normal 0")[0].f}, []int{press[0] + 11})
	wantInts(t, "N2 hits", []int{r.hitsNamed("Normal 1")[0].f, r.hitsNamed("Normal 1")[1].f}, []int{press[1] + 14, press[1] + 18})
	wantInts(t, "N3 hit", []int{r.hitsNamed("Normal 2")[0].f}, []int{press[2] + 21})
	wantInts(t, "N4 hit", []int{r.hitsNamed("Normal 3")[0].f}, []int{press[3] + 15})
	wantInts(t, "CA hit", []int{r.hitsNamed("Charge")[0].f}, []int{ca + 21})
	_ = c
}

// the CA hits a 0.8 m circle 1 m ahead of her
func TestChargeReach(t *testing.T) {
	r := newRig(t, rigOpt{enemies: []info.Coord{{X: 0, Y: 3.5, R: 1}}})
	r.do(action.ActionAttack, nil)
	r.do(action.ActionCharge, nil)
	r.settle()
	r.tick(30)
	if n := len(r.hitsNamed("Charge")); n != 0 {
		t.Fatalf("CA hit an enemy 2.5 m away (surface): %d hits", n)
	}
}

// A1

func TestA1SelfOnly(t *testing.T) {
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}})
	xq := r.c.Player.ByIndex(r.idx[keys.Xingqiu])
	g0, x0 := r.k.Stat(attributes.GeoP), xq.Stat(attributes.GeoP)
	f := r.c.F
	r.c.Events.Emit(event.OnNightsoulBurst, r.trgs[0], &info.AttackEvent{})
	if d := r.k.Stat(attributes.GeoP) - g0; !approx(d, 0.2, 1e-9) {
		t.Fatalf("Kachina Geo DMG +%v after a Nightsoul Burst, want 0.2", d)
	}
	if xq.Stat(attributes.GeoP) != x0 {
		t.Fatalf("A1 buffed a teammate")
	}
	r.tickTo(f + 719)
	if !approx(r.k.Stat(attributes.GeoP)-g0, 0.2, 1e-9) {
		t.Fatalf("A1 ended before 720 f")
	}
	r.tickTo(f + 721)
	if r.k.Stat(attributes.GeoP) != g0 {
		t.Fatalf("A1 still up after 720 f")
	}
}

// A4

func TestA4LiveDef(t *testing.T) {
	r := newRig(t, rigOpt{})
	p := r.tapE()
	r.tickTo(p + 150)
	buff := make([]float64, attributes.EndStatType)
	buff[attributes.DEF] = 500
	r.k.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("test-def", -1),
		AffectedStat: attributes.DEF,
		Amount:       func() []float64 { return buff },
	})
	r.tickTo(p + 270)
	hs := r.hitsNamed(abilIndependent)
	if len(hs) != 2 {
		t.Fatalf("%d slams", len(hs))
	}
	for i, h := range hs {
		if !approx(h.info.FlatDmg, 0.2*h.def, 1e-6) {
			t.Errorf("slam %d FlatDmg %v, want 0.2 x live DEF %v", i+1, h.info.FlatDmg, h.def)
		}
	}
	if !approx(hs[1].def-hs[0].def, 500, 1e-6) {
		t.Fatalf("setup: DEF %v then %v", hs[0].def, hs[1].def)
	}
	r.settle()
	r.do(action.ActionSkill, nil) // mount
	r.settle()
	r.do(action.ActionAttack, nil)
	r.settle()
	r.tick(20)
	m := r.hitsNamed(abilMounted)[0]
	if !approx(m.info.FlatDmg, 0.2*m.def, 1e-6) {
		t.Errorf("mounted slam FlatDmg %v, want 0.2 x DEF %v", m.info.FlatDmg, m.def)
	}
}

// C1

func (r *rig) newShard() *crystallize.Shard {
	shd := crystallize.NewShield(r.idx[keys.Kachina], attributes.Hydro, r.c.F, 90, 0, -1)
	cs := crystallize.NewShard(r.c, r.trgs[0].Shape(), shd)
	r.c.Combat.AddGadget(cs)
	return cs
}

func TestC1Energy(t *testing.T) {
	r := newRig(t, rigOpt{cons: 1})
	r.k.Energy = 0
	s1 := r.newShard()
	r.tick(31)
	if !s1.AddShieldKillShard() {
		t.Fatalf("setup: shard not picked up")
	}
	if r.k.Energy != 3 {
		t.Fatalf("energy %v after a shard pickup (no Twirly out), want 3", r.k.Energy)
	}
	s2 := r.newShard()
	r.tick(31)
	s2.AddShieldKillShard()
	if r.k.Energy != 3 {
		t.Fatalf("energy %v after a 2nd pickup inside 5 s, want 3", r.k.Energy)
	}
	r.tick(300)
	r.c.Events.Emit(event.OnLunarCrystallize, r.trgs[0], &info.AttackEvent{})
	if r.k.Energy != 6 {
		t.Fatalf("energy %v after a Lunar-Crystallize, want 6", r.k.Energy)
	}

	r0 := newRig(t, rigOpt{})
	r0.k.Energy = 0
	s := r0.newShard()
	r0.tick(31)
	s.AddShieldKillShard()
	if r0.k.Energy != 0 {
		t.Fatalf("C0 gained %v energy from a shard", r0.k.Energy)
	}
}

func TestC1Absorb(t *testing.T) {
	for _, cons := range []int{0, 1} {
		r := newRig(t, rigOpt{cons: cons})
		r.newShard()
		r.tick(40)
		p := r.do(action.ActionSkill, map[string]int{"hold": 1})
		r.tickTo(p + 23 + 43)
		got := r.c.Player.Shields.Get(shield.Crystallize) != nil
		if got != (cons >= 1) {
			t.Fatalf("C%d: hold E picked up the shard: %v", cons, got)
		}
	}
}

// C4

func TestC4(t *testing.T) {
	r := newRig(t, rigOpt{cons: 4, party: []keys.Char{keys.Xingqiu}})
	d0 := r.k.Stat(attributes.DEFP)
	r.k.Energy = r.k.EnergyMax
	b := r.do(action.ActionBurst, nil)
	r.tickTo(b + 36)
	if d := r.k.Stat(attributes.DEFP) - d0; !approx(d, 0.08, 1e-9) {
		t.Fatalf("C4 DEF%% +%v with 1 enemy, want 0.08", d)
	}
	strike := b + 35
	r.tickTo(strike + 720 + 61)
	if r.k.Stat(attributes.DEFP) != d0 || r.fieldLeft() != 0 {
		t.Fatalf("C4 buff or field still up 61 f after the field ended")
	}

	// the field counts within 10 m of its centre (2.5 m ahead), and the
	// buff follows the active character
	r2 := newRig(t, rigOpt{cons: 4, party: []keys.Char{keys.Xingqiu}, enemies: []info.Coord{{X: 0, Y: 2, R: 1}, {X: 0, Y: 10.5, R: 1}}})
	xq := r2.c.Player.ByIndex(r2.idx[keys.Xingqiu])
	x0 := xq.Stat(attributes.DEFP)
	d0 = r2.k.Stat(attributes.DEFP)
	r2.k.Energy = r2.k.EnergyMax
	b = r2.do(action.ActionBurst, nil)
	r2.tickTo(b + 36)
	if d := r2.k.Stat(attributes.DEFP) - d0; !approx(d, 0.12, 1e-9) {
		t.Fatalf("C4 DEF%% +%v with 2 enemies in 10 m, want 0.12", d)
	}
	r2.swapTo(keys.Xingqiu)
	sw := r2.c.F
	if d := r2.k.Stat(attributes.DEFP) - d0; !approx(d, 0.12, 1e-9) {
		t.Fatalf("Kachina lost the C4 buff at the swap (+%v), want it kept until it runs out", d)
	}
	r2.tick(31)
	if d := xq.Stat(attributes.DEFP) - x0; !approx(d, 0.12, 1e-9) {
		t.Fatalf("active teammate C4 +%v, want 0.12", d)
	}
	r2.tickTo(sw + 61)
	if r2.k.Stat(attributes.DEFP) != d0 {
		t.Fatalf("off-field Kachina kept the C4 buff")
	}
}

// C6

func TestC6(t *testing.T) {
	r := newRig(t, rigOpt{cons: 6, party: []keys.Char{keys.Xingqiu}})
	add := func(target int, expiry int) {
		shd := crystallize.NewShield(r.kIdx, attributes.Hydro, r.c.F, 90, 0, expiry)
		shd.Target = target
		r.c.Player.Shields.Add(shd)
	}
	add(-1, r.c.F+900)
	r.tick(10)
	if n := len(r.hitsNamed(abilC6)); n != 0 {
		t.Fatalf("a new shield triggered C6 (%d hits)", n)
	}
	f := r.c.F
	add(-1, r.c.F+900) // replaced
	r.tick(10)
	hs := r.hitsNamed(abilC6)
	if len(hs) != 1 || hs[0].f != f+2 {
		t.Fatalf("C6 hits %v, want one at replacement + 2", hs)
	}
	c6 := hs[0].info
	if c6.AttackTag != attacks.AttackTagNone || c6.ICDTag != attacks.ICDTagNone || !c6.UseDef ||
		c6.Mult != 2 || c6.Element != attributes.Geo || c6.PoiseDMG != 100 {
		t.Fatalf("C6 hit data %+v (not a Charged Attack)", c6)
	}
	add(-1, r.c.F+900)
	r.tick(10)
	if n := len(r.hitsNamed(abilC6)); n != 1 {
		t.Fatalf("C6 fired again inside 5 s")
	}
	r.tickTo(f + 300)
	// a shield on a non-active teammate: replaced and breaking, no C6
	add(r.idx[keys.Xingqiu], r.c.F+900)
	add(r.idx[keys.Xingqiu], r.c.F+5)
	r.tick(10)
	if n := len(r.hitsNamed(abilC6)); n != 1 {
		t.Fatalf("a non-active character's shield triggered C6")
	}
	// the party shield replaced again after the cooldown: C6
	f2 := r.c.F
	add(-1, r.c.F+900)
	r.tick(5)
	hs = r.hitsNamed(abilC6)
	if len(hs) != 2 || hs[1].f != f2+2 {
		t.Fatalf("C6 after the cooldown: %v, want a hit at %d", hs, f2+2)
	}

	// a party shield that expires: C6 at expiry + 2
	r2 := newRig(t, rigOpt{cons: 6})
	e := r2.c.F + 5
	shd := crystallize.NewShield(r2.kIdx, attributes.Hydro, r2.c.F, 90, 0, e)
	r2.c.Player.Shields.Add(shd)
	r2.tick(10)
	hs = r2.hitsNamed(abilC6)
	if len(hs) != 1 || hs[0].f != e+2 {
		t.Fatalf("C6 on expiry: %v, want a hit at %d", hs, e+2)
	}
}

// Nightsoul and Scroll of the Hero of Cinder City

func TestScrollCrystallizeInBlessing(t *testing.T) {
	r := newRig(t, rigOpt{party: []keys.Char{keys.Xingqiu}, sets: map[keys.Set]int{keys.ScrollOfTheHeroOfCinderCity: 4}})
	xq := r.c.Player.ByIndex(r.idx[keys.Xingqiu])
	h0 := xq.Stat(attributes.HydroP)
	p := r.tapE()
	r.tickTo(p + 140)
	r.c.QueueAttack(info.AttackInfo{
		ActorIndex: r.idx[keys.Xingqiu],
		Abil:       "test hydro",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 50,
	}, combat.NewCircleHitOnTarget(r.trgs[0], nil, 1), 0, 0)
	r.tickTo(p + 144)
	if d := xq.Stat(attributes.HydroP) - h0; !approx(d, 0.40, 1e-9) {
		t.Fatalf("teammate Hydro DMG +%v after a slam Crystallize in blessing, want 0.40", d)
	}
}

// the independent Turbo Twirly as a Geo Construct

type fakeLimited struct{ key int }

func (f *fakeLimited) OnDestruct()                      {}
func (f *fakeLimited) Key() int                         { return f.key }
func (f *fakeLimited) Type() construct.GeoConstructType { return construct.GeoConstructZhongliSkill }
func (f *fakeLimited) Expiry() int                      { return -1 }
func (f *fakeLimited) IsLimited() bool                  { return true }
func (f *fakeLimited) Count() int                       { return 1 }
func (f *fakeLimited) Direction() info.Point            { return info.Point{} }
func (f *fakeLimited) Pos() info.Point                  { return info.Point{} }

func TestConstruct(t *testing.T) {
	r := newRig(t, rigOpt{})
	spawned := 0
	r.c.Events.Subscribe(event.OnConstructSpawned, func(args ...any) {
		if c, ok := args[0].(*construct.Construct); ok && (*c).Type() == construct.GeoConstructKachinaSkill {
			spawned++
		}
	}, "t-cons")
	n := func() int { return r.c.Constructs.CountByType(construct.GeoConstructKachinaSkill) }
	dur := func() int {
		v, err := conditional.Eval(r.c, []string{"construct", "duration", "kachina"})
		if err != nil {
			t.Fatal(err)
		}
		return v.(int)
	}
	p := r.tapE()
	r.tickTo(p + 12)
	if n() != 1 || spawned != 1 {
		t.Fatalf("tap E: %d Kachina constructs, %d spawn events; want 1 and 1", n(), spawned)
	}
	if d := dur(); d <= 10000 {
		t.Fatalf(".construct.duration.kachina = %d with a Turbo Twirly out, want a very large number", d)
	}
	// not in the 3-construct limit
	for i := range 4 {
		r.c.Constructs.New(&fakeLimited{key: 1000 + i}, false)
	}
	if n() != 1 {
		t.Fatalf("4 limited constructs removed the Twirly")
	}
	r.settle()
	r.do(action.ActionSkill, nil) // mount
	if n() != 0 || spawned != 1 || dur() != 0 {
		t.Fatalf("mount: %d constructs, %d spawn events, duration %d; want 0, 1 and 0", n(), spawned, dur())
	}
	r.settle()
	r.do(action.ActionSkill, nil) // dismount: a new Turbo Twirly
	if n() != 1 || spawned != 2 {
		t.Fatalf("dismount: %d constructs, %d spawn events; want 1 and 2", n(), spawned)
	}
	r.tickTo(r.c.F + 1000)
	if r.twirly() != 0 || n() != 0 || dur() != 0 {
		t.Fatalf("after the points ran out: twirly %v constructs %d duration %d", r.twirly(), n(), dur())
	}
}
