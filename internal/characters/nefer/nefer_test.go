package nefer

// Expected multipliers are written out by hand from the talent and passive values.

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/lauma"
	"github.com/genshinsim/gcsim/internal/template/dendrocore"
	_ "github.com/genshinsim/gcsim/internal/weapons/catalyst/apprentice"
	_ "github.com/genshinsim/gcsim/internal/weapons/catalyst/reliquary"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/catalog"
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

const (
	tSkillStart   = 24
	tCompletion   = 18
	tPhantasmFrom = 20
	tSuccess      = 9
	tHit1         = 10
	tHit2         = 24
	tCAHit        = 44
	tDance        = 540
	tSkillLock    = 69
	tBurstStart   = 98
	tBurstHit1    = 6
	tBurstHit2    = 51
	testSeed      = 20260927
)

type rigOpt struct {
	cons      int
	lvl       int // 0 = 90/90; 20 = 20/20 (no ascension)
	talents   [3]int
	dew       int
	lauma     bool    // Lauma in the party (Ascendant Gleam)
	laumaEM   float64 // Lauma's EM stat line
	em        float64 // Nefer's EM stat line (base EM 100 comes on top)
	reliquary bool    // Reliquary of Truth R1 instead of Apprentice's Notes
}

type hit struct {
	f    int
	info info.AttackInfo
	em   float64
}

type rig struct {
	t     *testing.T
	c     *core.Core
	s     *char
	idx   int
	trg   *enemy.Enemy
	hits  []hit
	apps  []hit
	dmg   []hit
	parts []float64
}

func newRig(t *testing.T, o rigOpt) *rig {
	t.Helper()
	c, _ := core.New(core.Opt{Seed: testSeed, Debug: true})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	trg := enemy.New(c, info.EnemyProfile{Level: 100, Resist: make(map[attributes.Element]float64), Pos: info.Coord{X: 0, Y: 2, R: 1}})
	c.Combat.AddEnemy(trg)
	weap := keys.ApprenticesNotes
	if o.reliquary {
		weap = keys.ReliquaryOfTruth
	}
	prof := testhelper.DefaultProfile(keys.Nefer, weap)
	prof.Weapon.Refine = 1
	prof.Base.Cons = o.cons
	prof.Stats[attributes.EM] = o.em
	if o.lvl == 20 {
		prof.Base.Level, prof.Base.MaxLevel = 20, 20
	}
	tal := o.talents
	if tal == [3]int{} {
		tal = [3]int{1, 10, 8}
	}
	prof.Talents = info.TalentProfile{Attack: tal[0], Skill: tal[1], Burst: tal[2]}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("add nefer: %v", err)
	}
	if o.lauma {
		lp := testhelper.DefaultProfile(keys.Lauma, keys.ApprenticesNotes)
		lp.Weapon.Refine = 1
		lp.Stats[attributes.EM] = o.laumaEM
		if _, err := c.AddChar(lp); err != nil {
			t.Fatalf("add lauma: %v", err)
		}
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	c.Flags.IgnoreBurstEnergy = true
	c.Combat.DefaultTarget = trg.Key()
	if o.dew > 0 {
		c.Player.SetVerdantDew(o.dew)
	}
	r := &rig{t: t, c: c, idx: idx, trg: trg}
	r.s = c.Player.ByIndex(idx).Character.(*char)
	c.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		ae := args[0].(*info.AttackEvent)
		r.hits = append(r.hits, hit{f: c.F, info: ae.Info, em: r.s.Stat(attributes.EM)})
	}, "t-hits")
	c.Events.Subscribe(event.OnElementApplied, func(args ...any) {
		if ae, ok := args[1].(*info.AttackEvent); ok {
			r.apps = append(r.apps, hit{f: c.F, info: ae.Info})
		}
	}, "t-apps")
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		r.dmg = append(r.dmg, hit{f: c.F, info: ae.Info})
	}, "t-dmg")
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		p := args[0].(character.Particle)
		r.parts = append(r.parts, p.Num)
	}, "t-parts")
	r.tick(1)
	return r
}

func (r *rig) tick(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

func (r *rig) waitReady(a action.Action, p map[string]int) {
	r.t.Helper()
	for i := 0; ; i++ {
		err := r.c.Player.ReadyCheck(a, keys.Nefer, p)
		if err == nil {
			return
		}
		if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) {
			r.t.Fatalf("unexpected ready error for %v: %v", a, err)
		}
		if i > 5000 {
			r.t.Fatalf("%v not ready after 5000 frames", a)
		}
		r.tick(1)
	}
}

// exec executes an action and returns its frame.
func (r *rig) exec(a action.Action, p map[string]int) int {
	r.t.Helper()
	if p == nil {
		p = map[string]int{}
	}
	r.waitReady(a, p)
	f := r.c.F
	if err := r.c.Player.Exec(a, keys.Nefer, p); err != nil {
		r.t.Fatalf("exec %v: %v", a, err)
	}
	return f
}

// do executes an action and waits until the next one can be queued.
func (r *rig) do(a action.Action, p map[string]int) {
	r.t.Helper()
	r.exec(a, p)
	for !r.c.Player.CanQueueNextAction() {
		r.tick(1)
	}
}

func (r *rig) named(abil string) []hit {
	var out []hit
	for i := range r.hits {
		h := &r.hits[i]
		if h.info.Abil == abil {
			out = append(out, *h)
		}
	}
	return out
}

func (r *rig) one(abil string) hit {
	r.t.Helper()
	h := r.named(abil)
	if len(h) != 1 {
		r.t.Fatalf("%q: %d hits, want 1", abil, len(h))
	}
	return h[0]
}

// near compares with a talent table value (printed to 6 significant figures).
func near(a, b float64) bool { return math.Abs(a-b) <= 6e-5*math.Max(1, math.Abs(b)) }

