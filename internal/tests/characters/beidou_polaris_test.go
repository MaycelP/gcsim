package characters

import (
	"errors"
	"math"
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Numbers below are taken from the game text:
//   - Tidecaller Lv1: Base DMG 121.6%, +160% per hit taken (max 2), CD 7.5s = 450 frames.
//   - Polaris: 1 stack per 0.8s (48 frames) held; per stack on hit: -4s (240 frames) Skill CD and
//     8 flat Energy; once every 15s; no stack cap is given.
//   - C6 (upgraded) Radiance: Stellar-Conduct: Cryo RES -15% on nearby opponents and +200 EM for the
//     active character while Stormbreaker is active.
//
// The longest hold, 3s (180 frames), is an estimate and so is "3 stacks from a full hold".
const (
	tidecallerBaseLv1  = 1.216
	tidecallerBonusLv1 = 1.6
	tidecallerCD       = 450
	polarisStackFrames = 48
	polarisCDPerStack  = 240
	polarisEnergyStack = 8.0
	stellarConductEM   = 200.0
	profileEM          = 100.0 // testhelper.DefaultProfile; neither Beidou nor Xingqiu gains EM elsewhere
)

type beidouSetup struct {
	cons       int
	revelation int // -1 leaves the param unset
	withAlly   bool
}

func newBeidouCore(t *testing.T, s beidouSetup) (*core.Core, []*enemy.Enemy, int, int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey)
	prof.Base.Cons = s.cons
	prof.Base.Ascension = 6
	if s.revelation >= 0 {
		prof.Params["revelation"] = s.revelation
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	allyIdx := -1
	if s.withAlly {
		allyIdx, err = c.AddChar(testhelper.DefaultProfile(keys.Xingqiu, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding ally: %v", err)
		}
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	return c, trg, idx, allyIdx
}

func execBeidou(t *testing.T, c *core.Core, a action.Action, p map[string]int) int {
	t.Helper()
	for range 2000 {
		err := c.Player.Exec(a, keys.Beidou, p)
		switch {
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		case err == nil:
			return c.F
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
	t.Fatalf("action %v never became ready", a)
	return -1
}

type tidecallerHit struct {
	frame int
	mult  float64
	abil  string
}

func watchTidecaller(c *core.Core) *[]tidecallerHit {
	hits := &[]tidecallerHit{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if strings.HasPrefix(ae.Info.Abil, "Tidecaller") {
			*hits = append(*hits, tidecallerHit{frame: c.F, mult: ae.Info.Mult, abil: ae.Info.Abil})
		}
	}, "beidou-polaris-test")
	return hits
}

type skillResult struct {
	hit      tidecallerHit
	castF    int
	energy   float64 // 2 frames after the hit, before any particle arrives
	cdRemain int     // 2 frames after the hit
}

// castTidecaller empties Beidou's energy, uses Tidecaller with the given params and reports the
// hit, the energy and the Skill CD 2 frames after the hit.
func castTidecaller(t *testing.T, c *core.Core, idx int, p map[string]int) skillResult {
	t.Helper()
	hits := watchTidecaller(c)
	defer c.Events.Unsubscribe(event.OnEnemyDamage, "beidou-polaris-test")
	beidou := c.Player.ByIndex(idx)
	// let particles from an earlier cast land first (they arrive 100 frames after the hit)
	for range 120 {
		advanceCoreFrame(c)
	}
	beidou.Energy = 0
	f0 := execBeidou(t, c, action.ActionSkill, p)
	for range 400 {
		if len(*hits) > 0 {
			break
		}
		advanceCoreFrame(c)
	}
	if len(*hits) != 1 {
		t.Fatalf("expected 1 Tidecaller hit, got %v", len(*hits))
	}
	advanceCoreFrame(c)
	advanceCoreFrame(c)
	return skillResult{
		hit:      (*hits)[0],
		castF:    f0,
		energy:   beidou.Energy,
		cdRemain: beidou.Cooldown(action.ActionSkill),
	}
}

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// With the upgrade off (or unset) a hold adds no DMG Bonus, Energy or CD reduction, and the
// counter param drives the DMG Bonus.
func TestBeidouPolarisOffKeepsOldBehaviour(t *testing.T) {
	for _, rev := range []int{-1, 0} {
		// Tap, no counter: base DMG, full CD.
		c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: rev})
		tap := castTidecaller(t, c, idx, map[string]int{})
		if !approx(tap.hit.mult, tidecallerBaseLv1) {
			t.Errorf("rev=%v tap: mult %v, want %v", rev, tap.hit.mult, tidecallerBaseLv1)
		}
		if tap.hit.abil != "Tidecaller" {
			t.Errorf("rev=%v tap: abil %q", rev, tap.hit.abil)
		}
		if tap.energy != 0 {
			t.Errorf("rev=%v tap: energy %v, want 0", rev, tap.energy)
		}
		// CD 7.5s starts shortly after the cast; 2 frames after the hit it must still be well above
		// 4s, so nothing reduced it.
		if tap.cdRemain <= tidecallerCD-30 || tap.cdRemain >= tidecallerCD {
			t.Errorf("rev=%v tap: cd remaining %v, want just under %v", rev, tap.cdRemain, tidecallerCD)
		}

		// Counter 2 (two hits taken): max DMG Bonus = 121.6% + 2*160%.
		c, _, idx, _ = newBeidouCore(t, beidouSetup{revelation: rev})
		ctr := castTidecaller(t, c, idx, map[string]int{"counter": 2})
		if !approx(ctr.hit.mult, tidecallerBaseLv1+2*tidecallerBonusLv1) {
			t.Errorf("rev=%v counter 2: mult %v, want %v", rev, ctr.hit.mult, tidecallerBaseLv1+2*tidecallerBonusLv1)
		}
		if ctr.hit.frame-ctr.castF != tap.hit.frame-tap.castF {
			t.Errorf("rev=%v counter 2: hit delay %v differs from tap %v", rev, ctr.hit.frame-ctr.castF, tap.hit.frame-tap.castF)
		}
		if ctr.energy != 0 || ctr.cdRemain != tap.cdRemain {
			t.Errorf("rev=%v counter 2: energy %v cd %v, want 0 and %v", rev, ctr.energy, ctr.cdRemain, tap.cdRemain)
		}

		// A 2s hold without the upgrade: no stacks, no Energy, no CD reduction; the swing comes out
		// when the hold ends.
		c, _, idx, _ = newBeidouCore(t, beidouSetup{revelation: rev})
		hold := castTidecaller(t, c, idx, map[string]int{"hold": 120})
		if !approx(hold.hit.mult, tidecallerBaseLv1) {
			t.Errorf("rev=%v hold: mult %v, want %v", rev, hold.hit.mult, tidecallerBaseLv1)
		}
		if hold.energy != 0 || hold.cdRemain != tap.cdRemain {
			t.Errorf("rev=%v hold: energy %v cd %v, want 0 and %v", rev, hold.energy, hold.cdRemain, tap.cdRemain)
		}
		if got := (hold.hit.frame - hold.castF) - (tap.hit.frame - tap.castF); got != 120 {
			t.Errorf("rev=%v hold: swing delayed by %v frames, want 120", rev, got)
		}
	}
}

// Each Polaris stack counts toward the DMG Bonus (max 2) and on hit takes 4s off the Skill CD and
// restores 8 Energy. No cap on the boost is assumed: 3 stacks from the longest hold (estimate).
func TestBeidouPolarisStacks(t *testing.T) {
	c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: 0})
	ref := castTidecaller(t, c, idx, map[string]int{})

	cases := []struct {
		hold    int
		counter int
		dmg     int // stacks counted for the DMG Bonus, max 2
		boost   int // stacks counted for CD and Energy, no cap
	}{
		{hold: polarisStackFrames - 1, dmg: 0, boost: 0},             // 0.78s: no stack yet
		{hold: polarisStackFrames, dmg: 1, boost: 1},                 // 0.8s
		{hold: 2*polarisStackFrames - 1, dmg: 1, boost: 1},           // just under 1.6s
		{hold: 2 * polarisStackFrames, dmg: 2, boost: 2},             // 1.6s
		{hold: 3*polarisStackFrames - 1, dmg: 2, boost: 2},           // just under 2.4s
		{hold: 3 * polarisStackFrames, dmg: 2, boost: 3},             // 2.4s: 3rd stack, DMG Bonus already maxed
		{hold: 180, dmg: 2, boost: 3},                                // 3s: longest hold (estimate)
		{hold: polarisStackFrames, counter: 1, dmg: 2, boost: 2},     // 1 stack held + 1 hit taken
		{hold: 2 * polarisStackFrames, counter: 2, dmg: 2, boost: 4}, // 2 stacks held + 2 hits taken
		{hold: polarisStackFrames - 1, counter: 1, dmg: 1, boost: 1}, // no stack held yet + 1 hit taken
		{hold: polarisStackFrames - 1, counter: 2, dmg: 2, boost: 2}, // no stack held yet + 2 hits taken
		{hold: 180, counter: 2, dmg: 2, boost: 5},                    // full hold + 2 hits taken: the most stacks
		{hold: 180, counter: 5, dmg: 2, boost: 5},                    // hits taken count at most twice
	}
	for _, tc := range cases {
		c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: 1})
		r := castTidecaller(t, c, idx, map[string]int{"hold": tc.hold, "counter": tc.counter})
		wantMult := tidecallerBaseLv1 + tidecallerBonusLv1*float64(tc.dmg)
		if !approx(r.hit.mult, wantMult) {
			t.Errorf("hold %v counter %v: mult %v, want %v", tc.hold, tc.counter, r.hit.mult, wantMult)
		}
		wantEnergy := polarisEnergyStack * float64(tc.boost)
		if !approx(r.energy, wantEnergy) {
			t.Errorf("hold %v counter %v: energy %v, want %v", tc.hold, tc.counter, r.energy, wantEnergy)
		}
		wantCD := max(ref.cdRemain-polarisCDPerStack*tc.boost, 0)
		if r.cdRemain != wantCD {
			t.Errorf("hold %v counter %v: cd remaining %v, want %v", tc.hold, tc.counter, r.cdRemain, wantCD)
		}
	}
}

