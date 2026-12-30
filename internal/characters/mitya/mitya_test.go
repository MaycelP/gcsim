package mitya

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/weapons/catalyst/apprentice"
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

// Expected values are Lv1 unless stated.

const (
	hitOverflow = "Steady State Core Beacon Consumption (Stellar-Conduct)"
	hitDetonate = "Steady State Core Detonation (Stellar-Conduct)"
	hitC4       = "The Isotopes Born of Decay (C4) (Stellar-Conduct)"
	hitGDBeacon = "Gradient Detonation (Stellar-Conduct)"
	hitCoreTick = "Steady State Core"
	hitBurst    = "Analysis: Gradient Theory"
)

type rig struct {
	c    *core.Core
	m    *char
	e    *enemy.Enemy
	hits map[string][]*info.AttackEvent
	dmg  map[string][]float64
}

func newRig(t *testing.T, seed int64, cons int, statLines func([]float64)) *rig {
	t.Helper()
	c, _ := core.New(core.Opt{Seed: seed})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)
	prof := testhelper.DefaultProfile(keys.Mitya, keys.ApprenticesNotes)
	prof.Weapon.Refine = 1
	prof.Base.Cons = cons
	if statLines != nil {
		statLines(prof.Stats)
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = e.Key()
	r := &rig{
		c:    c,
		m:    c.Player.ByIndex(idx).Character.(*char),
		e:    e,
		hits: map[string][]*info.AttackEvent{},
		dmg:  map[string][]float64{},
	}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		r.hits[atk.Info.Abil] = append(r.hits[atk.Info.Abil], atk)
		r.dmg[atk.Info.Abil] = append(r.dmg[atk.Info.Abil], args[2].(float64))
	}, "mitya-test-hits")
	return r
}

func (r *rig) tick(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

func (r *rig) stellarConduct() {
	r.c.Events.Emit(event.OnStellarConduct, r.e, &info.AttackEvent{})
}

// fill creates n Beacons at once.
func (r *rig) fill(n int) {
	for range n {
		r.m.createBeacon("test")
	}
}

func liveFields(c *core.Core) []*reactable.PolestarField {
	var fields []*reactable.PolestarField
	for _, g := range c.Combat.Gadgets() {
		if p, ok := g.(*reactable.PolestarField); ok {
			fields = append(fields, p)
		}
	}
	return fields
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-5*math.Max(1, math.Abs(b)) }

func TestTalentRows(t *testing.T) {
	rows := []struct {
		name string
		tab  []float64
		want [2]float64 // Lv1, Lv10
	}{
		{"1-Hit DMG", attack[0], [2]float64{0.587984, 1.05837}},
		{"2-Hit DMG", attack[1], [2]float64{0.483008, 0.869414}},
		{"3-Hit DMG", attack[2], [2]float64{0.690224, 1.2424}},
		{"Charged Attack DMG", charge, [2]float64{1.3688, 2.46384}},
		{"Plunge DMG", collision, [2]float64{0.568288, 1.12336}},
		{"Low Plunge DMG", lowPlunge, [2]float64{1.13634, 2.24624}},
		{"High Plunge DMG", highPlunge, [2]float64{1.41934, 2.80568}},
		{"Gradient Detonation DMG", gd, [2]float64{1.68, 3.024}},
		{"Gradient Detonation Stellar-Conduct DMG", gdSC, [2]float64{2.24, 4.032}},
		{"Tap Skill DMG", skillTap, [2]float64{0.9072, 1.63296}},
		{"Hold Skill DMG", skillHold, [2]float64{1.296, 2.3328}},
		{"Steady State Core DMG", coreHit, [2]float64{0.72, 1.296}},
		{"Steady State Core Gradient Beacon Consumption DMG", coreConsume, [2]float64{0.8, 1.44}},
		{"Steady State Core Detonation DMG", coreDet, [2]float64{0.92, 1.656}},
		{"Burst ATK", burstAtk, [2]float64{3.336, 6.0048}},
		{"Burst EM", burstEM, [2]float64{6.672, 12.0096}},
	}
	for _, row := range rows {
		for i, lvl := range []int{0, 9} {
			if !near(row.tab[lvl], row.want[i]) {
				t.Errorf("%v at Lv%d = %v, want %v", row.name, lvl+1, row.tab[lvl], row.want[i])
			}
		}
	}
}

// "Stellar-Conduct reactions will no longer create Starlight Prisms, and will instead create
// 1 Gradient Beacon nearby every 1.5s for 3s ... an even larger Polestar Field."
func TestReactionCreatesBeaconsNotPrisms(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro} {
		r.c.QueueAttack(info.AttackInfo{
			ActorIndex: r.m.Index(),
			Abil:       "test " + ele.String(),
			AttackTag:  attacks.AttackTagNone,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			Element:    ele,
			Durability: 25,
		}, info.AttackPattern{Shape: info.NewCircle(info.Point{X: 0, Y: 2}, 3, info.DefaultDirection(), 360)}, 0, 0)
		r.tick(2)
	}
	if got := r.m.beaconCount(); got != 0 || len(liveFields(r.c)) != 0 {
		t.Fatalf("right after the reaction: %d Beacons, %d fields, want 0 and 0", got, len(liveFields(r.c)))
	}
	r.tick(90)
	if got := r.m.beaconCount(); got != 1 {
		t.Fatalf("Beacons 1.5s after the reaction = %d, want 1", got)
	}
	fields := liveFields(r.c)
	if len(fields) != 1 {
		t.Fatalf("Polestar Fields = %d, want the one Beacon field", len(fields))
	}
	circle, ok := fields[0].FieldArea().Shape.(*info.Circle)
	if !ok || circle.Radius() != 30 {
		t.Fatalf("Beacon field shape %v, want a circle of radius 30", fields[0].FieldArea().Shape)
	}
}

