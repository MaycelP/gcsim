package valeriy

// Expected values are typed from the game's talent text and tables, not read
// back from the code under test.

import (
	"math"
	"sync"
	"testing"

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
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

var registerOnce sync.Once

type rig struct {
	c       *core.Core
	v       *char
	partner int
	enemies []*enemy.Enemy
	shells  []int
	dmg     map[string][]float64
}

// newRigN: Valeriy (talents 10/10/10) and an active test partner, n enemies.
func newRigN(t *testing.T, cons, n int, seed int64) *rig {
	t.Helper()
	registerOnce.Do(func() {
		testhelper.RegisterTestCharacter()
		testhelper.RegisterTestWeapon()
	})
	c, err := core.New(core.Opt{Seed: seed})
	if err != nil {
		t.Fatal(err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	r := &rig{c: c, dmg: map[string][]float64{}}
	for i := range n {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    info.Coord{X: float64(i), Y: 2, R: 1},
		})
		c.Combat.AddEnemy(e)
		r.enemies = append(r.enemies, e)
	}
	prof := testhelper.DefaultProfile(keys.Valeriy, keys.DullBlade)
	prof.Weapon.Refine = 1
	prof.Base.Cons = cons
	prof.Talents = info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}
	vi, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	pi, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(pi)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = r.enemies[0].Key()
	r.v = c.Player.ByIndex(vi).Character.(*char)
	r.partner = pi
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Abil == "Thunderburst Shell" {
			r.shells = append(r.shells, c.F)
		}
		r.dmg[atk.Info.Abil] = append(r.dmg[atk.Info.Abil], atk.Info.Mult)
	}, "valeriy-test-dmg")
	return r
}

func newRig(t *testing.T, cons int) *rig {
	t.Helper()
	return newRigN(t, cons, 3, 1)
}

func (r *rig) tick(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

// hit emits one OnEnemyHit per target for a crafted attack and returns it.
func (r *rig) hit(actor int, tag attacks.AttackTag, ele attributes.Element, targets int) *info.AttackEvent {
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, Abil: "test", AttackTag: tag, Element: ele}}
	for i := range targets {
		r.c.Events.Emit(event.OnEnemyHit, r.enemies[i], atk)
	}
	return atk
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-5*max(1, math.Abs(b)) }

// Talent rows at Lv1 and Lv10, from the talent tables.
func TestTalentRows(t *testing.T) {
	rows := []struct {
		name string
		tab  []float64
		want [2]float64
	}{
		{"N1", attack[0], [2]float64{0.324839, 0.642124}},
		{"N2", attack[1], [2]float64{0.29326, 0.5797}},
		{"N3", attack[2], [2]float64{0.454175, 0.897787}},
		{"CA", charge, [2]float64{1.00276, 1.9822}},
		{"Mortar", mortar, [2]float64{2.292, 4.1256}},
		{"OD Electro", odElectro, [2]float64{0.2432, 0.43776}},
		{"OD Stellar-Conduct", odSC, [2]float64{0.7296, 1.31328}},
		{"Plunge", collision, [2]float64{0.639324, 1.26378}},
		{"Low Plunge", lowPlunge, [2]float64{1.27838, 2.52703}},
		{"High Plunge", highPlunge, [2]float64{1.59676, 3.15639}},
		{"Skill", skill, [2]float64{1.66, 2.988}},
		{"Shield %ATK", shieldPct, [2]float64{2.08896, 3.76013}},
		{"Shield flat", shieldFlat, [2]float64{1309.64, 2881.42}},
		{"Burst", burst, [2]float64{1.3512, 2.43216}},
		{"Shell", shell, [2]float64{0.3152, 0.56736}},
	}
	for _, r := range rows {
		for i, lvl := range []int{0, 9} {
			// the table gives 6 significant digits
			if math.Abs(r.tab[lvl]-r.want[i]) > 5e-6*r.want[i] {
				t.Errorf("%v at Lv%d = %v, want %v", r.name, lvl+1, r.tab[lvl], r.want[i])
			}
		}
	}
}