// The text asks for a hold: a Tap with hits taken gets the DMG Bonus but no Polaris boost.
func TestBeidouPolarisNeedsHold(t *testing.T) {
	c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: 0})
	ref := castTidecaller(t, c, idx, map[string]int{})

	c, _, idx, _ = newBeidouCore(t, beidouSetup{revelation: 1})
	r := castTidecaller(t, c, idx, map[string]int{"counter": 2})
	if !approx(r.hit.mult, tidecallerBaseLv1+2*tidecallerBonusLv1) {
		t.Errorf("mult %v", r.hit.mult)
	}
	if r.energy != 0 || r.cdRemain != ref.cdRemain {
		t.Errorf("tap with counter: energy %v cd %v, want 0 and %v", r.energy, r.cdRemain, ref.cdRemain)
	}
}

// The boost can trigger once every 15s.
func TestBeidouPolarisICD(t *testing.T) {
	c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: 1})
	first := castTidecaller(t, c, idx, map[string]int{"hold": 2 * polarisStackFrames})
	if first.energy != 2*polarisEnergyStack || first.cdRemain != 0 {
		t.Fatalf("first: energy %v cd %v, want 16 and 0", first.energy, first.cdRemain)
	}
	// CD was fully cleared, so cast again right away: still within 15s, no boost.
	second := castTidecaller(t, c, idx, map[string]int{"hold": 2 * polarisStackFrames})
	if second.castF-first.castF >= 15*60 {
		t.Fatalf("second cast came %v frames later, test needs it inside 15s", second.castF-first.castF)
	}
	if second.energy != 0 || second.cdRemain == 0 {
		t.Errorf("second (inside 15s): energy %v cd %v, want 0 and a running CD", second.energy, second.cdRemain)
	}
	// Wait out the 15s from the first trigger, then it works again.
	for c.F-first.hit.frame < 15*60+60 {
		advanceCoreFrame(c)
	}
	third := castTidecaller(t, c, idx, map[string]int{"hold": 2 * polarisStackFrames})
	if third.energy != 2*polarisEnergyStack || third.cdRemain != 0 {
		t.Errorf("third (after 15s): energy %v cd %v, want 16 and 0", third.energy, third.cdRemain)
	}
}