func shadeName(i int) string { return "Phantasm Performance (Shade " + string(rune('1'+i)) + ")" }

func TestMultipliers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		cons     int
		tal      [3]int
		skill    [2]float64
		n1, n2   [2]float64 // n2 unused at C6
		shades   [3]float64 // table value + C1's 0.6
		c6       [2]float64 // 0.85 + 0.6, 1.2 + 0.6
		b1, b2   [2]float64
		veilPer  float64
		burstLvl int
	}{
		{
			"C2 1/10/8", 2,
			[3]int{1, 10, 8},
			[2]float64{1.37491, 2.74982},
			[2]float64{0.44352, 0.88704},
			[2]float64{0.576576, 1.15315},
			[3]float64{1.728 + 0.6, 1.728 + 0.6, 2.304 + 0.6},
			[2]float64{},
			[2]float64{3.59424, 7.18848},
			[2]float64{5.39136, 10.7827},
			0.34, 8,
		},
		{
			"C0 10/10/10", 0,
			[3]int{10, 10, 10},
			[2]float64{1.37491, 2.74982},
			[2]float64{0.44352, 0.88704},
			[2]float64{0.576576, 1.15315},
			[3]float64{1.728, 1.728, 2.304},
			[2]float64{},
			[2]float64{4.04352, 8.08704},
			[2]float64{6.06528, 12.1306},
			0.40, 10,
		},
		// C3 and C5: Skill and Burst at level 13
		{
			"C6 10/10/10", 6,
			[3]int{10, 10, 10},
			[2]float64{1.62316, 3.24632},
			[2]float64{0.5236, 1.0472},
			[2]float64{},
			[3]float64{2.04 + 0.6, 2.04 + 0.6, 2.72 + 0.6},
			[2]float64{1.45, 1.80},
			[2]float64{4.7736, 9.5472},
			[2]float64{7.1604, 14.3208},
			0.49, 13,
		},
	} {
		// no ascension: no Veil of Falsehood
		r := newRig(t, rigOpt{cons: tc.cons, lvl: 20, talents: tc.tal, dew: 3})
		r.do(action.ActionSkill, nil)
		r.do(action.ActionCharge, nil)
		r.do(action.ActionBurst, nil)
		r.tick(200)

		sk := r.one(skillAbil)
		if !near(sk.info.Mult, tc.skill[0]) || !near(sk.info.FlatDmg/sk.em, tc.skill[1]) {
			t.Errorf("%s: skill %v / %v, want %v", tc.name, sk.info.Mult, sk.info.FlatDmg/sk.em, tc.skill)
		}
		h1 := r.one(phantasm1)
		if !near(h1.info.Mult, tc.n1[0]) || !near(h1.info.FlatDmg/h1.em, tc.n1[1]) {
			t.Errorf("%s: Nefer 1 %v / %v, want %v", tc.name, h1.info.Mult, h1.info.FlatDmg/h1.em, tc.n1)
		}
		if tc.cons < 6 {
			h2 := r.one(phantasm2)
			if !near(h2.info.Mult, tc.n2[0]) || !near(h2.info.FlatDmg/h2.em, tc.n2[1]) {
				t.Errorf("%s: Nefer 2 %v / %v, want %v", tc.name, h2.info.Mult, h2.info.FlatDmg/h2.em, tc.n2)
			}
		} else {
			h2, ex := r.one(phantasm2C6), r.one(c6ExtraAbil)
			if !near(h2.info.Mult, tc.c6[0]) || !near(ex.info.Mult, tc.c6[1]) {
				t.Errorf("%s: C6 hits %v / %v, want %v", tc.name, h2.info.Mult, ex.info.Mult, tc.c6)
			}
		}
		for i := range 3 {
			s := r.one(shadeName(i))
			if !near(s.info.Mult, tc.shades[i]) || s.info.AttackTag != attacks.AttackTagDirectLunarBloom || s.info.Durability != 0 || !s.info.UseEM {
				t.Errorf("%s: shade %d %+v, want Lunar-Bloom, no gauge, EM x %v", tc.name, i+1, s.info, tc.shades[i])
			}
		}
		b1, b2 := r.one(burst1Abil), r.one(burst2Abil)
		if !near(b1.info.Mult, tc.b1[0]) || !near(b1.info.FlatDmg/b1.em, tc.b1[1]) ||
			!near(b2.info.Mult, tc.b2[0]) || !near(b2.info.FlatDmg/b2.em, tc.b2[1]) {
			t.Errorf("%s: burst %v/%v %v/%v, want %v %v", tc.name, b1.info.Mult, b1.info.FlatDmg/b1.em, b2.info.Mult, b2.info.FlatDmg/b2.em, tc.b1, tc.b2)
		}
		if got := burstVeil[tc.burstLvl-1]; !near(got, tc.veilPer) {
			t.Errorf("%s: burst Veil bonus %v, want %v", tc.name, got, tc.veilPer)
		}
		if got := r.s.TalentLvlBurst(); got != tc.burstLvl-1 {
			t.Errorf("%s: burst level index %v, want %v", tc.name, got, tc.burstLvl-1)
		}
	}
}