// Beacons every 1.5s for 3s; with A1 under an Overloaded Core, for 6s.
func TestBeaconWindows(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	f0 := r.c.F
	r.stellarConduct()
	for _, w := range []struct{ at, n int }{{89, 0}, {90, 1}, {179, 1}, {180, 2}, {400, 2}} {
		r.tick(f0 + w.at - r.c.F)
		if got := r.m.beaconCount(); got != w.n {
			t.Fatalf("%d Beacons at +%df, want %d", got, w.at, w.n)
		}
	}

	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	f0 = r.c.F
	r.stellarConduct()
	for _, w := range []struct{ at, n int }{{90, 1}, {180, 2}, {270, 3}, {359, 3}, {360, 4}, {500, 4}} {
		r.tick(f0 + w.at - r.c.F)
		if got := r.m.beaconCount(); got != w.n {
			t.Fatalf("A1: %d Beacons at +%df, want %d", got, w.at, w.n)
		}
	}
}

// "Triggering another Stellar-Conduct reaction will refresh the duration"; the timer keeps
// its progress, also across windows.
func TestWindowRefreshKeepsProgress(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	f0 := r.c.F
	r.stellarConduct()
	r.tick(60)
	r.stellarConduct() // the window now ends at +240
	r.tick(f0 + 239 - r.c.F)
	if got := r.m.beaconCount(); got != 2 {
		t.Fatalf("%d Beacons at +239f, want 2 (+90 and +180)", got)
	}
	r.tick(f0 + 300 - r.c.F)
	if r.m.progress != 10 || r.m.toCreate != 0 || r.m.chargeOn {
		t.Fatalf("after the window: progress %d, window %d, on %v; want 10, 0, false", r.m.progress, r.m.toCreate, r.m.chargeOn)
	}
	r.stellarConduct()
	r.tick(29)
	if got := r.m.beaconCount(); got != 2 {
		t.Fatalf("%d Beacons at +29f of the next window, want 2", got)
	}
	r.tick(1)
	if got := r.m.beaconCount(); got != 3 {
		t.Fatalf("%d Beacons at +30f of the next window, want 3", got)
	}
}

// A direct Stellar-Conduct hit by a party member also starts the window.
func TestDirectHitStartsWindow(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	atk := &info.AttackEvent{Info: info.AttackInfo{
		ActorIndex: 0,
		AttackTag:  attacks.AttackTagDirectStellarConduct,
		Element:    attributes.Cryo,
	}}
	r.c.Events.Emit(event.OnEnemyDamage, r.e, atk, 1.0, false)
	r.tick(90)
	if got := r.m.beaconCount(); got != 1 {
		t.Fatalf("%d Beacons 1.5s after a direct Stellar-Conduct hit, want 1", got)
	}
}

// Every new Beacon, also below the cap, restarts one timer for all Beacons: 10s with A4.
func TestEveryBeaconRestartsAll(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.fill(1)
	r.tick(300)
	r.fill(1)
	r.tick(599)
	if got := r.m.beaconCount(); got != 2 || len(liveFields(r.c)) != 1 {
		t.Fatalf("at +599f: %d Beacons, %d fields, want 2 and 1", got, len(liveFields(r.c)))
	}
	r.tick(1)
	if got := r.m.beaconCount(); got != 0 || len(liveFields(r.c)) != 0 {
		t.Fatalf("at +600f: %d Beacons, %d fields, want 0 and 0", got, len(liveFields(r.c)))
	}
	// at the cap with no Core: no fifth Beacon, the timer still restarts
	r.fill(4)
	r.tick(300)
	r.fill(1)
	if got := r.m.beaconCount(); got != 4 {
		t.Fatalf("Beacons after one at the cap = %d, want 4", got)
	}
	if left := r.m.lifeUntil - r.c.F; left != 600 {
		t.Fatalf("the timer has %df after a Beacon at the cap, want 600", left)
	}
}

// Consuming Beacons does not touch the timer: the field stays until it ends.
func TestFieldOutlivesConsumedBeacons(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.fill(1)
	if !r.m.takeBeacon() || r.m.beaconCount() != 0 {
		t.Fatal("could not consume the Beacon")
	}
	r.tick(599)
	if len(liveFields(r.c)) != 1 {
		t.Fatal("the field ended before the timer")
	}
	r.tick(1)
	if len(liveFields(r.c)) != 0 {
		t.Fatal("the field outlived the timer")
	}
}

