package venti

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/sucrose"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Expected values are worked by hand from the talent text at talent level 10:
//
//	N1 arrow 40.29%, N2 87.72%, Windsunder Arrow DMG 250% Normal Attack DMG,
//	Fully-Charged Aimed Shot 223.2%, Skyward Sonnet press 496.8%,
//	Wind's Grand Ode DoT 67.68%, absorbed element DoT 33.84%.
const (
	n1Mult         = 0.4029
	n2Mult         = 0.8772
	windsunderN1   = 1.00725 // 40.29% x 250%
	windsunderN2   = 2.193   // 87.72% x 250%
	c1HexArrow     = 0.20145 // 20% of a 100.725% Windsunder Arrow
	c1AimArrow     = 0.744   // 33.3% (1/3) of a 223.2% Fully-Charged Aimed Shot
	skillPressMult = 4.968
	breezePress    = 14.904 // 300% of 496.8%
	burstDotMult   = 0.6768
	boostedDot     = 0.91368 // 135% of 67.68%
)

func init() {
	testhelper.RegisterTestWeapon()
}

type hit struct {
	f      int
	abil   string
	ele    attributes.Element
	tag    attacks.AttackTag
	icd    attacks.ICDTag
	mult   float64
	dmg    float64
	cd     float64
	dmgP   float64
	actor  int
	target info.TargetKey
}

type harness struct {
	t     *testing.T
	c     *core.Core
	trg   *enemy.Enemy
	venti int
	other int
	hits  []hit
}

type setup struct {
	cons     int
	hexerei  *int // nil: param not given
	otherHex bool // second party member is a Hexerei character
}

func intp(v int) *int { return &v }

func newHarness(t *testing.T, s setup) *harness {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 3, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Venti, testhelper.TestWeaponKey)
	prof.Base.Cons = s.cons
	prof.Talents = info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}
	prof.Stats[attributes.CR] = -1 // no random crits
	if s.hexerei != nil {
		prof.Params["hexerei"] = *s.hexerei
	}
	vIdx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	// second party member: Sucrose, a Hexerei character when her own hexerei param is 1
	oProf := testhelper.DefaultProfile(keys.Sucrose, testhelper.TestWeaponKey)
	oProf.Params["hexerei"] = 0
	if s.otherHex {
		oProf.Params["hexerei"] = 1
	}
	oIdx, err := c.AddChar(oProf)
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(vIdx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = trg.Key()

	h := &harness{t: t, c: c, trg: trg, venti: vIdx, other: oIdx}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		ae := args[1].(*info.AttackEvent)
		h.hits = append(h.hits, hit{
			f:      c.F,
			abil:   ae.Info.Abil,
			ele:    ae.Info.Element,
			tag:    ae.Info.AttackTag,
			icd:    ae.Info.ICDTag,
			mult:   ae.Info.Mult,
			dmg:    args[2].(float64),
			cd:     ae.Snapshot.Stats[attributes.CD],
			dmgP:   ae.Snapshot.Stats[attributes.DmgP],
			actor:  ae.Info.ActorIndex,
			target: e.Key(),
		})
	}, "venti-test-hits")
	h.advance(1)
	return h
}

func (h *harness) advance(n int) {
	for range n {
		h.c.F++
		h.c.Tick()
	}
}

// do executes the action as soon as the player accepts it and returns the frame it started.
func (h *harness) do(a action.Action, k keys.Char, p map[string]int) int {
	h.t.Helper()
	if p == nil {
		p = map[string]int{}
	}
	for !h.c.Player.CanQueueNextAction() {
		h.advance(1)
	}
	for {
		err := h.c.Player.Exec(a, k, p)
		switch {
		case err == nil:
			return h.c.F
		case errors.Is(err, player.ErrActionNotReady), errors.Is(err, player.ErrPlayerNotReady), errors.Is(err, player.ErrActionNoOp):
			h.advance(1)
		default:
			h.t.Fatalf("exec %v: %v", a, err)
		}
	}
}

func (h *harness) burst() int {
	h.c.Player.ByIndex(h.venti).AddEnergy("test", 100)
	return h.do(action.ActionBurst, keys.Venti, nil)
}