// Veil of Falsehood: +8% per stack on every Phantasm hit, read at the hit.
func TestVeilMultiplier(t *testing.T) {
	// C2 in Nascent Gleam: the Skill gives 2 stacks
	r := newRig(t, rigOpt{cons: 2, dew: 3})
	r.do(action.ActionSkill, nil)
	if got := r.s.veilCount(); got != 2 {
		t.Fatalf("Veil after a C2 Skill: %v, want 2", got)
	}
	r.do(action.ActionCharge, nil)
	r.tick(60)
	h1 := r.one(phantasm1)
	if !near(h1.info.Mult, 0.44352*1.16) || !near(h1.info.FlatDmg/h1.em, 0.88704*1.16) {
		t.Errorf("Nefer 1 at 2 Veil: %v / %v, want x1.16", h1.info.Mult, h1.info.FlatDmg/h1.em)
	}
	for i, want := range []float64{2.328, 2.328, 2.904} {
		if s := r.one(shadeName(i)); !near(s.info.Mult, want*1.16) {
			t.Errorf("shade %d at 2 Veil: %v, want %v", i+1, s.info.Mult, want*1.16)
		}
	}

	// a stack gained between shades 2 and 3 raises only shade 3
	r = newRig(t, rigOpt{cons: 2, dew: 3})
	r.do(action.ActionSkill, nil)
	p := r.exec(action.ActionCharge, nil)
	for r.c.F < p+tPhantasmFrom+14 {
		r.tick(1)
	}
	r.s.addVeil(1, "test")
	r.tick(80)
	s1, s3 := r.one(shadeName(0)), r.one(shadeName(2))
	if !near(s1.info.Mult, 2.328*1.16) || !near(s3.info.Mult, 2.904*1.24) {
		t.Errorf("Veil read per hit: shade 1 %v (want %v), shade 3 %v (want %v)", s1.info.Mult, 2.328*1.16, s3.info.Mult, 2.904*1.24)
	}
}

func TestShadowDance(t *testing.T) {
	r := newRig(t, rigOpt{})
	p := r.exec(action.ActionSkill, nil)
	for !r.s.StatusIsActive(danceKey) {
		r.tick(1)
	}
	if got := r.c.F - p; got != tSkillStart {
		t.Errorf("Shadow Dance starts %d f after the press, want %d", got, tSkillStart)
	}
	s := r.c.F
	for r.s.StatusIsActive(danceKey) {
		r.tick(1)
	}
	// statuses are active through their expiry frame
	if got := r.c.F - s; got != tDance+1 {
		t.Errorf("Shadow Dance ended %d f after it started, want %d", got, tDance+1)
	}

	r = newRig(t, rigOpt{lauma: true})
	r.do(action.ActionSkill, nil)
	if !r.s.inDance() {
		t.Fatal("no Shadow Dance after the Skill")
	}
	if err := r.c.Player.Exec(action.ActionSwap, keys.Lauma, nil); err != nil {
		t.Fatal(err)
	}
	r.tick(2)
	if r.s.inDance() || r.s.StatusIsActive(danceKey) {
		t.Error("Shadow Dance survived a swap-out")
	}

	r = newRig(t, rigOpt{dew: 3})
	r.do(action.ActionSkill, nil)
	for i := range 3 {
		r.do(action.ActionCharge, nil)
		if i < 2 && !r.s.inDance() {
			t.Fatalf("Shadow Dance ended after %d Phantasms", i+1)
		}
	}
	if r.s.inDance() {
		t.Error("Shadow Dance still up after the 3rd Phantasm")
	}

	// a second Skill within 1.15 s is refused; a recast resets the charges
	r = newRig(t, rigOpt{})
	r.exec(action.ActionSkill, nil)
	r.tick(tSkillStart + tSkillLock)
	if ok, _ := r.s.ActionReady(action.ActionSkill, nil); ok {
		t.Errorf("second Skill ready %d f after the first hit, want refused", tSkillLock)
	}
	r.tick(1)
	if ok, _ := r.s.ActionReady(action.ActionSkill, nil); !ok {
		t.Errorf("second Skill not ready %d f after the first hit", tSkillLock+1)
	}
	r.s.phantasmLeft = 1
	r.do(action.ActionSkill, nil)
	if r.s.phantasmLeft != 3 {
		t.Errorf("recast left %d Phantasm charges, want 3", r.s.phantasmLeft)
	}
}

func TestPhantasmGateAndCost(t *testing.T) {
	r := newRig(t, rigOpt{dew: 3})
	stam := r.c.Player.Stam
	p := r.exec(action.ActionCharge, nil)
	cost := stam - r.c.Player.Stam
	r.tick(80)
	ca := r.one(chargeAbil)
	if ca.f-p != tCAHit || ca.info.ICDGroup != attacks.ICDGroupNeferExtraAttack {
		t.Errorf("normal CA at +%d (group %v), want +%d in Nefer_ExtraAttack", ca.f-p, ca.info.ICDGroup, tCAHit)
	}
	if math.Abs(cost-50) > 1e-9 {
		t.Errorf("normal CA Stamina %v, want 50", cost)
	}
	if r.c.Player.Dew() != 3 {
		t.Error("a normal CA spent dew")
	}

	r = newRig(t, rigOpt{})
	r.do(action.ActionSkill, nil)
	r.tick(200)
	stam = r.c.Player.Stam
	r.do(action.ActionCharge, nil)
	if got := stam - r.c.Player.Stam; math.Abs(got-25) > 1e-9 {
		t.Errorf("normal CA in Shadow Dance: Stamina %v, want 25", got)
	}
	if len(r.named(chargeAbil)) != 1 || len(r.named(phantasm1)) != 0 {
		t.Error("no dew: want a normal CA, not a Phantasm")
	}

	// Moonridge Dew pays when there is no Verdant Dew
	r = newRig(t, rigOpt{})
	r.c.Player.SetMoonridgeDew(1)
	r.do(action.ActionSkill, nil)
	r.tick(200)
	stam = r.c.Player.Stam
	p = r.exec(action.ActionCharge, nil)
	spent := -1
	for r.c.F < p+140 {
		r.tick(1)
		if spent < 0 && r.c.Player.Dew() == 0 {
			spent = r.c.F - p
		}
	}
	if spent != tPhantasmFrom+tSuccess {
		t.Errorf("dew spent at +%d, want +%d", spent, tPhantasmFrom+tSuccess)
	}
	if got := stam - r.c.Player.Stam; got != 0 {
		t.Errorf("Phantasm Stamina %v, want none", got)
	}
	if h := r.one(phantasm1); h.f-p != tPhantasmFrom+tHit1 {
		t.Errorf("Nefer hit 1 at +%d, want +%d", h.f-p, tPhantasmFrom+tHit1)
	}
	if h := r.one(phantasm2); h.f-p != tPhantasmFrom+tHit2 {
		t.Errorf("Nefer hit 2 at +%d, want +%d", h.f-p, tPhantasmFrom+tHit2)
	}
	for i, want := range []int{10, 13, 25} {
		if h := r.one(shadeName(i)); h.f-p != tPhantasmFrom+want {
			t.Errorf("shade %d at +%d, want +%d", i+1, h.f-p, tPhantasmFrom+want)
		}
	}

	// interrupted before the success point: nothing spent
	r = newRig(t, rigOpt{dew: 2})
	r.do(action.ActionSkill, nil)
	p = r.exec(action.ActionCharge, nil)
	for r.c.F < p+tPhantasmFrom+tSuccess-1 {
		r.tick(1)
	}
	r.c.Player.SetActionUsed(r.idx, action.ActionWalk, &action.Info{
		Frames: func(action.Action) int { return 1 }, AnimationLength: 1, CanQueueAfter: 1, State: action.Idle,
	})
	r.tick(120)
	if r.c.Player.Dew() != 2 || len(r.named(shadeName(0))) != 0 || r.s.phantasmLeft != 3 {
		t.Errorf("interrupted Phantasm: dew %v, shades %v, charges %v; want 2, 0, 3",
			r.c.Player.Dew(), len(r.named(shadeName(0))), r.s.phantasmLeft)
	}
}