// At the cap a Steady Core consumes the new Beacon 0.45s later; an Overloaded Core does not.
func TestOverflow(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.fill(5)
	r.tick(overShardDelay - 1)
	if len(r.hits[hitOverflow]) != 0 {
		t.Fatal("consumption hit before 0.45s")
	}
	r.tick(1)
	if got := r.m.beaconCount(); got != 4 {
		t.Fatalf("Beacons = %d, want the cap 4", got)
	}
	hits := r.hits[hitOverflow]
	if len(hits) != 1 {
		t.Fatalf("%d consumption hits, want 1", len(hits))
	}
	if i := hits[0].Info; !i.UseEM || !near(i.Mult, 0.8) || i.Durability != 0 || i.AttackTag != attacks.AttackTagDirectStellarConduct {
		t.Errorf("consumption hit %+v, want a Stellar-Conduct EM hit at 80%%", i)
	}

	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	r.fill(5)
	r.tick(60)
	if len(r.hits[hitOverflow]) != 0 {
		t.Fatal("an Overloaded Core dealt a consumption hit")
	}

	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.fill(5)
	r.tick(10)
	r.m.switchState()
	r.tick(60)
	if len(r.hits[hitOverflow]) != 0 {
		t.Fatal("a consumption hit after the switch away from Steady")
	}
}

// A Steady Core's end consumes every Beacon as one hit, row x Beacons, 0.25s later.
func TestDetonation(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.tick(coreDuration - 120)
	r.fill(3)
	r.tick(120)
	if r.m.coreNow() != coreNone || r.m.beaconCount() != 0 {
		t.Fatalf("at the Core's end: state %d, %d Beacons", r.m.coreNow(), r.m.beaconCount())
	}
	r.tick(detonateLag - 1)
	if len(r.hits[hitDetonate]) != 0 {
		t.Fatal("detonation before 0.25s")
	}
	r.tick(1)
	hits := r.hits[hitDetonate]
	if len(hits) != 1 {
		t.Fatalf("%d detonation hits, want 1", len(hits))
	}
	if !hits[0].Info.UseEM || !near(hits[0].Info.Mult, 0.92*3) {
		t.Errorf("detonation UseEM %v Mult %v, want EM and 92%% x 3", hits[0].Info.UseEM, hits[0].Info.Mult)
	}
	if len(liveFields(r.c)) != 1 {
		t.Error("the detonation ended the field")
	}

	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.fill(2)
	r.m.newCore(coreOverloaded)
	r.tick(detonateLag)
	if h := r.hits[hitDetonate]; len(h) != 1 || !near(h[0].Info.Mult, 0.92*2) {
		t.Fatalf("new Core: detonations %v, want one at 92%% x 2", h)
	}

	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.m.newCore(coreOverloaded)
	r.tick(detonateLag)
	if len(r.hits[hitDetonate]) != 0 {
		t.Fatal("a detonation with no Beacons")
	}
}

func TestCoreTick(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.tick(coreTick - 1)
	if len(r.hits[hitCoreTick]) != 0 {
		t.Fatal("a Core hit before 1.5s")
	}
	r.tick(1 + coreTick)
	h := r.hits[hitCoreTick]
	if len(h) != 2 {
		t.Fatalf("%d Core hits at +3s, want 2", len(h))
	}
	if i := h[0].Info; i.UseEM || i.AttackTag != attacks.AttackTagElementalArt || i.Durability != 25 || i.Element != attributes.Electro || !near(i.Mult, 0.72) {
		t.Fatalf("Core hit %+v, want an Electro ATK hit at 72%%", i)
	}
}

// "Steady State: All nearby party members gain 30 Elemental Mastery for each Gradient Beacon"
func TestA1EM(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	base := r.m.Stat(attributes.EM)
	r.m.newCore(coreSteady)
	r.fill(3)
	if got := r.m.Stat(attributes.EM) - base; !near(got, 90) {
		t.Fatalf("A1 EM with 3 Beacons = %v, want 90", got)
	}
	r.m.switchState()
	if got := r.m.Stat(attributes.EM) - base; !near(got, 0) {
		t.Fatalf("A1 EM under Overloaded = %v, want 0", got)
	}
}

// "CRIT Rate increases by 5% for 15s after creating a Gradient Beacon ... up to 4 times."
func TestA4Stacks(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	base := r.m.Stat(attributes.CR)
	r.fill(1)
	r.tick(800)
	r.fill(1)
	if got := r.m.Stat(attributes.CR) - base; !near(got, 0.10) {
		t.Fatalf("A4 after 2 Beacons 800f apart = %v, want 0.10", got)
	}
	r.fill(4)
	if got := r.m.Stat(attributes.CR) - base; !near(got, 0.20) {
		t.Fatalf("A4 after 6 Beacons = %v, want 0.20", got)
	}
	r.tick(15*60 - 1)
	if got := r.m.Stat(attributes.CR) - base; !near(got, 0.20) {
		t.Fatalf("A4 at +899f = %v, want 0.20", got)
	}
	r.tick(1)
	if got := r.m.Stat(attributes.CR) - base; !near(got, 0) {
		t.Fatalf("A4 at +900f = %v, want 0", got)
	}
}