func (h *harness) hitsWith(abil string) []hit {
	var out []hit
	for _, x := range h.hits {
		if x.abil == abil {
			out = append(out, x)
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestNormalAttackUnchangedWithoutHexerei(t *testing.T) {
	for name, s := range map[string]setup{
		"param absent": {otherHex: true},
		"hexerei=0":    {hexerei: intp(0), otherHex: true},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, s)
			h.burst()
			h.do(action.ActionAttack, keys.Venti, nil)
			h.advance(120)
			n1 := h.hitsWith("Normal 0")
			if len(n1) != 2 {
				t.Fatalf("expected 2 Physical N1 arrows during the Stormeye, got %v", len(n1))
			}
			for _, x := range n1 {
				if x.ele != attributes.Physical || !near(x.mult, n1Mult) || x.icd != attacks.ICDTagNone {
					t.Errorf("N1 arrow changed: %+v", x)
				}
			}
			if len(h.hitsWith("Windsunder Arrow 0")) != 0 {
				t.Errorf("no Windsunder Arrows expected without the upgrade")
			}
		})
	}
}

func TestStormeyeUnchangedWithoutHexerei(t *testing.T) {
	h := newHarness(t, setup{otherHex: true})
	h.burst()
	// attack through the whole Stormeye; without the upgrade it is never extended
	for range 12 {
		h.do(action.ActionAttack, keys.Venti, nil)
	}
	h.advance(900)
	ticks := h.hitsWith("Wind's Grand Ode")
	// 8s of Stormeye at one tick every 0.4s
	if len(ticks) != 20 {
		t.Errorf("expected 20 Stormeye ticks, got %v", len(ticks))
	}
	for _, x := range ticks {
		if !near(x.mult, burstDotMult) {
			t.Errorf("tick mult changed: %v", x.mult)
		}
	}
}

func TestWindsunderArrowNeedsSecretRite(t *testing.T) {
	// Venti is Hexerei but alone: no Secret Rite, so Normal Attacks stay Physical
	h := newHarness(t, setup{hexerei: intp(1), otherHex: false})
	h.burst()
	h.do(action.ActionAttack, keys.Venti, nil)
	h.advance(120)
	if n := len(h.hitsWith("Normal 0")); n != 2 {
		t.Errorf("expected 2 Physical N1 arrows without Secret Rite, got %v", n)
	}
}

func TestWindsunderArrow(t *testing.T) {
	h := newHarness(t, setup{hexerei: intp(1), otherHex: true})

	// no Stormeye yet: ordinary Physical arrows
	h.do(action.ActionAttack, keys.Venti, nil)
	h.advance(60)
	if n := len(h.hitsWith("Normal 0")); n != 2 {
		t.Fatalf("expected 2 Physical N1 arrows before the burst, got %v", n)
	}

	h.burst()
	h.do(action.ActionAttack, keys.Venti, nil) // N1
	h.do(action.ActionAttack, keys.Venti, nil) // N2
	h.advance(120)

	n1 := h.hitsWith("Windsunder Arrow 0")
	if len(n1) != 2 {
		t.Fatalf("expected both N1 arrows converted, got %v", len(n1))
	}
	for _, x := range n1 {
		if x.ele != attributes.Anemo || x.tag != attacks.AttackTagNormal || !near(x.mult, windsunderN1) {
			t.Errorf("bad Windsunder N1 arrow: %+v", x)
		}
	}
	n2 := h.hitsWith("Windsunder Arrow 1")
	if len(n2) != 1 || !near(n2[0].mult, windsunderN2) {
		t.Errorf("expected one Windsunder N2 arrow at %v, got %+v", windsunderN2, n2)
	}
}

func TestStormeyeExtension(t *testing.T) {
	h := newHarness(t, setup{hexerei: intp(1), otherHex: true})
	q := h.burst()
	// N1's two arrows land 10f apart (> 0.1s ICD): two extensions. Later hits are capped at 2.
	for range 6 {
		h.do(action.ActionAttack, keys.Venti, nil)
	}
	h.advance(1)
	venti := h.c.Player.ByIndex(h.venti)
	// burst CD: 15s starting 81f after the cast, +0.5s per extension
	if got, want := venti.Cooldown(action.ActionBurst), q+81+15*60+2*30-h.c.F; got != want {
		t.Errorf("burst cooldown remaining: got %v, want %v", got, want)
	}
	// A4 energy arrives when the 8s+2s Stormeye ends (Stormeye starts 94f after the cast)
	h.advance(q + 94 + 8*60 + 60 - h.c.F)
	if e := venti.Energy; e != 0 {
		t.Errorf("A4 energy should wait for the extended Stormeye, energy %v at %v", e, h.c.F-q)
	}
	h.advance(2 * 60)
	if e := venti.Energy; e != 15 {
		t.Errorf("expected A4 energy 15 after the extended Stormeye, got %v", e)
	}
	h.advance(300)
	// 10s of Stormeye at one tick every 0.4s
	if n := len(h.hitsWith("Wind's Grand Ode")); n != 25 {
		t.Errorf("expected 25 Stormeye ticks after two 1s extensions, got %v", n)
	}
}