// The Mortar needs 40 points, consumes all of them at the hit (including any
// gained since the press), and gives 15 stacks for 18s; a new Mortar refreshes them.
func TestMortarAndStacks(t *testing.T) {
	r := newRig(t, 0)
	r.v.momentum = 39
	if r.v.mortarReady() {
		t.Fatal("Mortar ready at 39 points")
	}
	r.v.momentum = 70
	ai, err := r.v.ChargeAttack(nil)
	if err != nil {
		t.Fatal(err)
	}
	if ai.CanQueueAfter != mortarState+mortarHoldLag || ai.AnimationLength != mortarState+mortarHoldLag {
		t.Fatalf("Mortar cancels %d / %d, want %d", ai.CanQueueAfter, ai.AnimationLength, mortarState+mortarHoldLag)
	}
	r.tick(mortarHit + mortarHoldLag - 1)
	if r.v.momentum != 70 {
		t.Fatalf("momentum %v before the hit, want 70", r.v.momentum)
	}
	r.v.momentum += 5
	r.tick(1)
	if r.v.momentum != 0 || r.v.odSpent != 75 {
		t.Fatalf("after the hit momentum %v spent %v, want 0 and 75", r.v.momentum, r.v.odSpent)
	}
	r.tick(mortarBuffLag)
	if r.v.odLive() != 15 {
		t.Fatalf("%d stacks after the Mortar, want 15", r.v.odLive())
	}
	if left := r.v.odExpiry - r.c.F; left != 18*60 {
		t.Fatalf("stacks last %d f, want %d", left, 18*60)
	}
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 3)
	r.v.grantDirective()
	if r.v.odLive() != 15 {
		t.Fatalf("%d stacks after a second Mortar, want 15", r.v.odLive())
	}
	r.tick(18*60 - 1)
	if r.v.odLive() != 15 {
		t.Fatal("stacks gone before 18s")
	}
	r.tick(1)
	if r.v.odLive() != 0 {
		t.Fatal("stacks still live after 18s")
	}
}

// Offensive Directive: out of Radiance, Electro Normal/Charged/Plunging/Skill/Burst
// hits by the active character; in Radiance, Electro Stellar-Conduct hits; one
// stack per enemy hit; Valeriy's ATK x (talent + A4 per point consumed).
func TestOffensiveDirective(t *testing.T) {
	r := newRig(t, 0)
	r.v.odSpent = 100
	r.v.grantDirective()
	atk := r.v.TotalAtk()

	// out of Radiance: 43.776% + 0.3% x 100 points
	a := r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	if r.v.odLive() != 14 || !near(a.Info.FlatDmg, atk*(0.43776+0.3)) {
		t.Fatalf("Electro NA: stacks %d flat %v, want 14 and %v", r.v.odLive(), a.Info.FlatDmg, atk*(0.43776+0.3))
	}
	r.hit(r.partner, attacks.AttackTagPlunge, attributes.Electro, 1)
	if r.v.odLive() != 13 {
		t.Fatalf("an Electro plunge left %d stacks, want 13", r.v.odLive())
	}
	r.hit(r.partner, attacks.AttackTagElementalArt, attributes.Electro, 3)
	if r.v.odLive() != 10 {
		t.Fatalf("a 3-target hit left %d stacks, want 10", r.v.odLive())
	}
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Cryo, 1)
	r.hit(r.v.Index(), attacks.AttackTagNormal, attributes.Electro, 1) // Valeriy off-field
	r.hit(r.partner, attacks.AttackTagWeaponSkill, attributes.Electro, 1)
	r.hit(r.partner, attacks.AttackTagDirectStellarConduct, attributes.Electro, 1)
	if r.v.odLive() != 10 {
		t.Fatalf("a non-qualifying hit spent a stack (%d left), want 10", r.v.odLive())
	}
	r.c.Player.SetActive(r.v.Index())
	r.hit(r.v.Index(), attacks.AttackTagExtra, attributes.Electro, 1)
	if r.v.odLive() != 9 {
		t.Fatalf("Valeriy's own Electro hit left %d stacks, want 9", r.v.odLive())
	}
	r.c.Player.SetActive(r.partner)

	// in Radiance: 131.328% + 0.9% x 100 points, Stellar-Conduct hits only
	r.v.AddStatus(reactable.PolestarFieldKey, 600, false)
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	r.hit(r.partner, attacks.AttackTagDirectStellarConduct, attributes.Cryo, 1)
	if r.v.odLive() != 9 {
		t.Fatalf("in Radiance a plain NA or a Cryo Stellar-Conduct hit spent a stack (%d left), want 9", r.v.odLive())
	}
	a = r.hit(r.partner, attacks.AttackTagDirectStellarConduct, attributes.Electro, 1)
	if r.v.odLive() != 8 || !near(a.Info.FlatDmg, atk*(1.31328+0.9)) {
		t.Fatalf("Stellar-Conduct hit: stacks %d flat %v, want 8 and %v", r.v.odLive(), a.Info.FlatDmg, atk*(1.31328+0.9))
	}
}