func TestC1(t *testing.T) {
	r := newRig(t, 1, 1, nil)
	cd := r.m.Stat(attributes.CD)
	r.m.Energy = 0
	r.m.newCore(coreSteady)
	if got := r.m.beaconCount(); got != 1 {
		t.Fatalf("%d Beacons after a C1 Skill, want 1", got)
	}
	if got := r.m.Stat(attributes.CD) - cd; !near(got, 0.4) {
		t.Fatalf("C1 CRIT DMG = %v, want 0.4", got)
	}
	if r.m.Energy != 10 {
		t.Fatalf("Energy after the first Beacon = %v, want 10", r.m.Energy)
	}
	r.tick(100)
	r.m.switchState()
	if got := r.m.beaconCount(); got != 1 {
		t.Fatalf("%d Beacons after a state change, want 1", got)
	}
	r.fill(1)
	if r.m.Energy != 10 {
		t.Fatalf("Energy inside the 8s cooldown = %v, want 10", r.m.Energy)
	}
	r.tick(c1EnergyICD)
	r.fill(1)
	if r.m.Energy != 20 {
		t.Fatalf("Energy after the cooldown = %v, want 20", r.m.Energy)
	}
	r.fill(3)
	if got := r.m.beaconCount(); got != 5 {
		t.Fatalf("cap at C1 = %d, want 5", got)
	}
}

func TestC2(t *testing.T) {
	r := newRig(t, 1, 2, nil)
	em := r.m.Stat(attributes.EM)
	r.m.newCore(coreSteady)
	r.fill(1)
	if got := r.m.Stat(attributes.EM) - em; !near(got, 123+60) {
		t.Fatalf("Steady EM = %v, want 123 + 60 (A1 with C1's Beacon and one more)", got)
	}
	keys := []string{"mitya-c2-" + attributes.Cryo.String(), "mitya-c2-" + attributes.Electro.String()}
	for _, key := range keys {
		if !r.e.ResistModIsActive(key) {
			t.Fatalf("%v not on an opponent in the field", key)
		}
	}
	r.m.switchState()
	if got := r.m.Stat(attributes.EM) - em; !near(got, 234) {
		t.Fatalf("Overloaded active EM = %v, want 234", got)
	}
	r.tick(3 * 60)
	if !r.e.ResistModIsActive(keys[0]) {
		t.Fatal("the shred ended while the Core and the field are out")
	}
	r.m.core = coreNone
	r.m.lifeUntil = 0
	r.m.field.Kill()
	r.tick(c2Debuff + 1)
	if r.e.ResistModIsActive(keys[0]) {
		t.Fatal("the shred outlived its 2s")
	}
}

func TestC4(t *testing.T) {
	r := newRig(t, 1, 4, nil)
	r.m.newCore(coreSteady)
	for range 4 {
		r.m.c4Count(false)
	}
	r.m.beacons = 0 // C1's Beacon: its detonation would count too
	r.m.newCore(coreOverloaded)
	r.tick(detonateLag)
	if len(r.hits[hitC4]) != 0 {
		t.Fatal("a C4 hit after 4 Beacons")
	}
	r.m.c4Count(false)
	r.tick(1)
	c4 := r.hits[hitC4]
	if len(c4) != 1 {
		t.Fatalf("%d C4 hits after the 5th Beacon across two Cores, want 1", len(c4))
	}
	if !near(c4[0].Info.Mult, 3.0) || !c4[0].Info.UseEM {
		t.Errorf("C4 hit Mult %v UseEM %v, want 300%% EM", c4[0].Info.Mult, c4[0].Info.UseEM)
	}

	for _, tc := range []struct {
		name  string
		state coreState
		det   bool
		want  float64
	}{
		{"steady", coreSteady, false, 3.45},
		{"overloaded", coreOverloaded, false, 3.0},
		{"detonation", coreOverloaded, true, 3.45},
	} {
		r := newRig(t, 1, 6, nil)
		r.m.newCore(tc.state)
		for range 5 {
			r.m.c4Count(tc.det)
		}
		r.tick(1)
		c4 := r.hits[hitC4]
		if len(c4) != 1 || !near(c4[0].Info.Mult, tc.want) {
			t.Fatalf("C6 %v: %d C4 hits, want 1 at %v", tc.name, len(c4), tc.want)
		}
	}
}