func TestStormeyeNotExtendedOffField(t *testing.T) {
	h := newHarness(t, setup{hexerei: intp(1), otherHex: true})
	q := h.burst()
	// slow arrows: Venti swaps out before they land
	h.do(action.ActionAttack, keys.Venti, map[string]int{"travel": 60})
	h.do(action.ActionSwap, keys.Sucrose, nil)
	h.advance(q + 250 - h.c.F)
	if n := len(h.hitsWith("Windsunder Arrow 0")); n != 2 {
		t.Fatalf("expected 2 Windsunder arrows, got %v", n)
	}
	if got, want := h.c.Player.ByIndex(h.venti).Cooldown(action.ActionBurst), q+81+15*60-h.c.F; got != want {
		t.Errorf("burst cooldown should be unchanged: remaining %v, want %v", got, want)
	}
	h.advance(900)
	if n := len(h.hitsWith("Wind's Grand Ode")); n != 20 {
		t.Errorf("arrows landing off-field must not extend the Stormeye: %v ticks", n)
	}
}

func TestSecretRiteSwirl(t *testing.T) {
	run := func(t *testing.T, s setup, swapOut bool) (*harness, []int) {
		h := newHarness(t, s)
		var swirls []int
		h.c.Events.Subscribe(event.OnSwirlHydro, func(args ...any) {
			swirls = append(swirls, h.c.F)
		}, "test-swirl")
		q := h.burst()
		if swapOut {
			h.do(action.ActionSwap, keys.Sucrose, nil)
		}
		h.advance(q + 150 - h.c.F)
		h.c.QueueAttackEvent(&info.AttackEvent{
			Info:    info.AttackInfo{ActorIndex: h.other, Element: attributes.Hydro, Durability: 25},
			Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
		}, 0)
		h.advance(800)
		return h, swirls
	}

	t.Run("venti on-field swirls", func(t *testing.T) {
		h, swirls := run(t, setup{hexerei: intp(1), otherHex: true}, false)
		if len(swirls) == 0 {
			t.Fatal("expected the Stormeye to swirl the Hydro aura")
		}
		first, last := swirls[0], swirls[len(swirls)-1]
		boosted := 0
		for _, x := range h.hitsWith("Wind's Grand Ode") {
			switch {
			case x.f <= first:
				if !near(x.mult, burstDotMult) {
					t.Errorf("tick at %v before any swirl: mult %v", x.f, x.mult)
				}
			case x.f > last+4*60:
				if !near(x.mult, burstDotMult) {
					t.Errorf("tick at %v more than 4s after the last swirl: mult %v", x.f, x.mult)
				}
			case x.f < first+4*60:
				if !near(x.mult, boostedDot) {
					t.Errorf("tick at %v within 4s of a swirl: mult %v, want %v", x.f, x.mult, boostedDot)
				}
				boosted++
			}
		}
		if boosted == 0 {
			t.Errorf("expected boosted Stormeye ticks")
		}
	})

	t.Run("active character gets the DMG bonus", func(t *testing.T) {
		h := newHarness(t, setup{hexerei: intp(1), otherHex: true})
		h.burst()
		h.advance(110)
		h.c.QueueAttackEvent(&info.AttackEvent{
			Info:    info.AttackInfo{ActorIndex: h.other, Element: attributes.Hydro, Durability: 25},
			Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
		}, 0)
		h.do(action.ActionAttack, keys.Venti, nil)
		h.advance(80)
		var withBuff bool
		for _, x := range h.hitsWith("Windsunder Arrow 0") {
			if near(x.dmgP, 0.5) {
				withBuff = true
			}
		}
		if !withBuff {
			t.Errorf("expected a Windsunder Arrow with the +50%% DMG after Venti's swirl: %+v", h.hitsWith("Windsunder Arrow 0"))
		}
	})

	t.Run("off-field Stormeye swirls do not count", func(t *testing.T) {
		h, swirls := run(t, setup{hexerei: intp(1), otherHex: true}, true)
		if len(swirls) == 0 {
			t.Fatal("expected the Stormeye to swirl the Hydro aura")
		}
		for _, x := range h.hitsWith("Wind's Grand Ode") {
			if !near(x.mult, burstDotMult) {
				t.Errorf("swirl by off-field Venti must not boost the Stormeye: tick mult %v", x.mult)
			}
		}
	})

	t.Run("no upgrade", func(t *testing.T) {
		h, _ := run(t, setup{otherHex: true}, false)
		for _, x := range h.hitsWith("Wind's Grand Ode") {
			if !near(x.mult, burstDotMult) {
				t.Errorf("tick mult changed without the upgrade: %v", x.mult)
			}
		}
	})
}