func TestPhantasmCancel(t *testing.T) {
	for _, act := range []action.Action{action.ActionDash, action.ActionBurst} {
		for _, cancel := range []int{0, 1} {
			r := newRig(t, rigOpt{dew: 3})
			r.do(action.ActionSkill, nil)
			p := r.exec(action.ActionCharge, map[string]int{"cancel": cancel})
			d := r.exec(act, nil)
			r.tick(120)
			// cancel=1 cancels before her second hit
			want := tPhantasmFrom + tHit2 + 1
			if cancel == 1 {
				want = tPhantasmFrom + 10
			}
			if d-p != want {
				t.Errorf("%v cancel=%d: at +%d, want +%d", act, cancel, d-p, want)
			}
			hit2 := len(r.named(phantasm2))
			if (cancel == 1) != (hit2 == 0) {
				t.Errorf("%v cancel=%d: %d second Nefer hits", act, cancel, hit2)
			}
			for i := range 3 {
				if len(r.named(shadeName(i))) != 1 {
					t.Errorf("%v cancel=%d: shade %d should land once the success point has passed", act, cancel, i+1)
				}
			}
		}
	}
}

// With charge[cancel=1] the second hit is lost only when the dash comes before it lands.
func TestPhantasmCancelAfterSecondHit(t *testing.T) {
	for _, tc := range []struct {
		at   int
		hit2 int
	}{{30, 0}, {tPhantasmFrom + tHit2 - 1, 0}, {tPhantasmFrom + tHit2, 1}, {tPhantasmFrom + tHit2 + 1, 1}, {60, 1}} {
		r := newRig(t, rigOpt{dew: 3})
		r.do(action.ActionSkill, nil)
		p := r.exec(action.ActionCharge, map[string]int{"cancel": 1})
		for r.c.F < p+tc.at {
			r.tick(1)
		}
		d := r.exec(action.ActionDash, nil)
		r.tick(120)
		if d-p != tc.at {
			t.Fatalf("dash at +%d, want +%d", d-p, tc.at)
		}
		if got := len(r.named(phantasm2)); got != tc.hit2 {
			t.Errorf("dash at +%d: %d second Nefer hits, want %d", tc.at, got, tc.hit2)
		}
		for i := range 3 {
			if len(r.named(shadeName(i))) != 1 {
				t.Errorf("dash at +%d: shade %d missing", tc.at, i+1)
			}
		}
	}
}

// The Stamina cost follows the route that resolved, not the one the press expected.
func TestChargeStaminaFollowsRoute(t *testing.T) {
	// dew arrives while Slithering: only the Slither drain is paid
	r := newRig(t, rigOpt{})
	r.do(action.ActionSkill, nil)
	r.tick(200)
	stam := r.c.Player.Stam
	p := r.exec(action.ActionCharge, map[string]int{"hold": 60})
	for r.c.F < p+tCompletion+30 {
		r.tick(1)
	}
	r.c.Player.SetVerdantDew(1)
	r.tick(40)
	if len(r.named(phantasm1)) != 1 || len(r.named(chargeAbil)) != 0 {
		t.Fatalf("want 1 Phantasm and no normal CA, got %d and %d", len(r.named(phantasm1)), len(r.named(chargeAbil)))
	}
	if drop := stam - r.c.Player.Stam; drop < 0 || drop > 15 {
		t.Errorf("Phantasm after a Slither: Stamina %v spent, want only the drain (under 15)", drop)
	}

	// Shadow Dance ends before the charge completes
	r = newRig(t, rigOpt{dew: 3})
	r.do(action.ActionSkill, nil)
	r.tick(200)
	stam = r.c.Player.Stam
	p = r.exec(action.ActionCharge, nil)
	r.tick(5)
	r.s.endDance("test")
	r.tick(70)
	if len(r.named(phantasm1)) != 0 || len(r.named(chargeAbil)) != 1 {
		t.Fatalf("want a normal CA and no Phantasm, got %d and %d", len(r.named(chargeAbil)), len(r.named(phantasm1)))
	}
	if got := stam - r.c.Player.Stam; math.Abs(got-50) > 1e-9 {
		t.Errorf("normal CA after the dance ended: Stamina %v, want 50", got)
	}
	_ = p
}