// "Steady State: Detection Core deals 115% of its original DMG." C3 makes the Skill Lv4.
func TestC6SteadyDamage(t *testing.T) {
	r := newRig(t, 1, 6, nil)
	r.m.newCore(coreSteady)
	r.tick(coreTick)
	if h := r.hits[hitCoreTick]; len(h) != 1 || !near(h[0].Info.Mult, 0.9*1.15) {
		t.Fatalf("C6 Core hit %v, want 90%% x 1.15", h)
	}
	r.fill(4) // C1 created one with the Core; 5 is the cap
	r.fill(1)
	r.tick(overShardDelay)
	if h := r.hits[hitOverflow]; len(h) != 1 || !near(h[0].Info.Mult, 1.0*1.15) {
		t.Fatalf("C6 consumption %v, want 100%% x 1.15", h)
	}
	r.m.newCore(coreSteady)
	r.tick(detonateLag)
	if h := r.hits[hitDetonate]; len(h) != 1 || !near(h[0].Info.Mult, 1.15*5*1.15) {
		t.Fatalf("C6 detonation %v, want 115%% x 5 x 1.15", h)
	}
}

// "Overloaded: There is a 34% chance to create 1 new Gradient Beacon whenever Mitya consumes
// a Gradient Beacon"
func TestC6Refund(t *testing.T) {
	made, trials := 0, 0
	for _, seed := range []int64{11, 22, 33, 44} {
		r := newRig(t, seed, 6, nil)
		r.m.newCore(coreOverloaded)
		for range 1000 {
			r.m.beacons = 0
			r.m.c6Consume()
			made += r.m.beacons
			trials++
		}
	}
	rate := float64(made) / float64(trials)
	sd := math.Sqrt(0.34 * 0.66 / float64(trials))
	if math.Abs(rate-0.34) > 4*sd {
		t.Fatalf("C6 refund rate %.4f over %d trials, want 0.34 +- %.4f", rate, trials, 4*sd)
	}

	r := newRig(t, 11, 6, nil)
	r.m.newCore(coreSteady)
	r.m.beacons = 0
	for range 200 {
		r.m.c6Consume()
	}
	if r.m.beacons != 0 {
		t.Fatalf("a Steady Core created %d Beacons, want 0", r.m.beacons)
	}
}

// A Gradient Detonation Beacon hit: 224% EM x (1 + Base DMG bonus of 0.028% per EM, max 14%)
// x (1 + 6EM/(2000+EM)); DEF ignored, RES 0, no crit, no Polestar stacks at C0.
func TestStellarHitDamage(t *testing.T) {
	r := newRig(t, 1, 0, func(s []float64) { s[attributes.CR] = -1 })
	r.m.newCore(coreOverloaded)
	r.fill(1)
	em := r.m.Stat(attributes.EM)
	if _, err := r.m.ChargeAttack(map[string]int{"beacons": 1}); err != nil {
		t.Fatal(err)
	}
	r.tick(200)
	got := r.dmg[hitGDBeacon]
	if len(got) != 1 {
		t.Fatalf("%d Beacon hits, want 1", len(got))
	}
	want := 2.24 * em * (1 + min(em*0.00028, 0.14)) * (1 + 6*em/(2000+em))
	if math.Abs(got[0]-want) > 1e-6*want {
		t.Fatalf("Beacon hit %v, want %v", got[0], want)
	}
}