func TestC1Hexerei(t *testing.T) {
	h := newHarness(t, setup{cons: 1, hexerei: intp(1), otherHex: true})
	h.burst()
	h.do(action.ActionAttack, keys.Venti, nil) // N1: two arrows 10f apart, 0.25s ICD -> one pair
	h.do(action.ActionAttack, keys.Venti, nil) // N2
	h.advance(120)
	extra := h.hitsWith("Windsunder Arrow 0 (C1)")
	if len(extra) != 2 {
		t.Fatalf("expected 2 tracking arrows from N1 (0.25s ICD), got %v", len(extra))
	}
	for _, x := range extra {
		if !near(x.mult, c1HexArrow) || x.ele != attributes.Anemo {
			t.Errorf("bad C1 tracking arrow: %+v", x)
		}
	}
	if n := len(h.hitsWith("Windsunder Arrow 1 (C1)")); n != 2 {
		t.Errorf("expected 2 tracking arrows from N2, got %v", n)
	}
}

func TestC1AimedShotUnchanged(t *testing.T) {
	for _, hex := range []int{0, 1} {
		h := newHarness(t, setup{cons: 1, hexerei: intp(hex), otherHex: true})
		h.do(action.ActionAim, keys.Venti, nil)
		h.advance(120)
		extra := h.hitsWith("Fully-Charged Aimed Shot (C1)")
		if len(extra) != 2 {
			t.Fatalf("hexerei=%v: expected 2 C1 arrows, got %v", hex, len(extra))
		}
		for _, x := range extra {
			if !near(x.mult, c1AimArrow) {
				t.Errorf("hexerei=%v: C1 aimed arrow mult %v, want %v", hex, x.mult, c1AimArrow)
			}
		}
	}
}

// pressDamageRatio returns the second press E's damage over the first press E's damage; the first
// press applies the C2 RES shred before the second lands. No crits, enemy base RES 0%.
func pressDamageRatio(t *testing.T, hex int) float64 {
	h := newHarness(t, setup{cons: 2, hexerei: intp(hex), otherHex: false})
	h.do(action.ActionSkill, keys.Venti, nil)
	h.advance(7 * 60)
	h.do(action.ActionSkill, keys.Venti, nil)
	h.advance(120)
	e := h.hitsWith("Skyward Sonnett (Press)")
	if len(e) != 2 {
		t.Fatalf("expected 2 press E hits, got %v", len(e))
	}
	return e[1].dmg / e[0].dmg
}

func TestC2Shred(t *testing.T) {
	// RES 0% -> -12%: x(1 + 0.12/2) = 1.06; upgraded -24%: x(1 + 0.24/2) = 1.12
	if r := pressDamageRatio(t, 0); !near(r, 1.06) {
		t.Errorf("C2 shred without the upgrade: ratio %v, want 1.06", r)
	}
	if r := pressDamageRatio(t, 1); !near(r, 1.12) {
		t.Errorf("upgraded C2 shred: ratio %v, want 1.12", r)
	}
}