// A hold that ends with no stack gives no boost and does not use up the once-per-15s trigger
// (assumption, see docs issues): a stacked hold right after it still gets the boost.
func TestBeidouPolarisNoStackHoldKeepsTrigger(t *testing.T) {
	c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: 0})
	ref := castTidecaller(t, c, idx, map[string]int{})

	c, _, idx, _ = newBeidouCore(t, beidouSetup{revelation: 1})
	first := castTidecaller(t, c, idx, map[string]int{"hold": polarisStackFrames - 1})
	if first.energy != 0 || first.cdRemain != ref.cdRemain {
		t.Fatalf("first (no stack): energy %v cd %v, want 0 and %v", first.energy, first.cdRemain, ref.cdRemain)
	}
	// the no-stack hold left the full 7.5s CD running: wait it out, which is still inside 15s
	beidou := c.Player.ByIndex(idx)
	for range tidecallerCD {
		if beidou.Cooldown(action.ActionSkill) == 0 {
			break
		}
		advanceCoreFrame(c)
	}
	second := castTidecaller(t, c, idx, map[string]int{"hold": 2 * polarisStackFrames})
	if second.hit.frame-first.hit.frame >= 15*60 {
		t.Fatalf("second hit came %v frames after the first, test needs it inside 15s", second.hit.frame-first.hit.frame)
	}
	if second.energy != 2*polarisEnergyStack || second.cdRemain != 0 {
		t.Errorf("second (2 stacks, inside 15s of a no-stack hold): energy %v cd %v, want 16 and 0", second.energy, second.cdRemain)
	}
}