func TestGradientDetonation(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	r.fill(2)
	if got := r.m.ActionStam(action.ActionCharge, nil); got != 0 {
		t.Fatalf("Gradient Detonation Stamina = %v, want 0", got)
	}
	ai, err := r.m.ChargeAttack(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	want := 21 + 41 + 30 + gdReleaseLag
	if ai.CanQueueAfter != want {
		t.Fatalf("CanQueueAfter %d, want %d", ai.CanQueueAfter, want)
	}
	r.tick(gdFirstHitmark - 1)
	if len(r.hits["Gradient Detonation"]) != 0 {
		t.Fatal("first hit early")
	}
	r.tick(1)
	h := r.hits["Gradient Detonation"]
	if len(h) != 1 || !near(h[0].Info.Mult, 1.68) || h[0].Info.ICDTag != attacks.ICDTagElementalArt {
		t.Fatalf("first hit %v, want one at 168%% sharing the Core hit's tag", h)
	}
	r.tick(gdFirstBeacon - 1)
	if len(r.hits[hitGDBeacon]) != 0 {
		t.Fatal("first Beacon early")
	}
	r.tick(1)
	if len(r.hits[hitGDBeacon]) != 1 {
		t.Fatal("no first Beacon hit")
	}
	r.tick(gdLastGap)
	if len(r.hits[hitGDBeacon]) != 2 || r.m.beaconCount() != 0 {
		t.Fatalf("%d Beacon hits, %d left, want 2 and 0", len(r.hits[hitGDBeacon]), r.m.beaconCount())
	}
	if got := ai.Frames(action.ActionAttack); got != want {
		t.Fatalf("length %d, want %d", got, want)
	}

	// a press with under 2s left on the Beacon timer gives it 1s more
	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	r.fill(1)
	r.tick(490)
	coreLeft := r.m.coreExpiry - r.c.F
	r.m.ChargeAttack(map[string]int{})
	if left := r.m.lifeUntil - r.c.F; left != 170 {
		t.Fatalf("the Beacon timer has %df after the press, want 110 + 60", left)
	}
	if left := r.m.coreExpiry - r.c.F; left != coreLeft {
		t.Fatalf("the Core's duration moved with %df left, want it unchanged above 2s", coreLeft)
	}

	// and so does the Core's duration
	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	r.tick(coreDuration - 100)
	r.fill(1)
	r.m.ChargeAttack(map[string]int{})
	if left := r.m.coreExpiry - r.c.F; left != 160 {
		t.Fatalf("the Core has %df after the press with 100f left, want 160", left)
	}
	r.tick(150)
	if r.m.coreNow() != coreOverloaded {
		t.Fatal("the Core ended at its first expiry")
	}
	r.tick(10)
	if r.m.coreNow() != coreNone {
		t.Fatal("the Core outlived its new expiry")
	}
}

// The hold consumes the Beacons held at the press, or `beacons` of them.
func TestHoldEndsWhenBeaconsRunOut(t *testing.T) {
	short := gdFirstHitmark + gdFirstBeacon + gdReleaseLag
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	r.fill(1)
	ai, err := r.m.ChargeAttack(map[string]int{"beacons": 5})
	if err != nil {
		t.Fatal(err)
	}
	if ai.CanQueueAfter != short {
		t.Fatalf("CanQueueAfter %d, want %d", ai.CanQueueAfter, short)
	}
	r.tick(gdFirstHitmark + gdFirstBeacon + 5)
	r.fill(1) // created after the last step: not consumed by this hold
	r.tick(60)
	if got := len(r.hits[hitGDBeacon]); got != 1 {
		t.Fatalf("%d Beacon hits from a hold pressed with 1 Beacon, want 1", got)
	}
	if r.m.beaconCount() != 1 {
		t.Fatalf("%d Beacons left, want 1", r.m.beaconCount())
	}
	if got := ai.Frames(action.ActionBurst); got != short {
		t.Fatalf("length %d, want %d", got, short)
	}

	// 2 at the press and 1 more before the second step: the hold length is fixed at the
	// press, so 2 are consumed and the new one is left
	r = newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	r.fill(2)
	ai, _ = r.m.ChargeAttack(map[string]int{"beacons": 5})
	want := 21 + 41 + 30 + gdReleaseLag
	if ai.CanQueueAfter != want || ai.Frames(action.ActionBurst) != want {
		t.Fatalf("CanQueueAfter %d, length %d, want %d", ai.CanQueueAfter, ai.Frames(action.ActionBurst), want)
	}
	r.tick(gdFirstHitmark + gdFirstBeacon + 5)
	r.fill(1)
	r.tick(60)
	if got := len(r.hits[hitGDBeacon]); got != 2 || r.m.beaconCount() != 1 {
		t.Fatalf("%d Beacon hits and %d left, want 2 and 1", got, r.m.beaconCount())
	}

	// the beacons param lets go early: 5 held, 3 consumed
	r = newRig(t, 1, 1, nil)
	r.m.newCore(coreOverloaded)
	r.fill(4) // C1 created the fifth
	ai, _ = r.m.ChargeAttack(map[string]int{"beacons": 3})
	r.tick(120)
	if got := len(r.hits[hitGDBeacon]); got != 3 || r.m.beaconCount() != 2 {
		t.Fatalf("%d Beacon hits and %d left, want 3 and 2", got, r.m.beaconCount())
	}
	if want := 21 + 41 + 18 + 30 + gdReleaseLag; ai.Frames(action.ActionBurst) != want || ai.CanQueueAfter != want {
		t.Fatalf("length %d, CanQueueAfter %d, want %d", ai.Frames(action.ActionBurst), ai.CanQueueAfter, want)
	}
}

func TestPlainChargeWithoutBeacons(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreOverloaded)
	if got := r.m.ActionStam(action.ActionCharge, nil); got != 50 {
		t.Fatalf("Charged Attack Stamina with no Beacon = %v, want 50", got)
	}
	r.m.ChargeAttack(map[string]int{})
	r.tick(chargeHitmark)
	if h := r.hits["Charge Attack"]; len(h) != 1 || !near(h[0].Info.Mult, 1.3688) {
		t.Fatalf("Charged Attack hits %v, want one at 136.88%%", h)
	}
}