func TestC2WhereverABreezeBlows(t *testing.T) {
	h := newHarness(t, setup{cons: 2, hexerei: intp(1), otherHex: false})
	h.do(action.ActionSkill, keys.Venti, nil) // E on cooldown (6s)
	h.burst()                                 // resets the E cooldown and grants the effect
	if cd := h.c.Player.ByIndex(h.venti).Cooldown(action.ActionSkill); cd != 0 {
		t.Errorf("burst should reset the E cooldown, remaining %v", cd)
	}
	h.do(action.ActionSkill, keys.Venti, nil) // consumes the effect
	h.advance(7 * 60)
	h.do(action.ActionSkill, keys.Venti, nil) // normal press again
	h.advance(120)
	e := h.hitsWith("Skyward Sonnett (Press)")
	if len(e) != 3 {
		t.Fatalf("expected 3 press E hits, got %v", len(e))
	}
	want := []float64{skillPressMult, breezePress, skillPressMult}
	for i, x := range e {
		if !near(x.mult, want[i]) {
			t.Errorf("press E %v: mult %v, want %v", i, x.mult, want[i])
		}
	}
}

func TestC2HoldDoesNotConsumeBreeze(t *testing.T) {
	h := newHarness(t, setup{cons: 2, hexerei: intp(1), otherHex: false})
	q := h.burst()
	h.do(action.ActionSkill, keys.Venti, map[string]int{"hold": 1})
	h.advance(q + 6*60 - h.c.F)
	// skip the 15s Hold cooldown so a press fits inside the 15s effect
	h.c.Player.ByIndex(h.venti).ResetActionCooldown(action.ActionSkill)
	h.do(action.ActionSkill, keys.Venti, nil)
	h.advance(120)
	hold := h.hitsWith("Skyward Sonnett (Hold)")
	press := h.hitsWith("Skyward Sonnett (Press)")
	if len(hold) != 1 || len(press) != 1 {
		t.Fatalf("expected one hold and one press hit, got %v and %v", len(hold), len(press))
	}
	if !near(press[0].mult, breezePress) {
		t.Errorf("hold E must not consume Wherever a Breeze Blows: press mult %v, want %v", press[0].mult, breezePress)
	}
}

func TestC2NoBreezeWithoutUpgrade(t *testing.T) {
	h := newHarness(t, setup{cons: 2, hexerei: intp(0), otherHex: true})
	h.do(action.ActionSkill, keys.Venti, nil)
	h.burst()
	if cd := h.c.Player.ByIndex(h.venti).Cooldown(action.ActionSkill); cd == 0 {
		t.Errorf("burst must not reset the E cooldown without the upgrade")
	}
}

func TestC4Hexerei(t *testing.T) {
	h := newHarness(t, setup{cons: 4, hexerei: intp(1), otherHex: false})
	venti := h.c.Player.ByIndex(h.venti)
	other := h.c.Player.ByIndex(h.other)
	base := venti.Stat(attributes.AnemoP)
	otherBase := other.Stat(attributes.AnemoP)

	// particles do not trigger the upgraded C4
	h.c.QueueParticle("test", 3, attributes.Anemo, 0)
	h.advance(2)
	if got := venti.Stat(attributes.AnemoP) - base; got != 0 {
		t.Errorf("particle pickup should not grant the upgraded C4, got %v", got)
	}

	h.do(action.ActionSkill, keys.Venti, nil)
	h.advance(1)
	if got := venti.Stat(attributes.AnemoP) - base; !near(got, 0.25) {
		t.Errorf("Venti Anemo DMG Bonus after E: %v, want 0.25", got)
	}
	if got := other.Stat(attributes.AnemoP) - otherBase; got != 0 {
		t.Errorf("off-field party member must not get it, got %v", got)
	}
	h.do(action.ActionSwap, keys.Sucrose, nil)
	h.advance(1)
	if got := other.Stat(attributes.AnemoP) - otherBase; !near(got, 0.25) {
		t.Errorf("active party member Anemo DMG Bonus: %v, want 0.25", got)
	}
	if got := venti.Stat(attributes.AnemoP) - base; !near(got, 0.25) {
		t.Errorf("Venti keeps the bonus off-field: %v", got)
	}
	h.advance(10 * 60)
	if got := other.Stat(attributes.AnemoP) - otherBase; got != 0 {
		t.Errorf("bonus should expire after 10s, got %v", got)
	}
}