// A4 needs the max DMG Bonus; Polaris stacks reach it on a 1.6s hold, and the buff starts when
// the swing is unleashed.
func TestBeidouPolarisA4OnRelease(t *testing.T) {
	c, _, idx, _ := newBeidouCore(t, beidouSetup{revelation: 1})
	beidou := c.Player.ByIndex(idx)
	f0 := execBeidou(t, c, action.ActionSkill, map[string]int{"hold": 2 * polarisStackFrames})
	for c.F < f0+2*polarisStackFrames-2 {
		advanceCoreFrame(c)
	}
	if beidou.StatModIsActive("beidou-a4-atkspd") {
		t.Errorf("A4 active before the hold ended")
	}
	for c.F < f0+2*polarisStackFrames+2 {
		advanceCoreFrame(c)
	}
	if !beidou.StatModIsActive("beidou-a4-atkspd") {
		t.Errorf("A4 not active after the release")
	}

	// Without the upgrade the same hold has no stacks, so no A4.
	c, _, idx, _ = newBeidouCore(t, beidouSetup{revelation: 0})
	beidou = c.Player.ByIndex(idx)
	f0 = execBeidou(t, c, action.ActionSkill, map[string]int{"hold": 2 * polarisStackFrames})
	for c.F < f0+2*polarisStackFrames+60 {
		advanceCoreFrame(c)
	}
	if beidou.StatModIsActive("beidou-a4-atkspd") {
		t.Errorf("A4 active without the upgrade and without hits taken")
	}
}

type c6State struct {
	electroShred bool
	cryoShred    bool
	activeEM     float64
	allyEM       float64
}

func burstAndRead(t *testing.T, s beidouSetup, inField bool, after int) c6State {
	t.Helper()
	c, trg, idx, allyIdx := newBeidouCore(t, s)
	beidou := c.Player.ByIndex(idx)
	if inField {
		beidou.AddStatus(reactable.PolestarFieldKey, 60*60, false)
	}
	f0 := execBeidou(t, c, action.ActionBurst, map[string]int{})
	for c.F < f0+after {
		advanceCoreFrame(c)
	}
	st := c6State{
		electroShred: trg[0].ResistModIsActive("beidouc6"),
		cryoShred:    trg[0].ResistModIsActive("beidou-c6-cryo"),
		activeEM:     beidou.Stat(attributes.EM),
	}
	if allyIdx >= 0 {
		st.allyEM = c.Player.ByIndex(allyIdx).Stat(attributes.EM)
	}
	return st
}