// The press cost must not shorten a low-Stamina Slither.
func TestSlitherLowStaminaReachesDew(t *testing.T) {
	for _, stamina := range []float64{26, 30} {
		r := newRig(t, rigOpt{})
		r.do(action.ActionSkill, nil)
		r.tick(200)
		r.c.Player.Stam = stamina
		p := r.exec(action.ActionCharge, map[string]int{"hold": 60})
		for r.c.F < p+45 {
			r.tick(1)
		}
		r.c.Player.SetVerdantDew(1)
		r.tick(60)
		if len(r.named(phantasm1)) != 1 || len(r.named(chargeAbil)) != 0 {
			t.Errorf("Stamina %v: want 1 Phantasm and no normal CA, got %d and %d", stamina, len(r.named(phantasm1)), len(r.named(chargeAbil)))
		}
	}
}

func addSeeds(r *rig, n int) {
	for i := range n {
		r.c.Combat.AddGadget(r.s.newSeed(info.Point{X: float64(i), Y: 2}))
	}
}

func TestRoutesAndAbsorption(t *testing.T) {
	r := newRig(t, rigOpt{lauma: true, dew: 3})
	r.do(action.ActionSkill, nil)
	addSeeds(r, 2)
	p := r.exec(action.ActionCharge, nil)
	gained := -1
	for r.c.F < p+60 {
		r.tick(1)
		if gained < 0 && r.s.veilCount() == 2 {
			gained = r.c.F - p
		}
	}
	if gained != tCompletion {
		t.Errorf("held CA: 2 Veil at +%d, want +%d", gained, tCompletion)
	}
	if h := r.one(phantasm1); !near(h.info.Mult, 0.44352*1.16) {
		t.Errorf("Nefer hit 1 after absorbing 2: %v, want x1.16", h.info.Mult)
	}
	if r.s.liveSeeds() != 0 {
		t.Error("seeds left after absorption")
	}

	r = newRig(t, rigOpt{lauma: true, dew: 3})
	r.do(action.ActionSkill, nil)
	addSeeds(r, 2)
	r.do(action.ActionCharge, map[string]int{"short": 1})
	r.tick(60)
	if r.s.veilCount() != 0 || r.s.liveSeeds() != 2 || len(r.named(phantasm1)) != 1 {
		t.Errorf("short press: Veil %v, seeds %v, Phantasm %v; want 0, 2, 1", r.s.veilCount(), r.s.liveSeeds(), len(r.named(phantasm1)))
	}

	r = newRig(t, rigOpt{lauma: true})
	r.do(action.ActionSkill, nil)
	p = r.exec(action.ActionCharge, map[string]int{"hold": 60})
	for r.c.F < p+tCompletion+3 {
		r.tick(1)
	}
	addSeeds(r, 1)
	for r.c.F < p+tCompletion+5 {
		r.tick(1)
	}
	if r.s.veilCount() != 0 {
		t.Error("absorbed before the next 0.1 s Slither tick")
	}
	r.tick(1)
	if r.s.veilCount() != 1 {
		t.Errorf("Veil %v at the Slither tick, want 1", r.s.veilCount())
	}
	for r.c.F < p+tCompletion+30 {
		r.tick(1)
	}
	r.c.Player.SetVerdantDew(1)
	dewAt := r.c.F
	r.tick(60)
	h := r.one(phantasm1)
	if got := h.f - (dewAt + 1 + 2); got != tHit1 {
		t.Errorf("hold: Nefer hit 1 %d f after the Phantasm start, want %d", got, tHit1)
	}
}

func lunarBloom(r *rig) {
	r.trg.AttachOrRefill(&info.AttackEvent{Info: info.AttackInfo{Element: attributes.Hydro, Durability: 25}})
	r.trg.React(&info.AttackEvent{Info: info.AttackInfo{Element: attributes.Dendro, Durability: 25, ActorIndex: r.idx}})
}

func countTyp(r *rig, typ info.GadgetTyp) int {
	n := 0
	for _, g := range r.c.Combat.Gadgets() {
		if g != nil && g.GadgetTyp() == typ {
			n++
		}
	}
	return n
}

func TestSeeds(t *testing.T) {
	r := newRig(t, rigOpt{lauma: true})
	lunarBloom(r)
	r.tick(31)
	if countTyp(r, info.GadgetTypDendroCore) != 1 {
		t.Fatalf("want 1 core before the Skill")
	}
	p := r.exec(action.ActionSkill, nil)
	for r.c.F < p+tSkillStart+91 {
		r.tick(1)
	}
	if countTyp(r, info.GadgetTypDendroCore) != 0 || countTyp(r, info.GadgetTypSeedOfDeceit) != 1 {
		t.Errorf("after conversion: %d cores, %d seeds; want 0, 1", countTyp(r, info.GadgetTypDendroCore), countTyp(r, info.GadgetTypSeedOfDeceit))
	}
	cores := 0
	r.c.Events.Subscribe(event.OnDendroCore, func(...any) { cores++ }, "t-core")
	lunarBloom(r)
	r.tick(31)
	if cores != 0 || countTyp(r, info.GadgetTypSeedOfDeceit) != 2 {
		t.Errorf("Lunar-Bloom in the window: %d cores, %d seeds; want 0, 2", cores, countTyp(r, info.GadgetTypSeedOfDeceit))
	}
	nd := len(r.dmg)
	r.tick(720)
	if countTyp(r, info.GadgetTypSeedOfDeceit) != 0 {
		t.Error("seeds alive after 12 s")
	}
	if len(r.dmg) != nd {
		t.Error("a seed dealt damage")
	}
	for r.c.F < p+tSkillStart+901 {
		r.tick(1)
	}
	lunarBloom(r)
	r.tick(31)
	if cores != 1 {
		t.Errorf("after the window: %d cores, want 1", cores)
	}

	r = newRig(t, rigOpt{})
	r.do(action.ActionSkill, nil)
	lunarBloom(r)
	r.tick(31)
	if countTyp(r, info.GadgetTypSeedOfDeceit) != 0 || countTyp(r, info.GadgetTypDendroCore) != 1 {
		t.Error("Nascent: want a core, no seed")
	}

	// seeds do not count toward the core limit
	r = newRig(t, rigOpt{lauma: true})
	r.do(action.ActionSkill, nil)
	r.tick(100)
	for range 5 {
		r.c.Combat.AddGadget(dendrocore.New(r.c, r.trg.Shape(), &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.idx}}))
	}
	lunarBloom(r)
	r.tick(31)
	if countTyp(r, info.GadgetTypDendroCore) != 5 || countTyp(r, info.GadgetTypSeedOfDeceit) != 1 {
		t.Errorf("%d cores and %d seeds, want 5 and 1", countTyp(r, info.GadgetTypDendroCore), countTyp(r, info.GadgetTypSeedOfDeceit))
	}
}