func TestC4ParticleTriggerUnchangedWithoutHexerei(t *testing.T) {
	h := newHarness(t, setup{cons: 4, hexerei: intp(0)})
	venti := h.c.Player.ByIndex(h.venti)
	base := venti.Stat(attributes.AnemoP)
	h.do(action.ActionSkill, keys.Venti, nil)
	h.advance(1)
	if got := venti.Stat(attributes.AnemoP) - base; got != 0 {
		t.Errorf("E cast must not grant C4 without the upgrade, got %v", got)
	}
	h.c.QueueParticle("test", 3, attributes.Anemo, 0)
	h.advance(2)
	if got := venti.Stat(attributes.AnemoP) - base; !near(got, 0.25) {
		t.Errorf("particle pickup should grant 25%% Anemo DMG Bonus, got %v", got)
	}
}

func TestC6Hexerei(t *testing.T) {
	cdGain := func(hex int) float64 {
		h := newHarness(t, setup{cons: 6, hexerei: intp(hex), otherHex: true})
		h.do(action.ActionAttack, keys.Venti, nil) // before any Stormeye damage
		h.advance(60)
		h.burst()
		h.advance(200) // Stormeye ticks have hit the target
		h.do(action.ActionAttack, keys.Venti, nil)
		h.advance(60)
		var before, after float64
		for _, x := range h.hits {
			if x.actor != h.venti || x.tag != attacks.AttackTagNormal {
				continue
			}
			if before == 0 {
				before = x.cd
			}
			after = x.cd
		}
		return after - before
	}
	if g := cdGain(1); !near(g, 1) {
		t.Errorf("upgraded C6: CRIT DMG gain vs shredded target %v, want 1", g)
	}
	if g := cdGain(0); g != 0 {
		t.Errorf("C6 without the upgrade must not add CRIT DMG, got %v", g)
	}
}

const (
	absorbDotMult  = 0.3384
	boostedAbsorbD = 0.45684 // 135% of 33.84%
)

// absorbRun casts the burst with Secret Rite and keeps a Pyro aura on the target from `from` frames
// after the cast on, so the Stormeye absorbs Pyro at its first absorption check after that. With
// extend, Venti's Normal Attacks extend the Stormeye twice; with swap, Venti leaves the field.
func absorbRun(t *testing.T, from int, extend, swap bool) (*harness, int, []int) {
	t.Helper()
	h := newHarness(t, setup{hexerei: intp(1), otherHex: true})
	var swirls []int
	h.c.Events.Subscribe(event.OnSwirlPyro, func(args ...any) {
		swirls = append(swirls, h.c.F)
	}, "test-swirl")
	q := h.burst()
	for f := from; f < 1000; f += 10 {
		h.c.Tasks.Add(func() {
			h.c.QueueAttackEvent(&info.AttackEvent{
				Info:    info.AttackInfo{ActorIndex: h.other, Element: attributes.Pyro, Durability: 25},
				Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
			}, 0)
		}, f-(h.c.F-q))
	}
	if extend {
		for range 6 {
			h.do(action.ActionAttack, keys.Venti, nil)
		}
	}
	if swap {
		h.do(action.ActionSwap, keys.Sucrose, nil)
	}
	h.advance(q + 1100 - h.c.F)
	return h, q, swirls
}

func TestStormeyeExtensionWithAbsorption(t *testing.T) {
	for _, tc := range []struct {
		name   string
		from   int
		extend bool
		want   int
	}{
		{"early absorption, no extension", 170, false, 15},
		{"late absorption, no extension", 330, false, 15},
		// each extra Stormeye tick adds one absorbed tick to the end of the absorbed series
		{"early absorption, extended twice", 170, true, 20},
		{"late absorption, extended twice", 330, true, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, q, _ := absorbRun(t, tc.from, tc.extend, false)
			anemo := h.hitsWith("Wind's Grand Ode")
			if want := map[bool]int{false: 20, true: 25}[tc.extend]; len(anemo) != want {
				t.Fatalf("expected %v Stormeye ticks, got %v", want, len(anemo))
			}
			abs := h.hitsWith("Wind's Grand Ode (Absorbed)")
			if len(abs) != tc.want {
				t.Fatalf("expected %v absorbed ticks, got %v", tc.want, len(abs))
			}
			if abs[0].f-q < tc.from {
				t.Errorf("absorption before the aura was applied: first absorbed tick at %v", abs[0].f-q)
			}
			// one series on a single 0.4s grid: never two absorbed ticks in the same interval
			for i := 1; i < len(abs); i++ {
				if d := abs[i].f - abs[i-1].f; d != 24 {
					t.Errorf("absorbed ticks %v and %v are %vf apart, want 24 (at %v, %v)", i-1, i, d, abs[i-1].f-q, abs[i].f-q)
				}
			}
		})
	}
}

