package klee

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/fischl"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Expected numbers come from the game text:
//   - Kaboom! Lv1 Charged Attack DMG: 157.36% ATK
//   - Boom-Boom Strike +50% DMG; up to 3 Sparks; Boom Badges 20s, 115%/130%/150%
//   - C1 ATK +60% for 12s; C4 DMG +100% on-field
//   - C6 others +10% Pyro DMG, Klee +50%; 50% keep a Spark, 40% strike on N1 and N2
const (
	textCAMultLv1   = 1.5736
	textSparkDmgP   = 0.5
	textC4OnFieldUp = 1.0
	secretRiteAbil  = "Boom-Boom Strike (Secret Rite)"
	c4Abil          = "Sparkly Explosion (C4)"
)

func init() {
	testhelper.RegisterTestWeapon()
}

type hit struct {
	abil string
	mult float64
	dmgP float64
}

type rig struct {
	t       *testing.T
	c       *core.Core
	k       *char
	partner *character.CharWrapper
	trg     *enemy.Enemy
	hits    []hit
}

// newRig sets up Klee (cons, params) and one other party member that is a Hexerei character when partnerHex.
func newRig(t *testing.T, cons int, params map[string]int, partnerHex bool) *rig {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 12345, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Klee, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	for k, v := range params {
		prof.Params[k] = v
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	// the other party member is Fischl, a Hexerei character unless her upgrade is turned off
	pprof := testhelper.DefaultProfile(keys.Fischl, testhelper.TestWeaponKey)
	if !partnerHex {
		pprof.Params["hexerei"] = 0
	}
	pidx, err := c.AddChar(pprof)
	if err != nil {
		t.Fatal(err)
	}
	partner := c.Player.ByIndex(pidx)
	if partner.IsHexerei != partnerHex {
		t.Fatalf("partner Hexerei: got %v, want %v", partner.IsHexerei, partnerHex)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = trg.Key()

	r := &rig{t: t, c: c, k: c.Player.ByIndex(idx).Character.(*char), partner: partner, trg: trg}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != idx {
			return
		}
		r.hits = append(r.hits, hit{
			abil: atk.Info.Abil,
			mult: atk.Info.Mult,
			dmgP: atk.Snapshot.Stats[attributes.DmgP],
		})
	}, "klee-test-hits")
	return r
}