func TestVeilEMBuff(t *testing.T) {
	emOf := func(r *rig) float64 { return r.s.Stat(attributes.EM) }

	// Ascendant Gleam, C0: a 4th stack at the cap retriggers the EM buff
	r := newRig(t, rigOpt{lauma: true})
	base := emOf(r)
	r.s.addVeil(2, "t")
	if emOf(r) != base {
		t.Error("EM buff before 3 stacks")
	}
	r.s.addVeil(1, "t")
	if math.Abs(emOf(r)-base-100) > 1e-9 || r.s.StatusDuration(veilEMKey) != 480 {
		t.Errorf("C0 at 3: EM +%v (%d f), want +100 for 480 f", emOf(r)-base, r.s.StatusDuration(veilEMKey))
	}
	r.tick(100)
	r.s.addVeil(1, "t")
	if r.s.StatusDuration(veilEMKey) != 480 {
		t.Error("refreshing the third stack did not renew the buff")
	}

	r = newRig(t, rigOpt{cons: 2, lauma: true})
	base = emOf(r)
	r.s.addVeil(4, "t")
	if emOf(r) != base {
		t.Error("C2: EM buff below 5 stacks")
	}
	r.s.addVeil(1, "t")
	if math.Abs(emOf(r)-base-200) > 1e-9 {
		t.Errorf("C2 at 5: EM +%v, want +200", emOf(r)-base)
	}

	r = newRig(t, rigOpt{cons: 2})
	base = emOf(r)
	r.do(action.ActionSkill, nil)
	r.tick(80)
	r.do(action.ActionSkill, nil)
	r.s.addVeil(1, "t")
	if r.s.veilCount() != 5 || emOf(r) != base {
		t.Errorf("Nascent C2: %d stacks, EM +%v; want 5, +0", r.s.veilCount(), emOf(r)-base)
	}
}

func TestBurst(t *testing.T) {
	r := newRig(t, rigOpt{cons: 2, lauma: true})
	r.s.addVeil(5, "t")
	p := r.exec(action.ActionBurst, nil)
	if cd := r.s.Cooldown(action.ActionBurst); cd != 900 {
		t.Errorf("burst CD %v, want 900", cd)
	}
	for r.c.F < p+tBurstStart-1 {
		r.tick(1)
	}
	if r.s.veilCount() != 5 {
		t.Error("Veil consumed too early")
	}
	r.tick(1)
	if r.s.veilCount() != 0 {
		t.Errorf("Veil not consumed at +%d", tBurstStart)
	}
	r.tick(120)
	h1, h2 := r.one(burst1Abil), r.one(burst2Abil)
	if h1.f-p != tBurstStart+tBurstHit1 || h2.f-p != tBurstStart+tBurstHit2 {
		t.Errorf("burst hits at +%d/+%d, want +%d/+%d", h1.f-p, h2.f-p, tBurstStart+tBurstHit1, tBurstStart+tBurstHit2)
	}
	// burst hits only
	for _, h := range []hit{h1, h2} {
		if v := burstDmgP(r, h.info); !near(v, 1.70) {
			t.Errorf("burst Veil bonus %v on %s, want 1.70", v, h.info.Abil)
		}
	}
	if v := burstDmgP(r, info.AttackInfo{ActorIndex: r.idx, AttackTag: attacks.AttackTagExtra}); v != 0 {
		t.Errorf("burst Veil bonus on a Charged Attack: %v", v)
	}
}

func burstDmgP(r *rig, ai info.AttackInfo) float64 {
	ae := &info.AttackEvent{Info: ai, Snapshot: info.Snapshot{}}
	before := ae.Snapshot.Stats[attributes.DmgP]
	r.s.ApplyAttackMods(ae, r.trg)
	return ae.Snapshot.Stats[attributes.DmgP] - before
}