func TestSkillCancels(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	ai, err := r.m.Skill(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []action.Action{action.ActionBurst, action.ActionSwap, action.ActionSkill} {
		if got := ai.Frames(a); got != 13 {
			t.Fatalf("tap -> %v %df, want 13", a, got)
		}
	}
	if got := ai.Frames(action.ActionAttack); got != 16 {
		t.Fatalf("tap -> attack %df, want 16", got)
	}
	if ai.CanQueueAfter != 13 {
		t.Fatalf("tap CanQueueAfter %d, want 13", ai.CanQueueAfter)
	}
	r.tick(skillTapHitmark)
	if h := r.hits["Principle: Variable Detection (Tap)"]; len(h) != 1 || !near(h[0].Info.Mult, 0.9072) {
		t.Fatalf("tap hits %v, want one at 90.72%%", h)
	}
	if r.m.coreNow() != coreSteady {
		t.Fatalf("Core state %d after a tap, want Steady", r.m.coreNow())
	}
	r.tick(coreDuration)
	hi, _ := r.m.Skill(map[string]int{"hold": 1})
	if hi.Frames(action.ActionBurst) != 58 || hi.CanQueueAfter != 56 {
		t.Fatalf("hold -> burst %d, queue %d, want 58 and 56", hi.Frames(action.ActionBurst), hi.CanQueueAfter)
	}
	r.tick(skillHoldHitmark)
	if r.m.coreNow() != coreOverloaded {
		t.Fatalf("Core state %d after a hold, want Overloaded", r.m.coreNow())
	}
}

// "Deals AoE Electro DMG and creates 3 Gradient Beacons."
func TestBurst(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	f0 := r.c.F
	ai, err := r.m.Burst(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	if ai.CanQueueAfter != burstCancel || ai.Frames(action.ActionSwap) != burstCancel {
		t.Fatalf("burst queue %d, swap %d, want %d", ai.CanQueueAfter, ai.Frames(action.ActionSwap), burstCancel)
	}
	em := r.m.Stat(attributes.EM)
	r.tick(burstHitmark - 1)
	if len(r.hits[hitBurst]) != 0 {
		t.Fatal("burst hit early")
	}
	r.tick(1)
	h := r.hits[hitBurst]
	if len(h) != 1 || h[0].Info.Durability != 50 || !near(h[0].Info.Mult, 3.336) || !near(h[0].Info.FlatDmg, 6.672*em) {
		t.Fatalf("burst hits %v, want one 2U hit at 333.6%% ATK + 667.2%% EM", h)
	}
	for _, w := range []struct{ at, n int }{{0, 1}, {8, 1}, {9, 2}, {18, 3}, {118, 3}} {
		r.tick(f0 + burstHitmark + w.at - r.c.F)
		if got := r.m.beaconCount(); got != w.n {
			t.Fatalf("%d Beacons %df after the hit, want %d", got, w.at, w.n)
		}
	}
}

// "Tapping the Elemental Skill again within 6s after using it changes the Detection Core's
// state. The Detection Core's state can be changed in this way every 1.5s."
func TestStateChange(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.fill(2)
	expiry := r.m.coreExpiry
	if r.m.canSwitch() {
		t.Fatal("state change ready within the first 1.5s")
	}
	r.tick(switchCD + 1)
	if ok, _ := r.m.ActionReady(action.ActionSkill, nil); !ok {
		t.Fatal("no state change after 1.5s")
	}
	r.m.Skill(map[string]int{})
	if r.m.coreNow() != coreOverloaded {
		t.Fatalf("state %d after the change, want Overloaded", r.m.coreNow())
	}
	if r.m.beaconCount() != 2 || len(r.hits[hitDetonate]) != 0 {
		t.Fatalf("%d Beacons, %d detonations after the change, want 2 and 0", r.m.beaconCount(), len(r.hits[hitDetonate]))
	}
	if r.m.coreExpiry != expiry {
		t.Fatal("the change touched the Core's duration")
	}
	r.tick(switchCD + 1)
	r.m.Skill(map[string]int{}) // back to Steady
	hits := len(r.hits[hitCoreTick])
	r.tick(coreTick)
	if got := len(r.hits[hitCoreTick]) - hits; got != 1 {
		t.Fatalf("%d Core hits in the interval after two changes, want 1", got)
	}
	r.tick(switchWindow)
	if r.m.canSwitch() {
		t.Fatal("state change open after 6s")
	}
}

func TestPlunges(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	if _, err := r.m.LowPlungeAttack(map[string]int{}); err == nil {
		t.Fatal("low_plunge accepted while grounded")
	}
	r.c.Player.SetAirborne(player.AirborneXianyun)
	if _, err := r.m.LowPlungeAttack(map[string]int{"collision": 1}); err != nil {
		t.Fatal(err)
	}
	r.tick(lowPlungeHitmark)
	if h := r.hits["Plunge Collision"]; len(h) != 1 || !near(h[0].Info.Mult, 0.568288) {
		t.Fatalf("collision hits %v, want one at 56.83%%", h)
	}
	if h := r.hits["Low Plunge"]; len(h) != 1 || !near(h[0].Info.Mult, 1.13634) {
		t.Fatalf("low plunge hits %v, want one at 113.63%%", h)
	}
	r.c.Player.SetAirborne(player.AirborneXianyun)
	if _, err := r.m.HighPlungeAttack(map[string]int{}); err != nil {
		t.Fatal(err)
	}
	r.tick(highPlungeHitmark)
	if h := r.hits["High Plunge"]; len(h) != 1 || !near(h[0].Info.Mult, 1.41934) {
		t.Fatalf("high plunge hits %v, want one at 141.93%%", h)
	}
}

// The shred is re-applied every 1s for as long as the Core is out, and stops with it.
func TestC2ShredFollowsCore(t *testing.T) {
	r := newRig(t, 1, 2, nil)
	key := "mitya-c2-" + attributes.Cryo.String()
	r.m.newCore(coreOverloaded)
	for range 4 { // keep the field alive
		r.fill(1)
		r.tick(300)
	}
	r.fill(1)
	r.tick(coreDuration - 1 - 4*300)
	if !r.e.ResistModIsActive(key) {
		t.Fatal("the shred ended before the Core")
	}
	r.tick(1 + c2Debuff + 1)
	if r.e.ResistModIsActive(key) {
		t.Fatal("the shred outlived the Core by more than 2s")
	}
}

// A4's stacks are one modifier, re-added with each stack.
func TestA4IsOneModifier(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.fill(2)
	if !r.m.StatModIsActive(a4Key) {
		t.Fatalf("no %v modifier after 2 Beacons", a4Key)
	}
	if r.m.a4Stacks != 2 {
		t.Fatalf("%d A4 stacks, want 2", r.m.a4Stacks)
	}
}

// C6: the refund is rolled on each Beacon use while the Core is Overloaded, so a Steady Core's
// detonated Beacons can be refunded when a hold Skill replaces it, not when a tap Skill does.
func TestC6RefundAfterSteadyDetonation(t *testing.T) {
	refunds := map[coreState]int{}
	for _, next := range []coreState{coreOverloaded, coreSteady} {
		for seed := int64(1); seed <= 20; seed++ {
			r := newRig(t, seed, 6, nil)
			r.m.newCore(coreSteady)
			r.fill(4) // C1 made one with the Core: 5, the cap
			r.m.newCore(next)
			if got := r.m.beaconCount(); got != 1 {
				t.Fatalf("after the detonation: %d Beacons, want C1's 1", got)
			}
			r.tick(5 * chargeThink)
			refunds[next] += r.m.beaconCount() - 1
		}
	}
	if refunds[coreSteady] != 0 {
		t.Errorf("a Steady Core replacing a Steady Core refunded %d Beacons, want 0", refunds[coreSteady])
	}
	if refunds[coreOverloaded] == 0 {
		t.Error("no refund from 100 detonated Beacons under a new Overloaded Core")
	}
}

// With direct hits starting the window (unconfirmed), a Steady Core at the cap keeps its own
// window going: one reaction gives a Beacon Consumption hit every 1.5s.
func TestSteadyCoreAtCapKeepsWindowGoing(t *testing.T) {
	r := newRig(t, 1, 0, nil)
	r.m.newCore(coreSteady)
	r.fill(4)
	r.stellarConduct()
	r.tick(12 * 60)
	// Beacons at 90f, 180f, ...; each is consumed 27f later
	if got := len(r.hits[hitOverflow]); got != 7 {
		t.Fatalf("%d Beacon Consumption hits in 12s after one reaction, want 7", got)
	}
}

// Gradient Detonation's opening hit to its first Beacon hit, by exact frame.
func TestGradientDetonationFirstBeaconGap(t *testing.T) {
	if gdFirstBeacon != 41 {
		t.Fatalf("gdFirstBeacon = %d, want 41", gdFirstBeacon)
	}
}

// Exact frames of the Beacon hits and the action length for holds of 1, 2 and 3 Beacons.
func TestGradientDetonationBeaconFrames(t *testing.T) {
	if gdInterval != 18 || gdLastGap != 30 {
		t.Fatalf("gdInterval %d and gdLastGap %d, want 18 and 30", gdInterval, gdLastGap)
	}
	cases := []struct {
		n      int
		frames []int
		length int
	}{
		{1, []int{62}, 76},
		{2, []int{62, 92}, 106},
		{3, []int{62, 80, 110}, 124},
	}
	for _, tc := range cases {
		r := newRig(t, 1, 0, nil)
		r.m.newCore(coreOverloaded)
		r.fill(tc.n)
		ai, err := r.m.ChargeAttack(map[string]int{})
		if err != nil {
			t.Fatal(err)
		}
		if ai.CanQueueAfter != tc.length || ai.Frames(action.ActionBurst) != tc.length {
			t.Fatalf("%d Beacons: CanQueueAfter %d, length %d, want %d", tc.n, ai.CanQueueAfter, ai.Frames(action.ActionBurst), tc.length)
		}
		done := 0
		for f := 1; f <= tc.frames[len(tc.frames)-1]; f++ {
			r.tick(1)
			if got := len(r.hits[hitGDBeacon]); got > done {
				if f != tc.frames[done] {
					t.Fatalf("%d Beacons: Beacon %d at %df, want %df", tc.n, done+1, f, tc.frames[done])
				}
				done = got
			}
		}
		if done != tc.n {
			t.Fatalf("%d Beacons: %d Beacon hits, want %d", tc.n, done, tc.n)
		}
	}
}