func TestStormeyeBoostOnAbsorbedTicks(t *testing.T) {
	t.Run("venti on-field swirls", func(t *testing.T) {
		h, _, swirls := absorbRun(t, 170, false, false)
		if len(swirls) == 0 {
			t.Fatal("expected the Stormeye to swirl the Pyro aura")
		}
		first, last := swirls[0], swirls[len(swirls)-1]
		boosted := 0
		for _, x := range h.hitsWith("Wind's Grand Ode (Absorbed)") {
			switch {
			case near(x.mult, boostedAbsorbD):
				boosted++
				if x.f < first || x.f > last+4*60 {
					t.Errorf("absorbed tick at %v boosted outside 4s of a swirl", x.f)
				}
			case near(x.mult, absorbDotMult):
				if x.f > first && x.f < last+4*60 {
					t.Errorf("absorbed tick at %v within 4s of a swirl is not boosted", x.f)
				}
			default:
				t.Errorf("absorbed tick at %v: mult %v, want %v or %v", x.f, x.mult, absorbDotMult, boostedAbsorbD)
			}
		}
		if boosted == 0 {
			t.Errorf("expected boosted absorbed ticks")
		}
	})

	t.Run("off-field Stormeye swirls do not count", func(t *testing.T) {
		h, _, swirls := absorbRun(t, 170, false, true)
		if len(swirls) == 0 {
			t.Fatal("expected the Stormeye to swirl the Pyro aura")
		}
		abs := h.hitsWith("Wind's Grand Ode (Absorbed)")
		if len(abs) != 15 {
			t.Fatalf("expected 15 absorbed ticks, got %v", len(abs))
		}
		for _, x := range abs {
			if !near(x.mult, absorbDotMult) {
				t.Errorf("absorbed tick at %v boosted by an off-field swirl: mult %v", x.f, x.mult)
			}
		}
	})
}

func TestC2BreezeChanceFromWindsunderArrow(t *testing.T) {
	h := newHarness(t, setup{cons: 2, hexerei: intp(1), otherHex: true})
	c := h.c.Player.ByIndex(h.venti).Character.(*char)
	onEnemy := info.AttackCB{Target: h.trg}
	onPlayer := info.AttackCB{Target: h.c.Combat.Player()}

	const n = 4000
	granted := 0
	for range n {
		c.DeleteStatus(c2BreezeKey)
		cb := c.c2HexArrowCB()
		cb(onPlayer) // only opponents count
		if c.StatusIsActive(c2BreezeKey) {
			t.Fatal("hitting a non-enemy target must not grant Wherever a Breeze Blows")
		}
		cb(onEnemy)
		if c.StatusIsActive(c2BreezeKey) {
			granted++
		}
		// the same (piercing) arrow hitting a second opponent does not roll again
		c.DeleteStatus(c2BreezeKey)
		cb(onEnemy)
		if c.StatusIsActive(c2BreezeKey) {
			t.Fatal("one Windsunder Arrow must roll the 25% chance only once")
		}
	}
	// 25% chance; the binomial SD at n=4000 is 0.0068, so these bounds are more than 4 SD wide
	if rate := float64(granted) / n; rate < 0.22 || rate > 0.28 {
		t.Errorf("Wherever a Breeze Blows granted on %v of arrows, want about 0.25", rate)
	}

	for _, s := range []setup{
		{cons: 2, hexerei: intp(0), otherHex: true},
		{cons: 1, hexerei: intp(1), otherHex: true},
	} {
		h := newHarness(t, s)
		if h.c.Player.ByIndex(h.venti).Character.(*char).c2HexArrowCB() != nil {
			t.Errorf("%+v: no Wherever a Breeze Blows roll expected", s)
		}
	}
}

func TestPhysicalArrowTimingUnchangedUnderSecretRite(t *testing.T) {
	frames := func(hex int) []int {
		h := newHarness(t, setup{hexerei: intp(hex), otherHex: true})
		start := h.do(action.ActionAttack, keys.Venti, nil)
		h.advance(80)
		var out []int
		for _, x := range h.hitsWith("Normal 0") {
			out = append(out, x.f-start)
		}
		return out
	}
	old, rite := frames(0), frames(1)
	if len(old) != 2 || len(rite) != 2 || old[0] != rite[0] || old[1] != rite[1] {
		t.Errorf("Physical N1 arrows outside the Stormeye land at %v with Secret Rite, %v without", rite, old)
	}
}