func TestBeidouC6StellarConduct(t *testing.T) {
	// 2s into Stormbreaker, Beidou on field, inside a Polestar Field, upgraded C6.
	on := burstAndRead(t, beidouSetup{cons: 6, revelation: 1, withAlly: true}, true, 120)
	if !on.electroShred || !on.cryoShred {
		t.Errorf("upgraded C6 in field: electro %v cryo %v, want both", on.electroShred, on.cryoShred)
	}
	if !approx(on.activeEM, profileEM+stellarConductEM) {
		t.Errorf("upgraded C6 in field: active EM %v, want %v", on.activeEM, profileEM+stellarConductEM)
	}
	if !approx(on.allyEM, profileEM) {
		t.Errorf("upgraded C6 in field: off-field ally EM %v, want %v", on.allyEM, profileEM)
	}

	// Outside a Polestar Field there is no Radiance: only the Electro RES shred.
	out := burstAndRead(t, beidouSetup{cons: 6, revelation: 1}, false, 120)
	if !out.electroShred || out.cryoShred || !approx(out.activeEM, profileEM) {
		t.Errorf("upgraded C6 outside field: %+v", out)
	}

	// Upgrade off (or unset): only the Electro RES shred, even inside a Polestar Field.
	for _, rev := range []int{-1, 0} {
		old := burstAndRead(t, beidouSetup{cons: 6, revelation: rev}, true, 120)
		if !old.electroShred || old.cryoShred || !approx(old.activeEM, profileEM) {
			t.Errorf("rev=%v C6 in field: %+v, want Electro shred only", rev, old)
		}
	}

	// Below C6 the upgrade adds nothing to the burst.
	c5 := burstAndRead(t, beidouSetup{cons: 5, revelation: 1}, true, 120)
	if c5.electroShred || c5.cryoShred || !approx(c5.activeEM, profileEM) {
		t.Errorf("C5 upgraded in field: %+v, want nothing", c5)
	}

	// After Stormbreaker ends (15s) and the shred has lingered out, the EM bonus is gone too.
	end := burstAndRead(t, beidouSetup{cons: 6, revelation: 1}, true, 15*60+28+4*60)
	if end.electroShred || end.cryoShred || !approx(end.activeEM, profileEM) {
		t.Errorf("upgraded C6 after Stormbreaker: %+v, want nothing", end)
	}
}

// The initial cast does not benefit from C6: the EM starts with the first C6 tick, like the RES
// reductions, so the initial hit (frame 28) gets neither.
func TestBeidouC6StellarConductStartsAfterInitialHit(t *testing.T) {
	early := burstAndRead(t, beidouSetup{cons: 6, revelation: 1}, true, 28)
	if early.electroShred || early.cryoShred || !approx(early.activeEM, profileEM) {
		t.Errorf("upgraded C6 at the initial hit: %+v, want nothing yet", early)
	}
	late := burstAndRead(t, beidouSetup{cons: 6, revelation: 1}, true, 35)
	if !late.electroShred || !late.cryoShred || !approx(late.activeEM, profileEM+stellarConductEM) {
		t.Errorf("upgraded C6 after the first tick: %+v, want both shreds and the EM", late)
	}
	// The EM ends with Stormbreaker (15s), while the shreds linger a little longer.
	ended := burstAndRead(t, beidouSetup{cons: 6, revelation: 1}, true, 15*60+10)
	if !approx(ended.activeEM, profileEM) {
		t.Errorf("upgraded C6 just after Stormbreaker: EM %v, want %v", ended.activeEM, profileEM)
	}
}

// The EM goes to whoever is the active character, not to Beidou.
func TestBeidouC6StellarConductActiveCharEM(t *testing.T) {
	c, _, idx, allyIdx := newBeidouCore(t, beidouSetup{cons: 6, revelation: 1, withAlly: true})
	beidou := c.Player.ByIndex(idx)
	beidou.AddStatus(reactable.PolestarFieldKey, 60*60, false)
	f0 := execBeidou(t, c, action.ActionBurst, map[string]int{})
	for c.F < f0+120 {
		advanceCoreFrame(c)
	}
	c.Player.SetActive(allyIdx)
	advanceCoreFrame(c)
	if got := c.Player.ByIndex(allyIdx).Stat(attributes.EM); !approx(got, profileEM+stellarConductEM) {
		t.Errorf("active ally EM %v, want %v", got, profileEM+stellarConductEM)
	}
	if got := beidou.Stat(attributes.EM); !approx(got, profileEM) {
		t.Errorf("off-field Beidou EM %v, want %v", got, profileEM)
	}
}