// Without A4 the bonus is the talent value alone.
func TestDirectiveWithoutA4(t *testing.T) {
	r := newRig(t, 0)
	r.v.Base.Ascension = 3
	r.v.odSpent = 100
	r.v.grantDirective()
	a := r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	if !near(a.Info.FlatDmg, r.v.TotalAtk()*0.43776) {
		t.Fatalf("flat %v, want %v", a.Info.FlatDmg, r.v.TotalAtk()*0.43776)
	}
}

// Shield: 376.0128% ATK + 2881 at Lv10, 250% absorption against Electro, on the active character.
func TestShield(t *testing.T) {
	r := newRig(t, 0)
	r.v.genShield()
	s := r.c.Player.Shields.Get(shield.ValeriySkill)
	if s == nil {
		t.Fatal("no shield")
	}
	want := 3.76013*r.v.TotalAtk() + 2881.42
	if !near(s.CurrentHP(), want) {
		t.Fatalf("shield HP %v, want %v", s.CurrentHP(), want)
	}
	if got := s.ShieldStrength(attributes.Electro, 0); !near(got, 2.5*want) {
		t.Fatalf("Electro absorption %v, want 2.5 x HP", got)
	}
	if s.ShieldTarget() != -1 {
		t.Fatalf("shield target %d, want -1", s.ShieldTarget())
	}
}

// Skill: hit, shield and 40 points at 12f, the 10s cooldown from the hit, the
// Normal-to-Mortar window from 15f for 0.8s.
func TestSkill(t *testing.T) {
	r := newRig(t, 0)
	ai, err := r.v.Skill(nil)
	if err != nil {
		t.Fatal(err)
	}
	if ai.CanQueueAfter != 15 || ai.Frames(action.ActionBurst) != 15 || ai.Frames(action.ActionSwap) != 15 {
		t.Fatalf("skill cancels %d / %d / %d, want 15", ai.CanQueueAfter, ai.Frames(action.ActionBurst), ai.Frames(action.ActionSwap))
	}
	r.tick(11)
	if r.v.momentum != 0 {
		t.Fatalf("momentum %v before the hit", r.v.momentum)
	}
	r.tick(1)
	if r.v.momentum != 40 || r.c.Player.Shields.Get(shield.ValeriySkill) == nil {
		t.Fatalf("at the hit: momentum %v, shield %v", r.v.momentum, r.c.Player.Shields.Get(shield.ValeriySkill))
	}
	if cd := r.v.Cooldown(action.ActionSkill); cd != 600 {
		t.Fatalf("skill cooldown at the hit %d, want 600", cd)
	}
	r.tick(3)
	if r.v.naMortarUntil != r.c.F+48 {
		t.Fatalf("window ends in %d f, want 48", r.v.naMortarUntil-r.c.F)
	}
}

// C1 Energy: 6, plus 1.5 per 10 points consumed beyond 40, up to 15; once per 15s.
func TestC1Energy(t *testing.T) {
	for spent, want := range map[float64]float64{40: 6, 45: 6.75, 70: 10.5, 100: 15, 130: 15} {
		r := newRig(t, 1)
		r.v.Energy = 0
		r.v.c1Energy(spent)
		if !near(r.v.Energy, want) {
			t.Errorf("C1 energy at %v spent = %v, want %v", spent, r.v.Energy, want)
		}
		r.v.c1Energy(spent)
		if !near(r.v.Energy, want) {
			t.Errorf("C1 energy inside the cooldown at %v spent = %v, want %v", spent, r.v.Energy, want)
		}
	}
}