func TestC4HexereiFollowsActiveCharacter(t *testing.T) {
	h := newHarness(t, setup{cons: 4, hexerei: intp(1), otherHex: false})
	venti := h.c.Player.ByIndex(h.venti)
	other := h.c.Player.ByIndex(h.other)
	base := venti.Stat(attributes.AnemoP)
	otherBase := other.Stat(attributes.AnemoP)

	h.do(action.ActionSkill, keys.Venti, nil)
	h.do(action.ActionSwap, keys.Sucrose, nil)
	h.advance(1)
	if got := other.Stat(attributes.AnemoP) - otherBase; !near(got, 0.25) {
		t.Fatalf("active party member Anemo DMG Bonus: %v, want 0.25", got)
	}
	h.do(action.ActionSwap, keys.Venti, nil)
	h.advance(1)
	if got := other.Stat(attributes.AnemoP) - otherBase; got != 0 {
		t.Errorf("a party member that swapped out keeps the bonus: %v", got)
	}
	if got := venti.Stat(attributes.AnemoP) - base; !near(got, 0.25) {
		t.Errorf("Venti Anemo DMG Bonus: %v, want 0.25", got)
	}
}

func TestC1HexereiTrackingArrowAttack(t *testing.T) {
	h := newHarness(t, setup{cons: 1, hexerei: intp(1), otherHex: true})
	h.burst()
	start := h.do(action.ActionAttack, keys.Venti, nil)
	h.advance(80)
	arrows := h.hitsWith("Windsunder Arrow 0")
	extra := h.hitsWith("Windsunder Arrow 0 (C1)")
	if len(arrows) != 2 || len(extra) != 2 {
		t.Fatalf("expected 2 Windsunder Arrows and 2 tracking arrows, got %v and %v", len(arrows), len(extra))
	}
	for _, x := range extra {
		// released with the first Windsunder Arrow, same travel time, same attack apart from the mult
		if x.f != arrows[0].f || x.ele != attributes.Anemo || x.tag != attacks.AttackTagNormal ||
			x.icd != attacks.ICDTagNormalAttack || x.target != h.trg.Key() {
			t.Errorf("tracking arrow %+v vs Windsunder Arrow %+v (attack started at %v)", x, arrows[0], start)
		}
	}
}

// c4HexBonusFrames returns how many frames the upgraded C4 bonus stays on Venti after a Skyward
// Sonnet cast, with Venti frozen by hitlag for the given number of frames right after the cast.
func c4HexBonusFrames(t *testing.T, frozen int) int {
	t.Helper()
	h := newHarness(t, setup{cons: 4, hexerei: intp(1), otherHex: false})
	venti := h.c.Player.ByIndex(h.venti)
	base := venti.Stat(attributes.AnemoP)
	h.do(action.ActionSkill, keys.Venti, nil)
	h.advance(1)
	if got := venti.Stat(attributes.AnemoP) - base; !near(got, 0.25) {
		t.Fatalf("Venti Anemo DMG Bonus after E: %v, want 0.25", got)
	}
	if frozen > 0 {
		// factor 0: Venti's own time stands still for the whole duration
		venti.ApplyHitlag(0, float64(frozen))
	}
	n := 1
	for near(venti.Stat(attributes.AnemoP)-base, 0.25) {
		if n > 20*60 {
			t.Fatal("upgraded C4 bonus never expired")
		}
		h.advance(1)
		n++
	}
	return n
}

// The upgraded C4's 10s runs on Venti's own timer, so hitlag on Venti lengthens it by the frames he
// was frozen (a modelling choice, see c4Hex).
func TestC4HexereiTimerFollowsVentiHitlag(t *testing.T) {
	plain := c4HexBonusFrames(t, 0)
	const frozen = 30
	if got := c4HexBonusFrames(t, frozen); got != plain+frozen {
		t.Errorf("upgraded C4 bonus lasted %v frames with %v frames of hitlag on Venti, want %v", got, frozen, plain+frozen)
	}
}