func (r *rig) advance(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

func (r *rig) advanceTo(f int) {
	r.t.Helper()
	if r.c.F > f {
		r.t.Fatalf("already at frame %v, past %v", r.c.F, f)
	}
	r.advance(f - r.c.F)
}

func (r *rig) exec(a action.Action, k keys.Char, p map[string]int) {
	r.t.Helper()
	if p == nil {
		p = map[string]int{}
	}
	for range 2000 {
		err := r.c.Player.Exec(a, k, p)
		switch {
		case err == nil:
			return
		case errors.Is(err, player.ErrActionNotReady), errors.Is(err, player.ErrPlayerNotReady), errors.Is(err, player.ErrActionNoOp):
			r.advance(1)
		default:
			r.t.Fatalf("exec %v: %v", a, err)
		}
	}
	r.t.Fatalf("exec %v never became ready", a)
}

func (r *rig) burst() {
	r.k.AddEnergy("test", 1000)
	r.exec(action.ActionBurst, keys.Klee, nil)
}

func (r *rig) hitsOf(abil string) []hit {
	var out []hit
	for _, h := range r.hits {
		if h.abil == abil {
			out = append(out, h)
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// --- upgrade off ---

func TestUpgradeOffIsDefault(t *testing.T) {
	r := newRig(t, 6, nil, true)
	if r.k.IsHexerei {
		t.Fatal("Klee must not be a Hexerei character without hexerei=1")
	}
	// only 1 Spark can be held
	r.k.addSpark("test")
	r.k.addSpark("test")
	if got := r.k.sparkCount(); got != 1 {
		t.Errorf("sparks without upgrade: got %v, want 1", got)
	}
}

func TestUpgradeOffSkillAndBurstGrantNoSpark(t *testing.T) {
	r := newRig(t, 0, nil, true)
	r.exec(action.ActionSkill, keys.Klee, map[string]int{"bounce": 0, "mine": 0})
	r.advance(1)
	if got := r.k.sparkCount(); got != 0 {
		t.Errorf("skill use granted a Spark without upgrade: %v", got)
	}
	r2 := newRig(t, 0, nil, true)
	r2.burst()
	r2.advance(1)
	if got := r2.k.sparkCount(); got != 0 {
		t.Errorf("burst use granted a Spark without upgrade: %v", got)
	}
}

func TestUpgradeOffChargeWithSpark(t *testing.T) {
	r := newRig(t, 0, nil, true)
	r.k.addSpark("test")
	if st := r.k.ActionStam(action.ActionCharge, nil); st != 0 {
		t.Errorf("stamina with Spark: got %v, want 0", st)
	}
	r.exec(action.ActionCharge, keys.Klee, nil)
	r.advance(200)
	ca := r.hitsOf("Charge")
	if len(ca) != 1 {
		t.Fatalf("charge hits: got %v, want 1", len(ca))
	}
	if !near(ca[0].mult, textCAMultLv1) || !near(ca[0].dmgP, textSparkDmgP) {
		t.Errorf("charge with Spark: mult %v dmg%% %v, want %v and %v", ca[0].mult, ca[0].dmgP, textCAMultLv1, textSparkDmgP)
	}
	if r.k.sparkCount() != 0 {
		t.Errorf("Spark not consumed")
	}
	if st := r.k.ActionStam(action.ActionCharge, nil); st != 50 {
		t.Errorf("stamina without Spark: got %v, want 50", st)
	}
}

func TestUpgradeOffNormalStringResetsInBurst(t *testing.T) {
	r := newRig(t, 0, nil, true)
	r.burst()
	r.advance(150)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.exec(action.ActionCharge, keys.Klee, nil)
	if r.k.NormalCounter != 0 {
		t.Errorf("normal counter after N1 CA in burst without upgrade: got %v, want 0", r.k.NormalCounter)
	}
}

func TestUpgradeOffConstellations(t *testing.T) {
	r := newRig(t, 6, nil, true)
	// C1 grants no ATK
	r.k.c1Chance = 2
	r.k.c1(0)
	if r.k.StatModIsActive(c1HexereiKey) {
		t.Errorf("C1 ATK bonus without upgrade")
	}
	// C6: Klee gets the same 10% Pyro DMG Bonus as the party (on top of her ascension stat)
	base := r.k.Stat(attributes.PyroP)
	r.burst()
	r.advance(1)
	if got := r.k.Stat(attributes.PyroP) - base; !near(got, 0.1) {
		t.Errorf("Klee C6 Pyro DMG Bonus without upgrade: got %v, want 0.1", got)
	}
	// C4: nothing when the burst ends with Klee on the field
	r.advance(900)
	if n := len(r.hitsOf(c4Abil)); n != 0 {
		t.Errorf("C4 explosion at burst end without upgrade: %v", n)
	}
	if n := len(r.hitsOf(secretRiteAbil)); n != 0 {
		t.Errorf("Secret Rite strikes without upgrade: %v", n)
	}
	if r.k.boomBadgeCount() != 0 {
		t.Errorf("Boom Badges without upgrade")
	}
}

func TestUpgradeOffC2OnlyMines(t *testing.T) {
	r := newRig(t, 2, nil, true)
	r.exec(action.ActionSkill, keys.Klee, map[string]int{"bounce": 3, "mine": 0})
	r.advance(200)
	if r.trg.DefModIsActive("kleec2") {
		t.Errorf("C2 DEF shred from bounces without upgrade")
	}
}

// --- upgrade on ---

func TestSparksUpToThree(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, false)
	if !r.k.IsHexerei {
		t.Fatal("hexerei=1 must make Klee a Hexerei character")
	}
	for range 5 {
		r.k.addSpark("test")
	}
	if got := r.k.sparkCount(); got != 3 {
		t.Errorf("sparks: got %v, want 3", got)
	}
	// Sparks last 30s
	r.advance(30*60 - 10)
	if r.k.sparkCount() != 3 {
		t.Errorf("sparks gone before 30s")
	}
	r.advance(20)
	if r.k.sparkCount() != 0 {
		t.Errorf("sparks still held after 30s: %v", r.k.sparkCount())
	}
}

// Every Spark gain restarts the one 30s timer shared by all Sparks (estimate, see addSpark).
func TestSparkGainRestartsSharedTimer(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, false)
	r.k.addSpark("test")
	r.advance(10 * 60)
	r.k.addSpark("test") // 10s in: both Sparks now run out 30s from here
	// past the first Spark's own 30s
	r.advanceTo(30*60 + 10)
	if got := r.k.sparkCount(); got != 2 {
		t.Errorf("sparks 30s after the first gain, 20s after the second: got %v, want 2", got)
	}
	r.advanceTo(40*60 - 10)
	if got := r.k.sparkCount(); got != 2 {
		t.Errorf("sparks just before 30s after the last gain: got %v, want 2", got)
	}
	// all Sparks go together 30s after the last gain
	r.advanceTo(40*60 + 10)
	if got := r.k.sparkCount(); got != 0 {
		t.Errorf("sparks 30s after the last gain: got %v, want 0", got)
	}
}

func TestSkillAndBurstUseGrantSpark(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, false)
	r.exec(action.ActionSkill, keys.Klee, map[string]int{"bounce": 0, "mine": 0})
	r.advance(1)
	if got := r.k.sparkCount(); got != 1 {
		t.Errorf("sparks after skill use: got %v, want 1", got)
	}
	r.burst()
	r.advance(1)
	if got := r.k.sparkCount(); got != 2 {
		t.Errorf("sparks after skill and burst use: got %v, want 2", got)
	}
}

func TestBoomBadges(t *testing.T) {
	// no Secret Rite without a second Hexerei character
	r := newRig(t, 0, map[string]int{"hexerei": 1}, false)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	if r.k.boomBadgeCount() != 0 {
		t.Errorf("Boom Badge without Secret Rite")
	}

	r = newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	if got := r.k.boomBadgeCount(); got != 1 {
		t.Errorf("badges after two Normal Attacks: got %v, want 1 (one per attack type)", got)
	}
	r.exec(action.ActionSkill, keys.Klee, map[string]int{"bounce": 1, "mine": 0})
	r.advance(120)
	if got := r.k.boomBadgeCount(); got != 2 {
		t.Errorf("badges after Normal Attack and Skill: got %v, want 2", got)
	}
	// each badge runs out 20s after its own last gain
	r.advanceTo(1400)
	if got := r.k.boomBadgeCount(); got != 1 {
		t.Errorf("badges after the Normal Attack badge expired: got %v, want 1", got)
	}
	r.advanceTo(1500)
	if got := r.k.boomBadgeCount(); got != 0 {
		t.Errorf("badges after 20s: got %v, want 0", got)
	}
}

// A repeat hit of the same type refreshes that Boom Badge's 20s timer (estimate, see boomBadgeInit).
func TestBoomBadgeRefreshedByRepeatHit(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	if got := r.k.boomBadgeCount(); got != 1 {
		t.Fatalf("badges after a Normal Attack: got %v, want 1", got)
	}
	firstBy := r.c.F // the first hit landed at or before this frame
	r.advance(600)
	secondFrom := r.c.F // the second hit lands after this frame
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	secondBy := r.c.F
	// 20s after the first hit, but less than 20s after the second
	r.advanceTo(secondFrom + 20*60 - 1)
	if r.c.F <= firstBy+20*60 {
		t.Fatalf("check frame %v is not past the first badge's own 20s (%v)", r.c.F, firstBy+20*60)
	}
	if got := r.k.boomBadgeCount(); got != 1 {
		t.Errorf("badge 20s after the first hit, refreshed by the second: got %v, want 1", got)
	}
	r.advanceTo(secondBy + 20*60 + 1)
	if got := r.k.boomBadgeCount(); got != 0 {
		t.Errorf("badge 20s after the last hit: got %v, want 0", got)
	}
}

func TestBoomBoomStrikeBadgeScaling(t *testing.T) {
	want := []float64{1, 1.15, 1.30, 1.50}
	keysInOrder := []string{boomBadgeNormalKey, boomBadgeSkillKey, boomBadgeBurstKey}
	for n := 0; n <= 3; n++ {
		r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
		for i := 0; i < n; i++ {
			r.k.AddStatus(keysInOrder[i], 20*60, true)
		}
		r.k.addSpark("test")
		r.exec(action.ActionCharge, keys.Klee, nil)
		r.advance(200)
		ca := r.hitsOf("Charge")
		if len(ca) != 1 {
			t.Fatalf("%v badges: charge hits %v", n, len(ca))
		}
		if !near(ca[0].mult, textCAMultLv1*want[n]) || !near(ca[0].dmgP, textSparkDmgP) {
			t.Errorf("%v badges: mult %v dmg%% %v, want %v and %v", n, ca[0].mult, ca[0].dmgP, textCAMultLv1*want[n], textSparkDmgP)
		}
	}
	// badges do nothing without Secret Rite
	r := newRig(t, 0, map[string]int{"hexerei": 1}, false)
	for _, k := range keysInOrder {
		r.k.AddStatus(k, 20*60, true)
	}
	if m := r.k.boomBoomMult(); m != 1 {
		t.Errorf("badge factor without Secret Rite: got %v, want 1", m)
	}
}

func TestSecretRiteThirdNormalAttack(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.burst() // grants 1 Spark
	r.advance(150)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.exec(action.ActionAttack, keys.Klee, nil)
	if n := len(r.hitsOf(secretRiteAbil)); n != 0 {
		t.Errorf("extra strike before the third Normal Attack: %v", n)
	}
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	s := r.hitsOf(secretRiteAbil)
	if len(s) != 1 {
		t.Fatalf("extra strikes from the third Normal Attack: got %v, want 1", len(s))
	}
	f := s[0].mult / textCAMultLv1
	if !near(f, 1) && !near(f, 1.15) && !near(f, 1.30) && !near(f, 1.50) {
		t.Errorf("extra strike mult factor %v is not a Boom-Boom Strike factor", f)
	}
	if !near(s[0].dmgP, textSparkDmgP) {
		t.Errorf("extra strike dmg%%: got %v, want %v", s[0].dmgP, textSparkDmgP)
	}
}

// The extra strike is "equivalent to Boom-Boom Strike": with 1/2/3 Boom Badges it deals
// 115%/130%/150% of its original DMG, on top of the 50% increased DMG.
func TestSecretRiteStrikeBadgeScaling(t *testing.T) {
	want := []float64{1, 1.15, 1.30, 1.50}
	keysInOrder := []string{boomBadgeNormalKey, boomBadgeSkillKey, boomBadgeBurstKey}
	for n := 0; n <= 3; n++ {
		r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
		r.c.Status.Add(burstKey, 600)
		for i := 0; i < n; i++ {
			r.k.AddStatus(keysInOrder[i], 20*60, true)
		}
		r.k.addSpark("test")
		r.k.trySecretRiteStrike(2, 1, 0)
		r.advance(10)
		s := r.hitsOf(secretRiteAbil)
		if len(s) != 1 {
			t.Fatalf("%v badges: extra strikes %v, want 1", n, len(s))
		}
		if !near(s[0].mult, textCAMultLv1*want[n]) || !near(s[0].dmgP, textSparkDmgP) {
			t.Errorf("%v badges: mult %v dmg%% %v, want %v and %v", n, s[0].mult, s[0].dmgP, textCAMultLv1*want[n], textSparkDmgP)
		}
	}
}

// "the third attack in the sequence will consume 1 Spark": each extra strike spends one Spark, and
// there is none once the Sparks are gone.
func TestSecretRiteStrikeSpendsSpark(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.c.Status.Add(burstKey, 600)
	r.k.addSpark("test")
	r.k.addSpark("test")
	for i, want := range []int{1, 0, 0} {
		r.k.trySecretRiteStrike(2, 1, 0)
		r.advance(10)
		if got := r.k.sparkCount(); got != want {
			t.Errorf("sparks after third Normal Attack #%v: got %v, want %v", i+1, got, want)
		}
	}
	if n := len(r.hitsOf(secretRiteAbil)); n != 2 {
		t.Errorf("extra strikes from 2 Sparks over 3 third Normal Attacks: got %v, want 2", n)
	}
}

func TestSecretRiteNeedsBurstAndSpark(t *testing.T) {
	// outside the burst
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.k.addSpark("test")
	for range 3 {
		r.exec(action.ActionAttack, keys.Klee, nil)
	}
	r.advance(100)
	if n := len(r.hitsOf(secretRiteAbil)); n != 0 {
		t.Errorf("extra strike outside the burst: %v", n)
	}
	// without Secret Rite
	r = newRig(t, 0, map[string]int{"hexerei": 1}, false)
	r.burst()
	r.advance(150)
	for range 3 {
		r.exec(action.ActionAttack, keys.Klee, nil)
	}
	r.advance(100)
	if n := len(r.hitsOf(secretRiteAbil)); n != 0 {
		t.Errorf("extra strike without a second Hexerei character: %v", n)
	}
	// without a Spark
	r = newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.c.Status.Add(burstKey, 600)
	r.k.sparks = 0
	r.k.DeleteStatus(a1SparkKey)
	r.k.trySecretRiteStrike(2, 1, 0)
	r.advance(10)
	if n := len(r.hitsOf(secretRiteAbil)); n != 0 {
		t.Errorf("extra strike without a Spark: %v", n)
	}
}

func TestSecretRiteNormalStringKept(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.burst()
	r.advance(150)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.exec(action.ActionCharge, keys.Klee, nil)
	if r.k.NormalCounter != 1 {
		t.Errorf("normal counter after N1 CA in burst: got %v, want 1", r.k.NormalCounter)
	}
	// resets once the burst is over
	r.advance(900)
	r.exec(action.ActionCharge, keys.Klee, nil)
	if r.k.NormalCounter != 0 {
		t.Errorf("normal counter after the burst: got %v, want 0", r.k.NormalCounter)
	}
}

// The kept sequence resets by itself when the burst runs out, before any other action is used.
func TestSecretRiteStringResetsWhenBurstRunsOut(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.burst()
	r.advance(150)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.exec(action.ActionAttack, keys.Klee, nil)
	if r.k.NormalCounter != 2 {
		t.Fatalf("normal counter after N1 N2 in burst: got %v, want 2", r.k.NormalCounter)
	}
	if r.c.Status.Duration(burstKey) <= 0 {
		t.Fatalf("burst already over after N1 N2")
	}
	// no action from here on: only the burst running out can reset the sequence
	r.advance(900)
	if r.c.Status.Duration(burstKey) > 0 {
		t.Fatalf("burst still active")
	}
	if r.k.NormalCounter != 0 {
		t.Errorf("normal counter after the burst ran out: got %v, want 0", r.k.NormalCounter)
	}
	r.hits = nil
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	if n := len(r.hitsOf("Normal 0")); n != 1 {
		t.Errorf("first Normal Attack after the burst is not the first of the sequence: hits %+v", r.hits)
	}
}

// the sequence kept during the burst starts at the cast
func TestSecretRiteStringStartsAtBurstCast(t *testing.T) {
	r := newRig(t, 0, map[string]int{"hexerei": 1}, true)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.exec(action.ActionAttack, keys.Klee, nil)
	if r.k.NormalCounter != 2 {
		t.Fatalf("normal counter after N1 N2: got %v, want 2", r.k.NormalCounter)
	}
	r.burst() // grants 1 Spark
	if r.k.NormalCounter != 0 {
		t.Errorf("normal counter right after the burst cast: got %v, want 0", r.k.NormalCounter)
	}
	if r.k.sparkCount() < 1 {
		t.Fatalf("no Spark after the burst cast")
	}
	r.advance(150)
	r.exec(action.ActionAttack, keys.Klee, nil)
	r.advance(100)
	if n := len(r.hitsOf(secretRiteAbil)); n != 0 {
		t.Errorf("extra strike from the first Normal Attack after the cast: %v", n)
	}
	if r.k.NormalCounter != 1 {
		t.Errorf("normal counter after N1 in burst: got %v, want 1", r.k.NormalCounter)
	}
}

func TestC1Hexerei(t *testing.T) {
	r := newRig(t, 1, map[string]int{"hexerei": 1}, false)
	before := r.k.Stat(attributes.ATKP)
	r.k.c1Chance = 2 // force the proc
	r.k.c1(0)
	if got := r.k.Stat(attributes.ATKP) - before; !near(got, 0.6) {
		t.Errorf("C1 ATK bonus: got %v, want 0.6", got)
	}
	r.advance(12*60 - 10)
	if !r.k.StatModIsActive(c1HexereiKey) {
		t.Errorf("C1 ATK bonus gone before 12s")
	}
	r.advance(20)
	if r.k.StatModIsActive(c1HexereiKey) {
		t.Errorf("C1 ATK bonus still active after 12s")
	}
}

func TestC2HexereiSkillHits(t *testing.T) {
	r := newRig(t, 2, map[string]int{"hexerei": 1}, false)
	r.exec(action.ActionSkill, keys.Klee, map[string]int{"bounce": 1, "mine": 0})
	r.advance(120)
	if !r.trg.DefModIsActive("kleec2") {
		t.Errorf("upgraded C2: skill bounce hit did not decrease DEF")
	}
}

func TestC4Hexerei(t *testing.T) {
	// burst ends with Klee on the field: explosion with +100% DMG
	r := newRig(t, 4, map[string]int{"hexerei": 1}, false)
	r.burst()
	r.advance(900)
	e := r.hitsOf(c4Abil)
	if len(e) != 1 {
		t.Fatalf("C4 explosions at burst end: got %v, want 1", len(e))
	}
	if !near(e[0].mult, 5.55) || !near(e[0].dmgP, textC4OnFieldUp) {
		t.Errorf("C4 on-field explosion: mult %v dmg%% %v, want 5.55 and %v", e[0].mult, e[0].dmgP, textC4OnFieldUp)
	}

	// leaving the field during the burst: one explosion, no on-field bonus
	r = newRig(t, 4, map[string]int{"hexerei": 1}, false)
	r.burst()
	r.advance(200)
	r.exec(action.ActionSwap, keys.Fischl, nil)
	r.advance(900)
	e = r.hitsOf(c4Abil)
	if len(e) != 1 {
		t.Fatalf("C4 explosions after leaving the field: got %v, want 1", len(e))
	}
	if !near(e[0].dmgP, 0) {
		t.Errorf("C4 off-field explosion dmg%%: got %v, want 0", e[0].dmgP)
	}
}

func TestC6HexereiPyro(t *testing.T) {
	r := newRig(t, 6, map[string]int{"hexerei": 1}, false)
	// Klee's ascension stat is Pyro DMG Bonus, so compare against the value before the burst
	base := r.k.Stat(attributes.PyroP)
	pbase := r.partner.Stat(attributes.PyroP)
	r.burst()
	r.advance(1)
	if got := r.k.Stat(attributes.PyroP) - base; !near(got, 0.5) {
		t.Errorf("Klee C6 Pyro DMG Bonus: got %v, want 0.5", got)
	}
	if got := r.partner.Stat(attributes.PyroP) - pbase; !near(got, 0.1) {
		t.Errorf("party C6 Pyro DMG Bonus: got %v, want 0.1", got)
	}
	r.advance(25*60 + 10)
	if got := r.k.Stat(attributes.PyroP) - base; !near(got, 0) {
		t.Errorf("Klee C6 Pyro DMG Bonus after 25s: got %v, want 0", got)
	}
}

func TestC6HexereiSparkKept(t *testing.T) {
	const n = 4000
	r := newRig(t, 6, map[string]int{"hexerei": 1}, true)
	kept := 0
	for range n {
		r.k.addSpark("test")
		before := r.k.sparkCount()
		r.k.consumeSpark()
		if r.k.sparkCount() == before {
			kept++
		}
	}
	if f := float64(kept) / n; f < 0.45 || f > 0.55 {
		t.Errorf("share of Sparks not consumed: got %v, want about 0.5", f)
	}
	// needs Secret Rite
	r = newRig(t, 6, map[string]int{"hexerei": 1}, false)
	for range 100 {
		r.k.addSpark("test")
		before := r.k.sparkCount()
		r.k.consumeSpark()
		if r.k.sparkCount() == before {
			t.Fatal("Spark kept without Secret Rite")
		}
	}
}

func TestC6HexereiFirstAndSecondHitChance(t *testing.T) {
	const n = 2000
	count := func(cons, normal int) int {
		r := newRig(t, cons, map[string]int{"hexerei": 1}, true)
		r.c.Status.Add(burstKey, 100000)
		for range n {
			r.k.addSpark("test")
			r.k.trySecretRiteStrike(normal, 1, 0)
			r.advance(2)
		}
		r.advance(10)
		return len(r.hitsOf(secretRiteAbil))
	}
	for _, normal := range []int{0, 1} {
		if got := count(6, normal); got < 720 || got > 880 {
			t.Errorf("C6 extra strikes on N%v: got %v of %v, want about 40%%", normal+1, got, n)
		}
		if got := count(5, normal); got != 0 {
			t.Errorf("extra strikes on N%v below C6: got %v, want 0", normal+1, got)
		}
	}
	if got := count(0, 2); got != n {
		t.Errorf("extra strikes on N3: got %v, want %v", got, n)
	}
}