// C1 first Skill +150%, C4 limit +30 and +30% gains, C2 EM and shield overflow up to 20 points.
func TestCons(t *testing.T) {
	r := newRig(t, 1)
	r.v.Skill(nil)
	r.tick(skillHitmark)
	if r.v.momentum != 100 {
		t.Fatalf("first Skill at C1 gave %v, want 100", r.v.momentum)
	}
	r.v.momentum = 0
	r.tick(skillCD)
	r.v.Skill(nil)
	r.tick(skillHitmark)
	if r.v.momentum != 40 {
		t.Fatalf("second Skill at C1 gave %v, want 40", r.v.momentum)
	}

	r = newRig(t, 4)
	r.v.addMomentum(10)
	if !near(r.v.momentum, 13) {
		t.Fatalf("C4 gain of 10 gave %v, want 13", r.v.momentum)
	}
	r.v.addMomentum(200)
	if r.v.momentum != 130 {
		t.Fatalf("C4 limit %v, want 130", r.v.momentum)
	}

	r = newRig(t, 2)
	em := r.v.Stat(attributes.EM)
	r.v.momentum = 90
	r.v.Skill(nil)
	if got := r.v.Stat(attributes.EM) - em; got != 100 {
		t.Fatalf("C2 EM = %v, want 100", got)
	}
	r.tick(skillHitmark) // 90 + 40: 30 over the limit, 20 count
	s := r.c.Player.Shields.Get(shield.ValeriySkill)
	want := 3.76013*r.v.TotalAtk() + 2881.42 + 20*0.08*r.v.TotalAtk()
	if !near(s.CurrentHP(), want) {
		t.Fatalf("C2 shield %v, want %v", s.CurrentHP(), want)
	}
	r.v.addMomentum(5)
	if !near(s.CurrentHP(), want) {
		t.Fatalf("C2 shield past 20 points %v, want %v", s.CurrentHP(), want)
	}
}

// Burst: hit at 49f, cancels at 60f; A1 while the shells fall: +5 per Electro
// hit by another active member, up to 80 (104 at C4).
func TestBurstAndA1(t *testing.T) {
	r := newRig(t, 0)
	ai, err := r.v.Burst(nil)
	if err != nil {
		t.Fatal(err)
	}
	if ai.CanQueueAfter != 60 || ai.Frames(action.ActionSkill) != 60 {
		t.Fatalf("burst cancels %d / %d, want 60", ai.CanQueueAfter, ai.Frames(action.ActionSkill))
	}
	r.tick(burstHitmark + funnelAfterHit + funnelDelay - 1)
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	if r.v.momentum != 0 {
		t.Fatalf("A1 before the shells gave %v", r.v.momentum)
	}
	r.tick(1)
	for range 30 {
		r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
		r.tick(1)
	}
	if r.v.momentum != 80 {
		t.Fatalf("A1 gave %v from 30 hits, want the limit 80", r.v.momentum)
	}

	r = newRig(t, 0)
	r.v.Burst(nil)
	r.tick(burstHitmark + funnelAfterHit + funnelDelay)
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 3)
	if r.v.momentum != 15 {
		t.Fatalf("a 3-target hit gave %v, want 15", r.v.momentum)
	}
	r.hit(r.v.Index(), attacks.AttackTagNormal, attributes.Electro, 1)
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Cryo, 1)
	if r.v.momentum != 15 {
		t.Fatalf("Valeriy's own or a Cryo hit gave A1: %v", r.v.momentum)
	}

	r = newRig(t, 4)
	r.v.Burst(nil)
	r.tick(burstHitmark + funnelAfterHit + funnelDelay)
	for range 30 {
		r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	}
	if !near(r.v.momentum, 104) {
		t.Fatalf("A1 at C4 gave %v, want 104", r.v.momentum)
	}
	r.v.momentum = 0
	r.v.a1Gained = 0
	r.tick(handlerLife)
	r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	if r.v.momentum != 0 {
		t.Fatal("A1 counted a hit after the shells ended")
	}
}