func TestA4(t *testing.T) {
	const em = 650.91
	s := 0.001*em - 0.5 // +15.091% from 150.91 EM above 500
	for _, tc := range []struct {
		name string
		lvl  int
		want float64 // partial dew per Slither frame
	}{
		{"A4", 0, 0.5 * (1 + s)},
		{"no A4", 20, 0},
	} {
		r := newRig(t, rigOpt{lvl: tc.lvl, em: em - 100})
		if got := r.s.Stat(attributes.EM); math.Abs(got-em) > 1e-9 {
			t.Fatalf("EM %v, want %v", got, em)
		}
		r.tick(60)
		r.do(action.ActionSkill, nil)
		r.c.Player.OnLunarBloom()
		r.c.Events.Emit(event.OnLunarBloom, r.trg, &info.AttackEvent{})
		r.tick(160) // the base dew window is over, the 5 s A4 window is not
		r.c.Player.SetVerdantDew(0)
		before := r.c.Player.PartialVerdantDew()
		r.tick(30)
		if r.c.Player.PartialVerdantDew() != before {
			t.Errorf("%s: dew gained outside Slither", tc.name)
		}
		p := r.exec(action.ActionCharge, map[string]int{"hold": 60})
		for r.c.F < p+tCompletion {
			r.tick(1)
		}
		before = r.c.Player.PartialVerdantDew()
		r.tick(40)
		got := (r.c.Player.PartialVerdantDew() - before) / 40
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: %v partial dew per Slither frame, want %v", tc.name, got, tc.want)
		}
	}
}

func TestC4(t *testing.T) {
	dewAfterLunarBloom := func(r *rig) int {
		r.c.Player.OnLunarBloom()
		start := r.c.F
		for range 400 {
			r.tick(1)
			if r.c.Player.Dew() > 0 {
				return r.c.F - start
			}
		}
		return -1
	}
	// 146 partials at 1.25 per frame, +1 for the window to open
	r := newRig(t, rigOpt{cons: 4})
	r.do(action.ActionSkill, nil)
	if got := dewAfterLunarBloom(r); got != 1+117 {
		t.Errorf("C4 in Shadow Dance: dew %d f after the Lunar-Bloom, want 118", got)
	}
	r = newRig(t, rigOpt{cons: 4})
	if got := dewAfterLunarBloom(r); got != 1+146 {
		t.Errorf("C4 outside Shadow Dance: dew after %d f, want 147", got)
	}

	r = newRig(t, rigOpt{cons: 4})
	r.do(action.ActionSkill, nil)
	if !r.trg.ResistModIsActive(c4ShredKey) {
		t.Fatal("no C4 shred in Shadow Dance")
	}
	for r.s.StatusIsActive(danceKey) {
		r.tick(1)
	}
	r.tick(250)
	if !r.trg.ResistModIsActive(c4ShredKey) {
		t.Error("C4 shred gone before 4.5 s")
	}
	r.tick(40)
	if r.trg.ResistModIsActive(c4ShredKey) {
		t.Error("C4 shred still up 4.5 s after Shadow Dance")
	}
}

func TestC6(t *testing.T) {
	for _, ascendant := range []bool{true, false} {
		r := newRig(t, rigOpt{cons: 6, lauma: ascendant, dew: 3})
		r.do(action.ActionSkill, nil)
		p := r.exec(action.ActionCharge, nil)
		r.tick(160)
		h2, ex := r.one(phantasm2C6), r.one(c6ExtraAbil)
		if h2.info.AttackTag != attacks.AttackTagDirectLunarBloom || h2.info.Durability != 0 {
			t.Errorf("C6 hit 2 %+v, want Lunar-Bloom without gauge", h2.info)
		}
		if ex.f-p != tPhantasmFrom+38 {
			t.Errorf("C6 extra hit at +%d, want +%d", ex.f-p, tPhantasmFrom+38)
		}
		want := 0.0
		if ascendant {
			want = 0.15
		}
		for _, d := range r.dmg {
			if d.info.ActorIndex == r.idx && d.info.AttackTag == attacks.AttackTagDirectLunarBloom && math.Abs(d.info.Elevation-want) > 1e-12 {
				t.Errorf("ascendant=%v: %s elevation %v, want %v", ascendant, d.info.Abil, d.info.Elevation, want)
			}
		}
	}
}