// Shells: 7 volleys of 3 strikes; on a single target about 2 per volley.
func TestShells(t *testing.T) {
	hits, bursts := 0, 0
	for seed := int64(1); seed <= 40; seed++ {
		r := newRigN(t, 0, 1, seed)
		r.v.Burst(nil)
		first := burstHitmark + funnelAfterHit + funnelDelay + strikeLag
		r.tick(first - 1)
		if len(r.shells) != 0 {
			t.Fatalf("seed %d: a shell before %d f", seed, first)
		}
		r.tick(1)
		if len(r.shells) != 1 {
			t.Fatalf("seed %d: no shell at %d f", seed, first)
		}
		r.tick(900)
		if last := r.shells[len(r.shells)-1]; last > first+6*volleyEvery+80 {
			t.Fatalf("seed %d: a shell at +%d f, after the 7th volley", seed, last-first)
		}
		hits += len(r.shells)
		bursts++
	}
	mean := float64(hits) / float64(bursts)
	if mean < 12 || mean > 19 {
		t.Fatalf("%.1f shell hits per Burst on one target, want 12-19", mean)
	}

	// a new Burst removes the old funnel
	r := newRigN(t, 0, 1, 1)
	r.v.Burst(nil)
	r.tick(burstHitmark + funnelAfterHit + funnelDelay + 1)
	r.v.funnelGen++
	r.tick(500)
	if len(r.shells) > 1 {
		t.Fatalf("%d strikes after the funnel was removed", len(r.shells))
	}
}

// Shells: 2s ICD reset, element on every second hit.
func TestShellICD(t *testing.T) {
	if attacks.ICDGroupResetTimer[attacks.ICDGroupValeriyBurst] != 120 {
		t.Fatalf("shell ICD reset %d, want 120", attacks.ICDGroupResetTimer[attacks.ICDGroupValeriyBurst])
	}
	seq := attacks.ICDGroupEleApplicationSequence[attacks.ICDGroupValeriyBurst]
	if len(seq) != 2 || seq[0] != 1 || seq[1] != 0 {
		t.Fatalf("shell gauge sequence %v, want [1 0]", seq)
	}
}

// C6: marked enemies give +10% CRIT Rate to Electro hits and +40% CRIT DMG to
// Electro Stellar-Conduct hits, for 7s; the Mortar and shells deal double.
func TestC6(t *testing.T) {
	r := newRig(t, 6)
	r.enemies[0].AddStatus(c6MarkKey, c6MarkDur, true)
	e := r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	s := r.hit(r.partner, attacks.AttackTagDirectStellarConduct, attributes.Electro, 1)
	cry := r.hit(r.partner, attacks.AttackTagNormal, attributes.Cryo, 1)
	if !near(e.Snapshot.Stats[attributes.CR], 0.1) || e.Snapshot.Stats[attributes.CD] != 0 {
		t.Errorf("Electro NA CR %v CD %v, want 0.1 and 0", e.Snapshot.Stats[attributes.CR], e.Snapshot.Stats[attributes.CD])
	}
	if !near(s.Snapshot.Stats[attributes.CD], 0.4) {
		t.Errorf("Stellar-Conduct hit CD %v, want 0.4", s.Snapshot.Stats[attributes.CD])
	}
	if cry.Snapshot.Stats[attributes.CR] != 0 {
		t.Error("a Cryo hit got the C6 CRIT Rate")
	}
	r.tick(7*60 + 1)
	late := r.hit(r.partner, attacks.AttackTagNormal, attributes.Electro, 1)
	if late.Snapshot.Stats[attributes.CR] != 0 {
		t.Error("C6 CRIT Rate after 7s")
	}

	// C3 raises the Normal Attack talent to Lv13: 487.05%, doubled by C6
	r = newRigN(t, 6, 1, 1)
	r.v.momentum = 40
	r.v.ChargeAttack(nil)
	r.tick(mortarHit + mortarHoldLag + 1)
	got := r.dmg["Direct-Fire Mortar: Point-Blank Bombardment"]
	if len(got) != 1 || !near(got[0], 2*4.8705) {
		t.Fatalf("C6 Mortar mult %v, want %v", got, 2*4.8705)
	}
}

// A Normal Attack within 0.8s after the Skill, with 40 points and 18 Stamina,
// becomes the Mortar and spends the Charged Attack's 20 Stamina; with fewer
// points it stays a Normal Attack, spends none, and the window stays open.
func TestNormalToMortar(t *testing.T) {
	r := newRig(t, 0)
	r.c.Player.Stam = 240
	r.c.Player.SetActive(r.v.Index())
	r.v.Skill(nil)
	r.tick(skillCancels)
	ai, err := r.v.Attack(nil)
	if err != nil {
		t.Fatal(err)
	}
	if ai.AnimationLength != mortarState || r.v.naMortarUntil != 0 {
		t.Fatalf("Normal in the window: length %d, window %d, want %d and closed", ai.AnimationLength, r.v.naMortarUntil, mortarState)
	}
	if r.c.Player.Stam != 220 {
		t.Fatalf("stamina after the converted Normal %v, want 220", r.c.Player.Stam)
	}
	r.tick(mortarHit)
	if r.v.momentum != 0 || r.v.odSpent != 40 {
		t.Fatalf("after the hit momentum %v spent %v, want 0 and 40", r.v.momentum, r.v.odSpent)
	}

	r = newRig(t, 0)
	r.c.Player.Stam = 240
	r.c.Player.SetActive(r.v.Index())
	r.v.openNAMortar()
	r.v.momentum = 30
	until := r.v.naMortarUntil
	ai, _ = r.v.Attack(nil)
	if ai.AnimationLength == mortarState || r.v.naMortarUntil != until {
		t.Fatal("with 30 points the Normal Attack changed or the window closed")
	}
	if r.c.Player.Stam != 240 {
		t.Fatalf("a plain Normal Attack spent stamina: %v left, want 240", r.c.Player.Stam)
	}
	r.v.momentum = 40
	r.c.Player.Stam = 17
	ai, _ = r.v.Attack(nil)
	if ai.AnimationLength == mortarState {
		t.Fatal("a Mortar with 17 Stamina")
	}
	r.c.Player.Stam = 240
	r.tick(naMortarWindow)
	ai, _ = r.v.Attack(nil)
	if ai.AnimationLength == mortarState {
		t.Fatal("a Mortar after the window")
	}
}

// Plunges need an airborne state; the multipliers are the talent rows.
func TestPlunges(t *testing.T) {
	r := newRigN(t, 0, 1, 1)
	if _, err := r.v.LowPlungeAttack(nil); err == nil {
		t.Fatal("low plunge while grounded")
	}
	r.c.Player.SetAirborne(player.AirborneXianyun)
	ai, err := r.v.HighPlungeAttack(map[string]int{"collision": 1})
	if err != nil {
		t.Fatal(err)
	}
	if r.c.Player.Airborne() != player.Grounded {
		t.Fatal("still airborne after the plunge")
	}
	if ai.State != action.PlungeAttackState {
		t.Fatalf("state %v, want plunge", ai.State)
	}
	r.tick(highPlungeHitmark + 1)
	if got := r.dmg["High Plunge"]; len(got) != 1 || !near(got[0], 3.15639) {
		t.Fatalf("high plunge mults %v, want [3.15639]", got)
	}
	if got := r.dmg["Plunge Collision"]; len(got) != 1 || !near(got[0], 1.26378) {
		t.Fatalf("collision mults %v, want [1.26378]", got)
	}

	r.c.Player.SetAirborne(player.AirborneStellarSwirl)
	if _, err := r.v.LowPlungeAttack(nil); err != nil {
		t.Fatalf("low plunge after a Stellar Swirl jump: %v", err)
	}
	r.tick(lowPlungeHitmark + 1)
	if got := r.dmg["Low Plunge"]; len(got) != 1 || !near(got[0], 2.52703) {
		t.Fatalf("low plunge mults %v, want [2.52703]", got)
	}
}

// The Mortar's AoE is in front of Valeriy ("in front of him"): it does not
// reach the primary target when that target is far away.
func TestMortarHitbox(t *testing.T) {
	for _, tc := range []struct {
		y    float64
		hits int
	}{{2, 1}, {12, 0}} {
		r := newRigN(t, 0, 1, 1)
		r.c.Combat.SetEnemyPos(0, info.Point{Y: tc.y})
		r.v.momentum = 40
		r.v.ChargeAttack(nil)
		r.tick(mortarHit + mortarHoldLag + 1)
		if got := len(r.dmg["Direct-Fire Mortar: Point-Blank Bombardment"]); got != tc.hits {
			t.Errorf("enemy %vm in front: %d Mortar hits, want %d", tc.y, got, tc.hits)
		}
	}
}