func TestICD(t *testing.T) {
	r := newRig(t, rigOpt{})
	for range 3 {
		r.do(action.ActionCharge, nil)
	}
	r.tick(60)
	n := 0
	for _, a := range r.apps {
		if a.info.Abil == chargeAbil {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d of 3 normal CAs applied Dendro, want 3", n)
	}
	r = newRig(t, rigOpt{dew: 3})
	r.do(action.ActionSkill, nil)
	r.tick(200)
	r.do(action.ActionCharge, nil)
	r.tick(60)
	got := map[string]int{}
	for _, a := range r.apps {
		got[a.info.Abil]++
	}
	if got[phantasm1] != 1 || got[phantasm2] != 0 || got[shadeName(0)] != 0 {
		t.Errorf("applications %v: want Nefer 1 once, Nefer 2 and shades never", got)
	}
}

func TestParticles(t *testing.T) {
	seen := map[float64]bool{}
	for i := range 12 {
		r := newRig(t, rigOpt{})
		r.c.Rand.Seed(int64(1000 + i))
		r.do(action.ActionSkill, nil)
		r.tick(200)
		if len(r.parts) != 1 || (r.parts[0] != 2 && r.parts[0] != 3) {
			t.Fatalf("seed %d: particles %v, want one batch of 2 or 3", i, r.parts)
		}
		seen[r.parts[0]] = true
		r.c.Player.SetVerdantDew(3)
		r.do(action.ActionCharge, nil)
		r.do(action.ActionBurst, nil)
		r.tick(200)
		if len(r.parts) != 1 {
			t.Fatalf("seed %d: particles from CA / Phantasm / burst: %v", i, r.parts)
		}
	}
	if !seen[2] || !seen[3] {
		t.Errorf("over 12 seeds saw %v, want both 2 and 3", seen)
	}
}

func TestBenediction(t *testing.T) {
	const em = 650.91
	for _, tc := range []struct {
		name  string
		lauma bool
		want  float64
	}{
		{"alone", false, em * 0.000175},
		// the two bonuses add
		{"with Lauma", true, em*0.000175 + 0.14},
	} {
		r := newRig(t, rigOpt{lvl: 20, lauma: tc.lauma, laumaEM: 900, em: em - 100, dew: 3})
		r.do(action.ActionSkill, nil)
		r.do(action.ActionCharge, nil)
		r.tick(60)
		found := false
		for _, d := range r.dmg {
			if d.info.Abil == shadeName(0) {
				found = true
				if math.Abs(d.info.BaseDmgBonus-tc.want) > 1e-9 {
					t.Errorf("%s: shade Base DMG bonus %v, want %v", tc.name, d.info.BaseDmgBonus, tc.want)
				}
			}
		}
		if !found {
			t.Errorf("%s: no shade damage", tc.name)
		}
	}
}

// Her Skill counts as a Skill and her shades as her own Lunar-Bloom DMG.
func TestReliquaryOfTruth(t *testing.T) {
	r := newRig(t, rigOpt{reliquary: true, dew: 3})
	em0, cd0 := r.s.Stat(attributes.EM), r.s.Stat(attributes.CD)
	r.do(action.ActionSkill, nil)
	if got := r.s.Stat(attributes.EM) - em0; math.Abs(got-80) > 1e-9 {
		t.Errorf("Secret of Lies: EM +%v, want +80", got)
	}
	r.do(action.ActionCharge, nil)
	r.tick(40)
	if got := r.s.Stat(attributes.CD) - cd0; math.Abs(got-0.24*1.5) > 1e-9 {
		t.Errorf("Moon of Truth with Secret of Lies: CRIT DMG +%v, want +0.36", got)
	}
}

func TestBaseStats(t *testing.T) {
	bs, err := character.AvatarBaseStat(info.CharacterBase{Level: 90, MaxLevel: 90}, catalog.CharacterMap[keys.Nefer])
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		stat attributes.Stat
		want float64
	}{
		{"base HP", attributes.BaseHP, 12703.91},
		{"base ATK", attributes.BaseATK, 344.42},
		{"base DEF", attributes.BaseDEF, 799.30},
		{"CRIT DMG", attributes.CD, 0.5 + 0.384},
	} {
		if math.Abs(bs[c.stat]-c.want) > 0.006 {
			t.Errorf("%s %.4f, want %.2f", c.name, bs[c.stat], c.want)
		}
	}
}

// Her hitlag delays the shade and C6 hits, not the burst's.
func TestHitlagOnGadgetHits(t *testing.T) {
	const lag = 30.0
	r := newRig(t, rigOpt{cons: 6, dew: 3})
	r.do(action.ActionSkill, nil)
	p := r.exec(action.ActionCharge, nil)
	for r.c.F < p+tPhantasmFrom+tHit1+1 {
		r.tick(1)
	}
	r.s.ApplyHitlag(0.01, lag)
	r.tick(200)
	if h := r.one(shadeName(0)); h.f-p != tPhantasmFrom+10 {
		t.Errorf("shade 1 at +%d, want +%d (before the hitlag)", h.f-p, tPhantasmFrom+10)
	}
	shift := -1
	for _, x := range []struct {
		abil string
		at   int
	}{
		{shadeName(1), 13},
		{shadeName(2), 25},
		{phantasm2C6, tHit2},
		{c6ExtraAbil, 38},
	} {
		d := r.one(x.abil).f - p - tPhantasmFrom - x.at
		if d < int(lag)-1 || d > int(lag) {
			t.Errorf("%s delayed %d f by %v f of hitlag", x.abil, d, lag)
		}
		if shift >= 0 && d != shift {
			t.Errorf("%s delayed %d f, others %d f", x.abil, d, shift)
		}
		shift = d
	}

	r = newRig(t, rigOpt{})
	p = r.exec(action.ActionBurst, nil)
	for r.c.F < p+tBurstStart+tBurstHit1+1 {
		r.tick(1)
	}
	r.s.ApplyHitlag(0.01, lag)
	r.tick(200)
	if h := r.one(burst2Abil); h.f-p != tBurstStart+tBurstHit2 {
		t.Errorf("burst hit 2 at +%d with her hitlag, want +%d", h.f-p, tBurstStart+tBurstHit2)
	}
}

func TestChargeParams(t *testing.T) {
	r := newRig(t, rigOpt{})
	for _, p := range []map[string]int{
		{"short": 2},
		{"short": -1},
		{"cancel": 2},
		{"cancel": -1},
		{"hold": -1},
		{"hold": 151},
		{"short": 1, "hold": 30},
	} {
		if _, err := r.s.ChargeAttack(p); err == nil {
			t.Errorf("charge %v accepted", p)
		}
	}
	r = newRig(t, rigOpt{})
	evt, err := r.s.ChargeAttack(map[string]int{"hold": 150})
	if err != nil {
		t.Fatal(err)
	}
	if want := tCompletion + 150 + 2 + 106; evt.AnimationLength != want {
		t.Errorf("hold=150: AnimationLength %d, want %d", evt.AnimationLength, want)
	}
}

func TestFrameInvariants(t *testing.T) {
	for _, cancel := range []int{0, 1} {
		r := newRig(t, rigOpt{cons: 6})
		p := map[string]int{"cancel": cancel}
		for _, f := range []func(map[string]int) (action.Info, error){r.s.Attack, r.s.Skill, r.s.Burst, r.s.ChargeAttack} {
			evt, err := f(p)
			if err != nil {
				t.Fatal(err)
			}
			for act := range action.EndActionType {
				if evt.Frames(act) > evt.AnimationLength || evt.Frames(act) < evt.CanQueueAfter {
					t.Errorf("cancel=%d: Frames(%v)=%d outside [%d, %d]", cancel, act, evt.Frames(act), evt.CanQueueAfter, evt.AnimationLength)
				}
			}
		}
	}
}
