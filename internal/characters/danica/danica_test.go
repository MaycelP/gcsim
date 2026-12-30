package danica

// Expected values are typed from the 7.3 talent text and tables, never read back from the code
// under test. Frames are partly estimates, so tests read the module's frame tables.

import (
	"math"
	"sync"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/xiangling"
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
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

var registerOnce sync.Once

type rig struct {
	c       *core.Core
	d       *char
	partner int
	enemies []*enemy.Enemy
	hits    map[string][]*info.AttackEvent
	dmg     map[string][]float64
	// anchorDur > 0: r.summon's Anchor lasts this many frames instead of 25s
	anchorDur int
}

// newRig: Danica (talents 10/10/10, CRIT off) and one test partner, who is active.
func newRig(t *testing.T, cons, anchorDur int) *rig {
	t.Helper()
	registerOnce.Do(func() {
		testhelper.RegisterTestCharacter()
		testhelper.RegisterTestWeapon()
	})
	c, _ := core.New(core.Opt{Seed: 1})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	r := &rig{c: c, hits: map[string][]*info.AttackEvent{}, dmg: map[string][]float64{}}
	for i := range 2 {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    info.Coord{X: float64(i), Y: 2, R: 1},
		})
		c.Combat.AddEnemy(e)
		r.enemies = append(r.enemies, e)
	}
	prof := testhelper.DefaultProfile(keys.Danica, testhelper.TestWeaponKey)
	prof.Weapon.Refine = 1
	prof.Base.Cons = cons
	prof.Talents = info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}
	prof.Stats[attributes.CR] = -1 // no crits: a damage ratio below is exact
	di, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	pi, err := c.AddChar(partnerProfile())
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(pi)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = r.enemies[0].Key()
	r.d = c.Player.ByIndex(di).Character.(*char)
	r.anchorDur = anchorDur
	r.partner = pi
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		r.hits[atk.Info.Abil] = append(r.hits[atk.Info.Abil], atk)
		r.dmg[atk.Info.Abil] = append(r.dmg[atk.Info.Abil], args[2].(float64))
	}, "danica-test-hits")
	return r
}

// partnerProfile: a real partner, since Player.Exec resets every character's normal counter, which
// testhelper's fake character cannot do.
func partnerProfile() info.CharacterProfile {
	prof := testhelper.DefaultProfile(keys.Xiangling, testhelper.TestWeaponKey)
	prof.Weapon.Refine = 1
	return prof
}

func (r *rig) tick(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

// partnerHit is the partner's crafted hit landing on enemy 0.
func (r *rig) partnerHit(tag attacks.AttackTag, ele attributes.Element) {
	atk := &info.AttackEvent{Info: info.AttackInfo{
		ActorIndex: r.partner, Abil: "partner", AttackTag: tag, Element: ele,
	}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], atk)
	r.c.Events.Emit(event.OnEnemyDamage, r.enemies[0], atk, 1.0, false)
}

// radiance puts her in Radiance: Stellar-Conduct through the Polestar Field status.
func (r *rig) radiance() {
	r.d.AddStatus(reactable.PolestarFieldKey, 3600, false)
}

// bringOnField makes Danica active without a swap (no Will to Protect).
func (r *rig) bringOnField() { r.c.Player.SetActive(r.d.Index()) }

// summon makes the Storm Anchor directly, lasting r.anchorDur frames when that is set.
func (r *rig) summon() {
	r.d.summonAnchor()
	if r.anchorDur > 0 && r.d.anchorLive() {
		r.d.anchorExpiry = r.d.anchorSrc + r.anchorDur
		r.d.scheduleAnchorEnd()
	}
}

// swapToDanica is the real swap from the partner.
func (r *rig) swapToDanica(t *testing.T) {
	t.Helper()
	if err := r.c.Player.Exec(action.ActionSwap, keys.Danica, nil); err != nil {
		t.Fatal(err)
	}
	for r.c.Player.Active() != r.d.Index() {
		r.tick(1)
	}
}

func (r *rig) swapToPartner(t *testing.T) {
	t.Helper()
	r.waitAnim(action.ActionSwap)
	if err := r.c.Player.Exec(action.ActionSwap, keys.Xiangling, nil); err != nil {
		t.Fatal(err)
	}
	for r.c.Player.Active() != r.partner {
		r.tick(1)
	}
}

func (r *rig) waitAnim(next action.Action) {
	for r.c.Player.IsAnimationLocked(next) {
		r.tick(1)
	}
}

func (r *rig) exec(t *testing.T, a action.Action) {
	t.Helper()
	r.waitAnim(a)
	if err := r.c.Player.Exec(a, keys.Danica, nil); err != nil {
		t.Fatal(err)
	}
}

// useOnFieldE2 fills Will to Cleanse, presses the Skill and lets the hit land.
func (r *rig) useOnFieldE2(t *testing.T) {
	t.Helper()
	r.d.excitement = excitementCap
	r.exec(t, action.ActionSkill)
	r.tick(purgeHitmark + 2)
}

// instances counts one AoE once: it reports a hit per enemy, all from one source frame.
func (r *rig) instances(abil string) int {
	frames := map[int]bool{}
	for _, atk := range r.hits[abil] {
		frames[atk.SourceFrame] = true
	}
	return len(frames)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6*max(1, math.Abs(b)) }

// ---- params and rows ----------------------------------------------------------------

// The rows at Lv10, typed from the talent table, and every row 15 levels long.
func TestDanicaRowsAreThePagesAtLv10(t *testing.T) {
	const l10 = 9
	round1 := func(v float64) float64 { return math.Round(v*1000) / 10 }
	for _, tc := range []struct {
		name string
		row  []float64
		want float64
	}{
		{"N1", attackN1, 125.5},
		{"N2", attackN2, 114.8},
		{"N3", attackN3, 74.9},
		{"N4", attackN4, 183.5},
		{"CA cyclic", attackCaSpin, 123.6},
		{"CA final", attackCaFinal, 223.6}, // page shows 224%
		{"plunge", attackPlunge, 147.4},
		{"low", attackPlungeLow, 294.8},
		{"high", attackPlungeHigh, 368.2}, // page shows 295%, 368%
		{"skill", skillSkill, 77.0},
		{"entry", skillEntry, 122.1},
		{"on-field", skillOnfield, 143.7},
		{"coordinated", skillCoord, 68.5},
		{"shield", skillShieldPct, 420.2},
		{"anchor 1", skillAnchor1, 132.6},
		{"anchor 2", skillAnchor2, 121.3},
		{"anchor 3", skillAnchor3, 79.1},
		{"anchor 4", skillAnchor4, 193.9},
		{"b1", burstB1, 134.6},
		{"b1 sc", burstB1Sc, 79.6},
		{"b234", burstB234, 21.3},
		{"b5", burstB5, 155.9},
		{"b5 sc", burstB5Sc, 119.3},
		{"atk ratio", burstAtkRatio, 10.0},
		{"on-field up", burstOnfieldUp, 70.3},
	} {
		if len(tc.row) != 15 {
			t.Errorf("%v: %d levels", tc.name, len(tc.row))
		}
		if got := round1(tc.row[l10]); got != tc.want {
			t.Errorf("%v at Lv10: %v, want %v", tc.name, got, tc.want)
		}
	}
	for _, tc := range []struct {
		name string
		got  float64
		want float64
	}{
		{"shield flat", math.Round(skillShieldFlat[l10]*10) / 10, 3220.4},
		{"anchor s", skillAnchorDur, 25},
		{"entry cd", skillEntryCd, 16},
		{"skill cd", skillSkillCd, 18},
		{"max ATK", burstAtkCap[l10], 400},
		{"buff s", burstBuffDur, 20},
		{"burst cd", burstCd, 18},
		{"energy", burstEnergy, 60},
		{"stamina", attackCaStam, 40},
		{"CA s", attackCaMaxS, 5},
	} {
		if tc.got != tc.want {
			t.Errorf("%v: %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

// The catalog row: Lv90 13042 / 337 / 776, ATK% 28.8, Electro, claymore, her ids.
func TestDanicaStatLine(t *testing.T) {
	r := newRig(t, 0, 0)
	if r.d.Base.Element != attributes.Electro {
		t.Errorf("element %v", r.d.Base.Element)
	}
	if r.d.Weapon.Class != info.WeaponClassClaymore {
		t.Errorf("weapon class %v", r.d.Weapon.Class)
	}
	base, err := character.AvatarBaseStat(info.CharacterBase{Level: 90, MaxLevel: 90, Ascension: 6}, catalog.CharacterMap[keys.Danica])
	if err != nil {
		t.Fatal(err)
	}
	if got := math.Round(base[attributes.BaseHP]); got != 13042 {
		t.Errorf("Lv90 HP %v, want 13042", got)
	}
	if got := math.Round(base[attributes.BaseATK]); got != 337 {
		t.Errorf("Lv90 ATK %v, want 337", got)
	}
	if got := math.Round(base[attributes.BaseDEF]); got != 776 {
		t.Errorf("Lv90 DEF %v, want 776", got)
	}
	if r.d.EnergyMax != 60 {
		t.Errorf("energy %v", r.d.EnergyMax)
	}
}

// ---- the Anchor ----------------------------------------------------------------------

func TestDanicaAnchorLifetimeAndSwap(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.exec(t, action.ActionSkill)
	if r.d.anchorLive() {
		t.Fatal("the Anchor before the swing's hit")
	}
	r.tick(skillHitmark)
	if !r.d.anchorLive() {
		t.Fatal("no Anchor after the swing's hit")
	}
	if r.instances(skillAbil) != 1 {
		t.Fatalf("%d Skill hits", r.instances(skillAbil))
	}
	// it follows the active character: a swap does not end it
	r.swapToPartner(t)
	if !r.d.anchorLive() {
		t.Fatal("a swap ended the Anchor")
	}
	src := r.d.anchorSrc
	r.tick(src + 25*60 - 1 - r.c.F)
	if !r.d.anchorLive() {
		t.Fatal("the Anchor ended early")
	}
	r.tick(1)
	if r.d.anchorLive() {
		t.Fatal("the Anchor outlived its 25 s")
	}
}

// "near the Anchor" is measured from the active character, 10 m.
func TestDanicaAnchorAreaFollowsThePlayer(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	if !r.enemies[0].IsWithinArea(r.d.anchorArea()) {
		t.Fatal("an enemy 2 m away is not near the Anchor")
	}
	// the enemy is at y = 2 with radius 1: 8.5 m between centres is in, 11.5 m is out either way
	r.c.Combat.SetPlayerPos(info.Point{X: 0, Y: 2 + 8.5})
	if !r.enemies[0].IsWithinArea(r.d.anchorArea()) {
		t.Fatal("an enemy 8.5 m away is not near the Anchor")
	}
	r.c.Combat.SetPlayerPos(info.Point{X: 0, Y: 2 + 11.5})
	if r.enemies[0].IsWithinArea(r.d.anchorArea()) {
		t.Fatal("an enemy 11.5 m away is near the Anchor: the radius is 10")
	}
}

// Off field: the active character's Electro or Cryo attacks -> one coordinated hit per 1.5 s.
func TestDanicaCoordinatedHits(t *testing.T) {
	r := newRig(t, 0, 0)
	if got := r.instances(coordAbil); got != 0 {
		t.Fatal(got)
	}
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	r.tick(coordDelay + 1)
	if got := r.instances(coordAbil); got != 0 {
		t.Fatalf("%d coordinated hits with no Anchor", got)
	}

	r.summon()
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	r.tick(coordDelay + 1)
	if got := r.instances(coordAbil); got != 1 {
		t.Fatalf("%d coordinated hits after an Electro hit, want 1", got)
	}
	if atk := r.hits[coordAbil][0]; atk.Info.Element != attributes.Electro || atk.Info.ActorIndex != r.d.Index() {
		t.Errorf("coordinated hit %v by %v, want Danica's Electro", atk.Info.Element, atk.Info.ActorIndex)
	}
	// 1.5 s: nothing until 90 f after the first
	r.tick(87)
	r.partnerHit(attacks.AttackTagNormal, attributes.Cryo)
	r.tick(1)
	if got := r.instances(coordAbil); got != 1 {
		t.Fatalf("%d coordinated hits before 1.5 s, want 1", got)
	}
	r.tick(1)
	r.partnerHit(attacks.AttackTagNormal, attributes.Cryo)
	r.tick(coordDelay + 1)
	if got := r.instances(coordAbil); got != 2 {
		t.Fatalf("%d coordinated hits after a Cryo hit at 1.5 s, want 2", got)
	}

	r.tick(100)
	for _, tc := range []struct {
		name string
		tag  attacks.AttackTag
		ele  attributes.Element
	}{
		{"Pyro", attacks.AttackTagNormal, attributes.Pyro},
		{"Physical", attacks.AttackTagNormal, attributes.Physical},
		{"a reaction", attacks.AttackTagSuperconductDamage, attributes.Cryo},
	} {
		r.partnerHit(tc.tag, tc.ele)
		r.tick(coordDelay + 1)
		if got := r.instances(coordAbil); got != 2 {
			t.Fatalf("%v made a coordinated hit", tc.name)
		}
	}

	// on field: no coordinated hits
	r.bringOnField()
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.d.Index(), AttackTag: attacks.AttackTagNormal, Element: attributes.Electro}}
	r.c.Events.Emit(event.OnEnemyDamage, r.enemies[0], atk, 1.0, false)
	r.tick(coordDelay + 1)
	if got := r.instances(coordAbil); got != 2 {
		t.Fatal("a coordinated hit with Danica on field")
	}
}

// A benched member's hit is not the active character's.
func TestDanicaOffFieldMemberHitDoesNotCount(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.bringOnField()
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	r.tick(2)
	if r.instances(coordAbil) != 0 || r.d.excitement != 0 {
		t.Fatal("a benched member's hit counted")
	}
}

// ---- Will to Cleanse ------------------------------------------------------------------------

func TestDanicaWillToCleanseOffField(t *testing.T) {
	r := newRig(t, 0, 0)
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	if r.d.excitement != 0 {
		t.Fatal("Will to Cleanse with no Anchor")
	}
	r.summon()
	r.partnerHit(attacks.AttackTagNormal, attributes.Cryo)
	if r.d.excitement != 50 {
		t.Fatalf("Will to Cleanse %v after one hit, want 50", r.d.excitement)
	}
	// once every 0.1 s
	r.tick(5)
	r.partnerHit(attacks.AttackTagNormal, attributes.Cryo)
	if r.d.excitement != 50 {
		t.Fatalf("Will to Cleanse %v at +5 f, want 50", r.d.excitement)
	}
	r.tick(2) // the boundary frame follows gcsim's character-status clock
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	if r.d.excitement != 100 {
		t.Fatalf("Will to Cleanse %v at +7 f, want 100", r.d.excitement)
	}
	// capped
	r.tick(6)
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	if r.d.excitement != 100 {
		t.Fatalf("Will to Cleanse %v past the cap", r.d.excitement)
	}
}

func TestDanicaWillToCleansePerForm(t *testing.T) {
	// Cleaner form: only her own Anchor Normal Attacks
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.summon()
	r.useOnFieldE2(t)
	r.swapToPartner(t)
	r.partnerHit(attacks.AttackTagNormal, attributes.Electro)
	if r.d.excitement != 0 {
		t.Fatalf("Cleaner form gained %v from the active character", r.d.excitement)
	}

	// Royal Guard form: only the active character's hits
	r = newRig(t, 0, 0)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if r.d.form != formGuardian {
		t.Fatalf("form %v", r.d.form)
	}
	r.waitAnim(action.ActionAttack)
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	if r.d.excitement != 0 {
		t.Fatalf("Royal Guard form gained %v from her own Normal Attack", r.d.excitement)
	}
	r.swapToPartner(t)
	r.partnerHit(attacks.AttackTagNormal, attributes.Cryo)
	if r.d.excitement != 50 {
		t.Fatalf("Royal Guard form Will to Cleanse %v, want 50", r.d.excitement)
	}
}

// On field: +25 per Anchor Normal Attack hit, once per hit however many enemies it strikes.
func TestDanicaWillToCleanseOnFieldOncePerHit(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.summon()
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	if len(r.hits["Anchor Normal 0"]) != 2 {
		t.Fatalf("%d enemies hit, want both", len(r.hits["Anchor Normal 0"]))
	}
	if r.d.excitement != 25 {
		t.Fatalf("Will to Cleanse %v from one hit on two enemies, want 25", r.d.excitement)
	}
}

// Will to Cleanse needs the Anchor and is cleared with it.
func TestDanicaWillToCleanseNeedsTheAnchor(t *testing.T) {
	r := newRig(t, 0, 300)
	r.bringOnField()
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	if r.d.excitement != 0 {
		t.Fatalf("Will to Cleanse %v with no Anchor", r.d.excitement)
	}
	r.summon()
	r.d.excitement = 75
	r.tick(301)
	if r.d.excitement != 0 {
		t.Fatalf("Will to Cleanse %v after the Anchor ended, want 0", r.d.excitement)
	}
}

// ---- Normal Attacks ----------------------------------------------------------------------

func TestDanicaAnchorNormalsAreElectroAndCannotBeInfused(t *testing.T) {
	r := newRig(t, 0, 0)
	r.c.Player.AddWeaponInfuse(r.d.Index(), "test-hydro", attributes.Hydro, 6000, true, attacks.AttackTagNormal)
	r.bringOnField()

	// no Anchor: Physical, and an infusion applies
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	if h := r.hits["Normal 0"]; len(h) == 0 || h[0].Info.Element != attributes.Hydro {
		t.Fatalf("plain Normal Attack under an infusion: %+v", h)
	}

	// Anchor: Electro, not overridden, still Normal Attack DMG
	r.summon()
	r.d.ResetNormalCounter()
	r.waitAnim(action.ActionAttack)
	r.d.ResetNormalCounter()
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	h := r.hits["Anchor Normal 0"]
	if len(h) == 0 {
		t.Fatal("no Anchor Normal Attack hit")
	}
	if h[0].Info.Element != attributes.Electro || h[0].Info.AttackTag != attacks.AttackTagNormal {
		t.Fatalf("Anchor Normal Attack %v / %v, want Electro / Normal", h[0].Info.Element, h[0].Info.AttackTag)
	}
}

// Four slashes.
func TestDanicaFourHitString(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	for want := range 8 {
		if r.d.NormalCounter != want%4 {
			t.Fatalf("hit %d: counter %d", want, r.d.NormalCounter)
		}
		r.exec(t, action.ActionAttack)
	}
}

// The third stage hits twice: 74.9% x2, and its Anchor form 79.1% x2.
func TestDanicaThirdStageHitsTwice(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.d.NormalCounter = 2
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[2][1] + 10) // the second hit waits for the first one's hitlag
	if got := len(r.hits["Normal 2"]); got == 0 || got%2 != 0 {
		t.Fatalf("%d third-stage instances", got)
	}
	if got := r.hits["Normal 2"][0].Info.Mult; got != attackN3[9] {
		t.Fatalf("third stage row %v", got)
	}
	r = newRig(t, 0, 0)
	r.summon()
	r.bringOnField()
	r.d.NormalCounter = 2
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[2][1] + 10) // the second hit waits for the first one's hitlag
	hits := r.hits["Anchor Normal 2"]
	if len(hits) == 0 || hits[0].Info.Mult != skillAnchor3[9] || hits[0].Info.Element != attributes.Electro {
		t.Fatalf("anchor third stage %v", hits)
	}
	// once per stage: 25, however many instances
	if r.d.excitement != exciteOnField {
		t.Fatalf("Will to Cleanse %v after the third stage, want one gain", r.d.excitement)
	}
}

// An Anchor's own rows are on the SKILL talent: the Normal Attack level does not move them.
func TestDanicaAnchorRowsReadTheSkillLevel(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.bringOnField()
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	hits := r.hits["Anchor Normal 0"]
	if len(hits) == 0 || hits[0].Info.Mult != skillAnchor1[r.d.TalentLvlSkill()] {
		t.Fatalf("anchor row %v, want the Skill talent's", hits)
	}
}

// Gauges and attenuation tags: the Skill 1U with no tag; the Anchor attacks 1U under the standard
// NormalAttack tag; the Burst 1U, 0, 1U, 0, 1U with no tag.
func TestDanicaGaugesAndICDs(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.bringOnField()
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 1)
	h := r.hits[skillAbil]
	if len(h) == 0 || h[0].Info.Durability != 25 || h[0].Info.ICDTag != attacks.ICDTagNone {
		t.Fatalf("Skill hit %+v", h)
	}
	r.d.NormalCounter = 0
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[0][0] + 1)
	h = r.hits["Anchor Normal 0"]
	if len(h) == 0 || h[0].Info.Durability != 25 || h[0].Info.ICDTag != attacks.ICDTagNormalAttack ||
		h[0].Info.ICDGroup != attacks.ICDGroupDefault {
		t.Fatalf("Anchor hit %+v", h)
	}
	r = newRig(t, 0, 0)
	r.bringOnField()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.tick(burstFirstHitmark + 50 + 2)
	want := []float64{25, 0, 25, 0, 25}
	got := r.hits[burstAbil]
	for i, w := range want {
		// two enemies per hit
		if a := got[2*i]; float64(a.Info.Durability) != w || a.Info.ICDTag != attacks.ICDTagNone {
			t.Fatalf("Burst hit %d: gauge %v ICD %v, want %v", i, a.Info.Durability, a.Info.ICDTag, w)
		}
	}
}

// Particles: 5, once per 16 s, from the Skill's hit and Will to Protect's; never from
// Will to Purge's.
func TestDanicaParticlesEvery16s(t *testing.T) {
	count := func(r *rig) *float64 {
		n := new(float64)
		r.c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
			*n += args[0].(character.Particle).Num
		}, "test-particles")
		return n
	}
	r := newRig(t, 0, 7200)
	n := count(r)
	r.bringOnField()
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 200)
	if *n != 5 {
		t.Fatalf("%v particles from the Skill, want 5", *n)
	}
	// Will to Purge never drops, inside the gate or after it
	r.useOnFieldE2(t)
	r.tick(17 * 60)
	r.useOnFieldE2(t)
	r.tick(200)
	if *n != 5 {
		t.Fatalf("%v particles after two Will to Purge, want still the Skill's 5", *n)
	}

	// Will to Protect drops, under the same 16 s gate
	r = newRig(t, 0, 7200)
	n = count(r)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 200)
	if *n != 5 {
		t.Fatalf("%v particles from Will to Protect, want 5", *n)
	}
	// the plain Skill 14 s later is still inside the gate
	r.tick(14*60 - purgeHitmark - 200)
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 100)
	if *n != 5 {
		t.Fatalf("%v particles 14 s after the first, want still 5 (the gate is 16 s)", *n)
	}
	r.swapToPartner(t)
	r.tick(3 * 60)
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 200)
	if *n != 10 {
		t.Fatalf("%v particles after the gate, want 10", *n)
	}
}

// Will to Protect has a 16 s cooldown.
func TestDanicaEntryE2Cooldown(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if r.d.form != formGuardian {
		t.Fatal("setup: no Guardian form")
	}
	r.swapToPartner(t)
	r.d.excitement = excitementCap
	r.tick(60)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if got := r.instances(entryAbil + stellarText); got != 1 {
		t.Fatalf("%d Entry hits inside its cooldown, want the first only", got)
	}
	r.swapToPartner(t)
	r.tick(12 * 60)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if got := r.instances(entryAbil + stellarText); got != 1 {
		t.Fatalf("%d Entry hits inside 16 s of the first want still 1", got)
	}
	if !r.d.StatusIsActive(entryCDKey) || r.d.StatusExpiry(entryCDKey)-r.c.F > 2*60+30 {
		t.Fatalf("the cooldown has %d frames left about 14 s in, want under 2.5 s", r.d.StatusExpiry(entryCDKey)-r.c.F)
	}
	r.swapToPartner(t)
	r.tick(4 * 60)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if got := r.instances(entryAbil + stellarText); got != 2 {
		t.Fatalf("%d Entry hits after 16 s, want 2", got)
	}
}

// The Charged Attack: Cyclic and Final rows, at most 5 s of spins.
func TestDanicaChargedAttackRowsAndLimit(t *testing.T) {
	r := newRig(t, 0, 0)
	if got := r.d.chargeSpins(map[string]int{"spins": 100}); got != 300/chargeSpin {
		t.Fatalf("%d spins, want what fits in 5 s", got)
	}
	if got := r.d.ActionStam(action.ActionCharge, nil); !near(got, 40*float64(chargeSpin)/60) {
		t.Fatalf("Stamina %v", got)
	}
}

// ---- Will to Protect ------------------------------------------------------------------------

func TestDanicaEntryE2(t *testing.T) {
	r := newRig(t, 0, 900)
	r.summon()
	r.tick(100)
	before := r.d.anchorExpiry
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(0)
	if r.d.excitement != 0 {
		t.Fatalf("Will to Protect left %v Will to Cleanse", r.d.excitement)
	}
	// the animation holds the next action
	if !r.c.Player.IsAnimationLocked(action.ActionAttack) {
		t.Fatal("no animation lock on Will to Protect")
	}
	r.tick(purgeHitmark + 2)
	h := r.hits[entryAbil+stellarText]
	if len(h) != 2 { // one per enemy
		t.Fatalf("%d Will to Protect hits on two enemies", len(h))
	}
	ai := h[0].Info
	if ai.AttackTag != attacks.AttackTagDirectStellarConduct || ai.Element != attributes.Electro ||
		ai.Durability != 0 || ai.IgnoreDefPercent != 1 || ai.UseEM {
		t.Errorf("Will to Protect hit shape %+v", ai)
	}
	if r.d.form != formGuardian {
		t.Fatalf("form %v, want Guardian", r.d.form)
	}
	if r.d.anchorExpiry <= before {
		t.Fatal("Will to Protect did not refresh the Anchor")
	}
	if r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("no shield")
	}
}

func TestDanicaEntryE2NeedsFullWillToCleanseAndAnAnchor(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.d.excitement = 75
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if len(r.hits[entryAbil+stellarText]) != 0 || r.d.form != formNone {
		t.Fatal("Will to Protect below 100 Will to Cleanse")
	}

	r = newRig(t, 0, 0)
	r.d.excitement = excitementCap // cannot happen in play: the Anchor's end clears it
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if len(r.hits[entryAbil+stellarText]) != 0 {
		t.Fatal("Will to Protect with no Anchor at C0")
	}
}

// Cleaner form cannot use Will to Protect.
func TestDanicaEntryE2LockedInCombatForm(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.summon()
	r.useOnFieldE2(t)
	r.swapToPartner(t)
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if len(r.hits[entryAbil+stellarText]) != 0 {
		t.Fatal("Will to Protect in Cleaner form")
	}
	if r.d.form != formCombat {
		t.Fatalf("form %v, want Combat", r.d.form)
	}
}

// ---- Will to Purge -----------------------------------------------------------------------

func TestDanicaOnFieldE2ReplacesTheSkill(t *testing.T) {
	r := newRig(t, 0, 6000)
	r.bringOnField()
	r.summon()
	r.d.SetCD(action.ActionSkill, 6000)
	if ok, _ := r.d.ActionReady(action.ActionSkill, nil); ok {
		t.Fatal("the Skill is ready below 100 Will to Cleanse while on cooldown")
	}
	r.d.excitement = excitementCap
	if ok, _ := r.d.ActionReady(action.ActionSkill, nil); !ok {
		t.Fatal("Will to Purge is not ready at 100 Will to Cleanse")
	}
	r.exec(t, action.ActionSkill)
	if r.d.excitement != 0 {
		t.Fatalf("Will to Purge left %v Will to Cleanse", r.d.excitement)
	}
	r.tick(purgeHitmark + 2)
	h := r.hits[onFieldAbil+stellarText]
	if len(h) != 2 {
		t.Fatalf("%d Will to Purge hits on two enemies", len(h))
	}
	ai := h[0].Info
	if ai.AttackTag != attacks.AttackTagDirectStellarConduct || ai.Element != attributes.Electro || ai.Durability != 0 {
		t.Errorf("Will to Purge hit shape %+v", ai)
	}
	if r.d.form != formCombat {
		t.Fatalf("form %v, want Combat", r.d.form)
	}
}

// Royal Guard form cannot use Will to Purge.
func TestDanicaOnFieldE2LockedInGuardianForm(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.summon()
	r.d.enterForm(formGuardian)
	r.d.excitement = excitementCap
	if r.d.onFieldE2Ready() {
		t.Fatal("Will to Purge is ready in Royal Guard form")
	}
}

// Off field the Skill button is not hers: only the swap triggers E2.
func TestDanicaOnFieldE2NeedsHerOnField(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.d.excitement = excitementCap
	if r.d.onFieldE2Ready() {
		t.Fatal("Will to Purge is ready with her off field")
	}
}

// Five uses, then she exits the form and the Anchor is destroyed.
func TestDanicaFiveUseCap(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.bringOnField()
	r.summon()
	for i := 1; i <= 4; i++ {
		r.useOnFieldE2(t)
		if r.d.form != formCombat || !r.d.anchorLive() || r.d.combatUses != i {
			t.Fatalf("use %d: form %v anchor %v uses %d", i, r.d.form, r.d.anchorLive(), r.d.combatUses)
		}
	}
	r.useOnFieldE2(t)
	if r.d.form != formNone {
		t.Fatalf("form %v after five uses", r.d.form)
	}
	if r.d.anchorLive() {
		t.Fatal("the Anchor survived five uses")
	}
	if got := len(r.hits[onFieldAbil+stellarText]); got != 5*2 {
		t.Fatalf("%d hits on two enemies over five uses, want 10", got)
	}
	r.tick(1)
	if r.d.onFieldE2Ready() {
		t.Fatal("a sixth use is ready")
	}
}

// The skip is a level: +1 per Will to Purge, at most 3, and every string in the form starts past
// that many stages until the form ends.
func TestDanicaSkipHits(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.bringOnField()
	r.summon()
	names := []string{"Anchor Normal 0", "Anchor Normal 1", "Anchor Normal 2", "Anchor Normal 3"}
	for use, wantStart := range []int{1, 2, 3, 3} {
		r.useOnFieldE2(t)
		for string := range 2 {
			r.d.ResetNormalCounter()
			r.waitAnim(action.ActionAttack)
			r.d.ResetNormalCounter()
			r.exec(t, action.ActionAttack)
			r.tick(attackHitmarks[wantStart][0] + 1)
			if len(r.hits[names[wantStart]]) == 0 {
				t.Fatalf("use %d, string %d: did not start at stage %d", use+1, string+1, wantStart+1)
			}
			delete(r.hits, names[wantStart])
		}
		r.waitAnim(action.ActionSkill)
	}
	r.d.exitForm("test")
	if r.d.skipLevel != 0 {
		t.Fatal("the skip level outlived the form")
	}
}

// The Anchor's end exits the form; afterward the other form is open again.
func TestDanicaFormsLockUntilTheAnchorEnds(t *testing.T) {
	r := newRig(t, 0, 300)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if r.d.form != formGuardian {
		t.Fatalf("form %v", r.d.form)
	}
	r.d.excitement = excitementCap
	if r.d.onFieldE2Ready() {
		t.Fatal("Cleaner form opened while Royal Guard form holds")
	}
	r.tick(r.d.anchorExpiry - r.c.F)
	if r.d.form != formNone || r.d.anchorLive() {
		t.Fatalf("form %v anchor %v after the Anchor's end", r.d.form, r.d.anchorLive())
	}
	r.waitAnim(action.ActionSkill)
	r.summon()
	r.d.excitement = excitementCap
	if !r.d.onFieldE2Ready() {
		t.Fatal("Cleaner form did not open with the next Anchor")
	}
}

// "Using Danica's Elemental Skill again while her Storm Anchor is active will not refresh the
// existing Storm Anchor's duration": the Anchor's clock, her form and C2's stacks stay.
func TestDanicaSkillAgainDoesNotRefreshTheAnchor(t *testing.T) {
	r := newRig(t, 2, 0)
	r.bringOnField()
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 1)
	if !r.d.anchorLive() {
		t.Fatal("setup: no Anchor")
	}
	expiry := r.d.anchorExpiry
	r.d.enterForm(formGuardian)
	r.d.chorus[r.partner] = 3
	r.tick(18 * 60) // the Skill's cooldown; the Anchor has 25 s
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 1)
	if got := r.instances(skillAbil); got != 2 {
		t.Fatalf("%d Skill hits, want both", got)
	}
	if r.d.anchorExpiry != expiry {
		t.Fatalf("the Anchor's expiry moved from %d to %d on a second Skill", expiry, r.d.anchorExpiry)
	}
	if r.d.form != formGuardian {
		t.Fatalf("form %v after a second Skill, want it kept", r.d.form)
	}
	if r.d.chorus[r.partner] != 3 {
		t.Fatalf("Raise a Chorus %d after a second Skill, want it untouched", r.d.chorus[r.partner])
	}
	// the Anchor still ends on its first clock
	r.tick(expiry - r.c.F + 1)
	if r.d.anchorLive() || r.d.form != formNone {
		t.Fatalf("anchor %v form %v after the first Anchor's 25 s", r.d.anchorLive(), r.d.form)
	}
}

// On field with the Storm Anchor out "she cannot perform Charged or Plunging Attacks".
func TestDanicaNoChargedAttackWithTheAnchor(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.summon()
	if _, err := r.d.ChargeAttack(nil); err == nil {
		t.Fatal("a Charged Attack with the Anchor out was not refused")
	}
	r.c.Player.SetAirborne(player.AirborneXianyun)
	if _, err := r.d.HighPlungeAttack(nil); err == nil {
		t.Fatal("a Plunging Attack with the Anchor out was not refused")
	}
	r.d.endAnchor("test")
	if _, err := r.d.ChargeAttack(nil); err != nil {
		t.Fatalf("a Charged Attack with no Anchor: %v", err)
	}
}

// ---- the shield -------------------------------------------------------------------------------

// Royal Aegis: row % of her ATK (read when the form begins, A4's +20% already on) + the
// flat row, on the active character, 250% vs Electro, 25 s.
func TestDanicaShield(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	s := r.c.Player.Shields.Get(shield.DanicaSkill)
	if s == nil {
		t.Fatal("no shield")
	}
	want := 4.202496*r.d.TotalAtk() + 3220.4138 // 420.2% ATK + 3220.4 at Lv10 (the row)
	if !near(s.CurrentHP(), want) {
		t.Errorf("shield %v, want %v", s.CurrentHP(), want)
	}
	if !near(s.ShieldStrength(attributes.Electro, 0), 2.5*want) {
		t.Errorf("vs Electro %v, want 250%%", s.ShieldStrength(attributes.Electro, 0))
	}
	if !near(s.ShieldStrength(attributes.Pyro, 0), want) {
		t.Errorf("vs Pyro %v, want 100%%", s.ShieldStrength(attributes.Pyro, 0))
	}
	if s.ShieldTarget() != -1 {
		t.Errorf("target %v, want the active character", s.ShieldTarget())
	}
	// it lasts the form's 25 s, and no longer
	r.tick(r.d.formSrc + 25*60 - r.c.F - 1)
	if r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("the shield ended before the form")
	}
	r.tick(3)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("the shield outlived the form")
	}
}

// ---- the Burst ------------------------------------------------------------------------------

// The Burst's five hits land 0, 0.1, 0.2, 0.4 and 0.84 s after the first, radius 7; in
// Radiance the first and fifth also deal Stellar-Conduct reaction DMG.
func TestDanicaBurstFiveHitsAndRadiance(t *testing.T) {
	last := func(r *rig) int { return burstFirstHitmark + 50 + 2 }
	// out of Radiance: five hits, no Stellar-Conduct
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.tick(last(r))
	if got := len(r.hits[burstAbil]); got != 5*2 {
		t.Fatalf("%d Burst hits on two enemies, want 10", got)
	}
	if got := len(r.hits[burstAbil+stellarText]); got != 0 {
		t.Fatalf("%d Stellar-Conduct hits out of Radiance", got)
	}
	first := r.hits[burstAbil][0].SourceFrame
	for i, w := range []int{0, 6, 12, 24, 50} {
		if got := r.hits[burstAbil][2*i].SourceFrame - first; got != w {
			t.Fatalf("Burst hit %d lands %d f after the first, want %d", i+1, got, w)
		}
	}
	// two big hits and three small
	mults := []float64{}
	for i := 0; i < 10; i += 2 {
		mults = append(mults, r.hits[burstAbil][i].Info.Mult)
	}
	if mults[0] != burstB1[9] || mults[1] != burstB234[9] || mults[3] != burstB234[9] || mults[4] != burstB5[9] {
		t.Fatalf("Burst rows %v", mults)
	}

	// in Radiance: the first and fifth ALSO deal Stellar-Conduct reaction DMG
	r = newRig(t, 0, 0)
	r.bringOnField()
	r.radiance()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.tick(last(r))
	if got := len(r.hits[burstAbil]); got != 5*2 {
		t.Fatalf("%d Burst hits in Radiance, want 10", got)
	}
	sc := r.hits[burstAbil+stellarText]
	if len(sc) != 2*2 {
		t.Fatalf("%d Stellar-Conduct hits in Radiance, want hits 1 and 5 on two enemies", len(sc))
	}
	if got := sc[len(sc)-1].SourceFrame - sc[0].SourceFrame; got != 50 {
		t.Fatalf("the two Stellar-Conduct hits are %d f apart, want 50", got)
	}
	if sc[0].Info.Mult != burstB1Sc[9] || sc[len(sc)-1].Info.Mult != burstB5Sc[9] {
		t.Fatalf("Stellar rows %v, %v", sc[0].Info.Mult, sc[len(sc)-1].Info.Mult)
	}
	ai := sc[0].Info
	if ai.AttackTag != attacks.AttackTagDirectStellarConduct || ai.Element != attributes.Electro {
		t.Errorf("Burst Stellar-Conduct hit shape %+v", ai)
	}
}

// The Royal Guard enhancement is flat: each member's ATK + 10% of her ATK, at most +400 at Lv10,
// read once at the attach, for the Burst's 20s in the form and Radiance. Leaving the form ends the
// window. C1 doubles ratio and cap.
func TestDanicaGuardianEnhancement(t *testing.T) {
	anchorDur := 6000
	// no Radiance: nothing
	r := newRig(t, 0, anchorDur)
	partner := r.c.Player.ByIndex(r.partner)
	base := partner.Stat(attributes.ATK)
	r.bringOnField()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.summon()
	r.d.enterForm(formGuardian)
	r.tick(12)
	if got := partner.Stat(attributes.ATK) - base; got != 0 {
		t.Fatalf("party ATK +%v outside Radiance", got)
	}

	r = newRig(t, 0, anchorDur)
	partner = r.c.Player.ByIndex(r.partner)
	base = partner.Stat(attributes.ATK)
	r.radiance()
	r.bringOnField()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	if got := partner.Stat(attributes.ATK) - base; got != 0 {
		t.Fatalf("party ATK %v with no form", got)
	}
	if got := r.d.windowUntil - r.c.F; got != 20*60 {
		t.Fatalf("window %d frames, want 20 s", got)
	}
	r.tick(10)
	r.summon()
	r.d.enterForm(formGuardian) // entered after the Burst: enhanced
	atk := r.d.TotalAtk() - r.d.guardATK
	want := min(0.10*atk, 400.0)
	if want <= 0 || want >= 400 {
		t.Fatalf("setup: the uncapped case needs 0 < %v < 400", want)
	}
	if got := partner.Stat(attributes.ATK) - base; !near(got, want) {
		t.Fatalf("partner ATK +%v, want 10%% of %v = %v", got, atk, want)
	}
	if got := r.d.Stat(attributes.ATK); got < want-1e-9 {
		t.Fatalf("Danica's own flat ATK %v, want the party buff on her too", got)
	}
	// a snapshot: her ATK rising later does not move the add
	huge := make([]float64, attributes.EndStatType)
	huge[attributes.ATKP] = 100
	addHuge := func(r *rig) {
		r.d.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("test-huge-atk", -1),
			AffectedStat: attributes.ATKP,
			Amount:       func() []float64 { return huge },
		})
	}
	addHuge(r)
	r.tick(12)
	if got := partner.Stat(attributes.ATK) - base; !near(got, want) {
		t.Fatalf("partner ATK +%v after her ATK rose, want the attach's %v", got, want)
	}
	// leaving the form ends the add and the window; a new form in the same 20 s is not enhanced
	r.d.exitForm("test")
	if got := partner.Stat(attributes.ATK) - base; got != 0 {
		t.Fatalf("party ATK +%v after the form ended", got)
	}
	r.d.enterForm(formGuardian)
	r.tick(12)
	if got := partner.Stat(attributes.ATK) - base; got != 0 {
		t.Fatalf("party ATK +%v from a second form in the same 20 s", got)
	}

	// the cap: a huge ATK at the attach stops at +400; and the 20 s end it
	r = newRig(t, 0, anchorDur)
	partner = r.c.Player.ByIndex(r.partner)
	base = partner.Stat(attributes.ATK)
	r.radiance()
	addHuge(r)
	r.summon()
	r.d.enterForm(formGuardian)
	r.bringOnField()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	if got := partner.Stat(attributes.ATK) - base; !near(got, 400) {
		t.Fatalf("partner ATK +%v at a huge ATK, want the row's 400", got)
	}
	r.tick(20*60 + enhanceTick)
	if got := partner.Stat(attributes.ATK) - base; got != 0 {
		t.Fatalf("party ATK +%v after the 20 s", got)
	}

	// C1: twice the ratio and twice the maximum
	r = newRig(t, 1, anchorDur)
	partner = r.c.Player.ByIndex(r.partner)
	base = partner.Stat(attributes.ATK)
	r.radiance()
	r.summon()
	r.d.enterForm(formGuardian)
	r.bringOnField()
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	atk = r.d.TotalAtk() - r.d.guardATK
	if got, want := partner.Stat(attributes.ATK)-base, min(0.10*2.0*atk, 800.0); !near(got, want) {
		t.Fatalf("C1 partner ATK +%v, want %v", got, want)
	}
}

// The Cleaner enhancement: in Radiance, Will to Cleanse is refilled once per Burst and Will to
// Purge's base is multiplied by 1 + the row (70.3% at Lv10; x2.2 at C1), not a reaction bonus.
func TestDanicaCombatEnhancement(t *testing.T) {
	onField := info.AttackInfo{Abil: onFieldAbil + stellarText, AttackTag: attacks.AttackTagDirectStellarConduct}
	anchorDur := 6000
	lastMult := func(r *rig) float64 {
		h := r.hits[onFieldAbil+stellarText]
		return h[len(h)-1].Info.Mult
	}
	// outside Radiance: no refill, no bonus
	r := newRig(t, 0, anchorDur)
	r.bringOnField()
	r.summon()
	r.useOnFieldE2(t)
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.tick(12)
	if r.d.excitement != 0 {
		t.Fatalf("Will to Cleanse %v refilled outside Radiance", r.d.excitement)
	}
	r.useOnFieldE2(t)
	if got := lastMult(r); !near(got, skillOnfield[9]) {
		t.Fatalf("Will to Purge x%v outside Radiance, want the row %v", got, skillOnfield[9])
	}

	r = newRig(t, 0, anchorDur)
	r.bringOnField()
	r.radiance()
	r.summon()
	r.useOnFieldE2(t)
	if r.d.excitement != 0 || !near(lastMult(r), skillOnfield[9]) {
		t.Fatal("setup")
	}
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	if r.d.excitement != excitementCap {
		t.Fatalf("Will to Cleanse %v, want all restored at once", r.d.excitement)
	}
	r.exec(t, action.ActionSkill)
	r.tick(purgeHitmark + 2)
	if got, want := lastMult(r), skillOnfield[9]*(1+0.70272); !near(got, want) {
		t.Fatalf("enhanced Will to Purge x%v, want the row x 1.703 = %v", got, want)
	}
	if got := r.d.ReactBonus(onField); got != 0 {
		t.Fatalf("a reaction bonus of %v: the enhancement is a multiplier on the hit", got)
	}
	// once per Burst
	if r.d.excitement != 0 {
		t.Fatal("setup: the press spends it")
	}
	r.tick(12)
	if r.d.excitement != 0 {
		t.Fatal("refilled twice for one Burst")
	}

	// C1: +120%
	r = newRig(t, 1, anchorDur)
	r.bringOnField()
	r.radiance()
	r.summon()
	r.useOnFieldE2(t)
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.exec(t, action.ActionSkill)
	r.tick(purgeHitmark + 2)
	if got, want := lastMult(r), skillOnfield[9]*(1+0.70272*2.2); !near(got, want) {
		t.Fatalf("C1 enhanced Will to Purge x%v, want %v", got, want)
	}
}

// ---- passives ----------------------------------------------------------------------------------

// damageOf runs a fixed test hit and returns its damage (no crit: CR is off in the rig).
func (r *rig) damageOf(ele attributes.Element) float64 {
	abil := "test " + ele.String()
	delete(r.dmg, abil)
	r.c.QueueAttack(info.AttackInfo{
		ActorIndex: r.d.Index(), Abil: abil, AttackTag: attacks.AttackTagNormal,
		ICDTag: attacks.ICDTagNone, ICDGroup: attacks.ICDGroupDefault, Element: ele, Durability: 0, Mult: 1,
	}, info.AttackPattern{Shape: info.NewCircle(info.Point{X: 0, Y: 2}, 0.5, info.DefaultDirection(), 360)}, 0, 1)
	r.tick(2)
	return r.dmg[abil][0]
}

func TestDanicaA1Shred(t *testing.T) {
	// resist 0 in the rig: -15% RES multiplies by 1 + 0.15 / 2, -30% by 1 + 0.30 / 2
	r := newRig(t, 0, 0)
	baseE := r.damageOf(attributes.Electro)
	baseC := r.damageOf(attributes.Cryo)
	r.summon()
	if got := r.damageOf(attributes.Electro) / baseE; !near(got, 1.075) {
		t.Errorf("Electro near the Anchor x%v, want RES -15%%", got)
	}
	if got := r.damageOf(attributes.Cryo) / baseC; !near(got, 1) {
		t.Errorf("Cryo near the Anchor out of Radiance x%v, want no shred", got)
	}
	r.radiance()
	if got := r.damageOf(attributes.Electro) / baseE; !near(got, 1.15) {
		t.Errorf("Electro in Radiance x%v, want RES -30%%", got)
	}
	if got := r.damageOf(attributes.Cryo) / baseC; !near(got, 1.15) {
		t.Errorf("Cryo in Radiance x%v, want RES -30%%", got)
	}
	// out of range of the Anchor: nothing
	r.c.Combat.SetPlayerPos(info.Point{X: 0, Y: 100})
	if got := r.damageOf(attributes.Electro) / baseE; !near(got, 1) {
		t.Errorf("Electro far from the Anchor x%v, want no shred", got)
	}
}

func TestDanicaA4Stacks(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.summon()
	base := r.d.Stat(attributes.ATKP)
	for i := 1; i <= 4; i++ {
		r.d.DeleteStatus(entryCDKey) // its cooldown is another test's
		r.d.excitement = excitementCap
		r.swapToDanica(t)
		r.tick(purgeHitmark + 2)
		want := 0.2 // the three stacks are the Cleaner effects'; this is one +20%
		if got := r.d.Stat(attributes.ATKP) - base; !near(got, want) {
			t.Fatalf("Entry use %d: ATK +%v, want +%v", i, got, want)
		}
		r.swapToPartner(t)
	}
	r.d.endAnchor("test")
	if got := r.d.Stat(attributes.ATKP) - base; got != 0 {
		t.Fatalf("ATK +%v after the form ended", got)
	}

	r = newRig(t, 0, 7200)
	r.bringOnField()
	r.summon()
	baseSpd := r.d.Stat(attributes.AtkSpd)
	for i := 1; i <= 4; i++ {
		r.useOnFieldE2(t)
		stacks := min(i, 3)
		if got := r.d.Stat(attributes.AtkSpd) - baseSpd; !near(got, 0.2*float64(stacks)) {
			t.Fatalf("On-field use %d: ATK SPD +%v", i, got)
		}
		// +25 plus 25 per stack per hit
		r.d.excitement = 0
		r.d.ResetNormalCounter()
		r.waitAnim(action.ActionAttack)
		r.d.ResetNormalCounter()
		r.exec(t, action.ActionAttack)
		for r.d.excitement == 0 {
			r.tick(1)
		}
		want := min(25+25*float64(stacks), excitementCap)
		if r.d.excitement != want {
			t.Fatalf("On-field use %d: Will to Cleanse %v from one hit, want %v", i, r.d.excitement, want)
		}
		r.waitAnim(action.ActionSkill)
	}
	r.d.endAnchor("test")
	if got := r.d.Stat(attributes.AtkSpd) - baseSpd; got != 0 {
		t.Fatalf("ATK SPD +%v after the form ended", got)
	}
}

// Below ascension 4 there is no A4, below ascension 1 no A1.
func TestDanicaPassivesNeedAscension(t *testing.T) {
	registerOnce.Do(func() {
		testhelper.RegisterTestCharacter()
		testhelper.RegisterTestWeapon()
	})
	c, _ := core.New(core.Opt{Seed: 1})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	prof := testhelper.DefaultProfile(keys.Danica, testhelper.TestWeaponKey)
	prof.Weapon.Refine = 1
	prof.Base.Level = 20
	prof.Base.MaxLevel = 20
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	d := c.Player.ByIndex(idx).Character.(*char)
	d.a4AddStack()
	if d.a4Stacks != 0 {
		t.Fatal("A2 stack at ascension 0")
	}
}

func TestDanicaStellarTalent(t *testing.T) {
	r := newRig(t, 0, 0)
	if r.c.Flags.Custom[reactable.StellarConductEnableKey] != 1 {
		t.Fatal("she does not enable Stellar-Conduct")
	}

	// 0.7% per 100 of her ATK, additive with what is already there
	want := r.d.TotalAtk() / 100 * 0.007
	if want >= 0.14 {
		t.Fatalf("rig ATK %v is past the cap", r.d.TotalAtk())
	}
	sc := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct, BaseDmgBonus: 0.05}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], sc)
	if !near(sc.Info.BaseDmgBonus, 0.05+want) {
		t.Errorf("Base bonus %v, want 0.05 + %v", sc.Info.BaseDmgBonus, want)
	}
	// only Stellar-Conduct, not Stellar Swirl
	sw := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarSwirl}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], sw)
	if sw.Info.BaseDmgBonus != 0 {
		t.Errorf("Stellar Swirl took the bonus: %v", sw.Info.BaseDmgBonus)
	}
}

func TestDanicaStellarTalentCap(t *testing.T) {
	registerOnce.Do(func() {
		testhelper.RegisterTestCharacter()
		testhelper.RegisterTestWeapon()
	})
	c, _ := core.New(core.Opt{Seed: 1})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	e := enemy.New(c, info.EnemyProfile{Level: 100, Resist: make(map[attributes.Element]float64), Pos: info.Coord{Y: 2, R: 1}})
	c.Combat.AddEnemy(e)
	prof := testhelper.DefaultProfile(keys.Danica, testhelper.TestWeaponKey)
	prof.Weapon.Refine = 1
	prof.Stats[attributes.ATK] = 5000
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	sc := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: idx, AttackTag: attacks.AttackTagDirectStellarConduct}}
	c.Events.Emit(event.OnEnemyHit, e, sc)
	if !near(sc.Info.BaseDmgBonus, 0.14) {
		t.Errorf("Base bonus at 5000+ ATK %v, want the 14%% cap", sc.Info.BaseDmgBonus)
	}
}

// A real Superconduct with her in the party makes the ordinary Polestar Field.
func TestDanicaRealSuperconductMakesAField(t *testing.T) {
	r := newRig(t, 0, 0)
	for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro} {
		r.c.QueueAttack(info.AttackInfo{
			ActorIndex: r.d.Index(), Abil: "test " + ele.String(), AttackTag: attacks.AttackTagNone,
			ICDTag: attacks.ICDTagNone, ICDGroup: attacks.ICDGroupDefault, Element: ele, Durability: 25,
		}, info.AttackPattern{Shape: info.NewCircle(info.Point{X: 0, Y: 2}, 0.5, info.DefaultDirection(), 360)}, 0, 0)
		r.tick(2)
	}
	fields := 0
	for _, g := range r.c.Combat.Gadgets() {
		if _, ok := g.(*reactable.PolestarField); ok {
			fields++
		}
	}
	if fields != 1 {
		t.Fatalf("%d Polestar Fields after a Superconduct, want 1", fields)
	}
	if !r.d.inRadiance() {
		t.Fatal("she is not in Radiance inside the field")
	}
}

// ---- constellations -----------------------------------------------------------------------------

func TestDanicaC1Energy(t *testing.T) {
	r := newRig(t, 1, 7200)
	r.bringOnField()
	r.summon()
	r.d.Energy = 0
	r.useOnFieldE2(t)
	if r.d.Energy != 20 {
		t.Fatalf("Energy %v after Will to Purge, want 20", r.d.Energy)
	}
	r.useOnFieldE2(t)
	if r.d.Energy != 20 {
		t.Fatalf("Energy %v inside 14 s, want 20", r.d.Energy)
	}
	r.tick(14 * 60)
	r.useOnFieldE2(t)
	if r.d.Energy != 40 {
		t.Fatalf("Energy %v after 14 s, want 40", r.d.Energy)
	}

	r = newRig(t, 0, 0)
	r.bringOnField()
	r.summon()
	r.d.Energy = 0
	r.useOnFieldE2(t)
	if r.d.Energy != 0 {
		t.Fatalf("Energy %v at C0", r.d.Energy)
	}
}

func (r *rig) stellarHitBy(actor int) *info.AttackEvent {
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, Abil: "test", AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], atk)
	return atk
}

// C2 Raise a Chorus: 10 stacks each; a member's Stellar-Conduct hit spends 1 for +80% of her ATK.
// She in Cleaner form needs 2, spends 2, for +500% of her ATK.
func TestDanicaC2RaiseAChorus(t *testing.T) {
	r := newRig(t, 2, 7200)
	if r.d.chorus[r.partner] != 0 {
		t.Fatal("Raise a Chorus before any Anchor")
	}
	r.summon()
	if r.d.chorus[r.partner] != 10 || r.d.chorus[r.d.Index()] != 10 {
		t.Fatalf("Raise a Chorus %v, want 10 each", r.d.chorus)
	}
	atkV := r.d.TotalAtk()

	for i := 1; i <= 6; i++ {
		atk := r.stellarHitBy(r.partner)
		if !near(atk.Info.FlatDmg, 0.8*atkV) {
			t.Fatalf("hit %d: add %v, want 80%% of her ATK %v", i, atk.Info.FlatDmg, atkV)
		}
	}
	if r.d.chorus[r.partner] != 4 {
		t.Fatalf("partner's stacks %d after six hits, want 4", r.d.chorus[r.partner])
	}

	// outside Cleaner form her own hit is an ordinary 1 stack at 80%
	atk := r.stellarHitBy(r.d.Index())
	if !near(atk.Info.FlatDmg, 0.8*atkV) || r.d.chorus[r.d.Index()] != 9 {
		t.Fatalf("own hit out of form: add %v, stacks %d", atk.Info.FlatDmg, r.d.chorus[r.d.Index()])
	}

	// in Cleaner form: 2 stacks, +500% of her ATK for the hit
	r.d.enterForm(formCombat)
	atkV = r.d.TotalAtk()
	atk = r.stellarHitBy(r.d.Index())
	if !near(atk.Info.FlatDmg, 5*atkV) || r.d.chorus[r.d.Index()] != 7 {
		t.Fatalf("own hit in Cleaner form: add %v, want 500%% of %v; stacks %d, want 7", atk.Info.FlatDmg, atkV, r.d.chorus[r.d.Index()])
	}
	// with one stack left: the test is "at least 2", so nothing is added and nothing spent
	r.d.chorus[r.d.Index()] = 1
	atk = r.stellarHitBy(r.d.Index())
	if atk.Info.FlatDmg != 0 || r.d.chorus[r.d.Index()] != 1 {
		t.Fatalf("own hit on one stack: add %v, stacks %d, want 0 and 1", atk.Info.FlatDmg, r.d.chorus[r.d.Index()])
	}
	// a teammate's hit in Cleaner form stays 1 at 80%
	atk = r.stellarHitBy(r.partner)
	if !near(atk.Info.FlatDmg, 0.8*atkV) {
		t.Fatalf("teammate in Cleaner form: add %v", atk.Info.FlatDmg)
	}

	// another kind of hit consumes nothing
	before := r.d.chorus[r.partner]
	plain := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagNormal}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], plain)
	if plain.Info.FlatDmg != 0 || r.d.chorus[r.partner] != before {
		t.Fatal("a plain hit took Raise a Chorus")
	}

	// refreshing the Anchor resets the stacks
	r.d.refreshAnchor()
	if r.d.chorus[r.partner] != 10 || r.d.chorus[r.d.Index()] != 10 {
		t.Fatalf("Raise a Chorus %v after a refresh, want 10 each", r.d.chorus)
	}
}

func TestDanicaChorusNeedsC2(t *testing.T) {
	r := newRig(t, 1, 0)
	r.summon()
	if atk := r.stellarHitBy(r.partner); atk.Info.FlatDmg != 0 {
		t.Fatalf("Raise a Chorus at C1: add %v", atk.Info.FlatDmg)
	}
}

// C2 at combat entry: the first switch to her fires Will to Protect with no Will to Cleanse or
// Anchor, then 6s of Cleansing Edict, in which the held Normal Attack is Will to Purge at 150%.
func TestDanicaC2CombatEntry(t *testing.T) {
	// she opens on field: nothing fires, the Skill is the Skill
	r := newRig(t, 2, 0)
	r.bringOnField()
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 2)
	if r.instances(skillAbil) != 1 || r.instances(entryAbil+stellarText) != 0 {
		t.Fatal("on field at the start: the first Skill was not the plain Skill")
	}
	if err := r.c.Player.Exec(action.ActionAttack, keys.Danica, map[string]int{"hold": 1}); err == nil {
		t.Fatal("attack[hold=1] outside Cleansing Edict was not refused")
	}

	// C1 does not have it
	r = newRig(t, 1, 0)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if r.instances(entryAbil+stellarText) != 0 {
		t.Fatal("the combat-entry Will to Protect at C1")
	}

	r = newRig(t, 2, 0)
	r.swapToDanica(t)
	r.tick(1)
	if !r.d.anchorLive() || r.d.form != formGuardian || !r.d.edictLive() || r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatalf("after the switch: anchor %v form %v edict %v", r.d.anchorLive(), r.d.form, r.d.edictLive())
	}
	if got := r.d.anchorExpiry - r.d.anchorSrc; got != 25*60 {
		t.Fatalf("the Anchor it brings lasts %d f, want 25 s", got)
	}
	if !r.d.StatusIsActive(entryCDKey) {
		t.Fatal("Will to Protect's cooldown did not start")
	}
	r.tick(purgeHitmark + 1)
	if r.instances(entryAbil+stellarText) != 1 {
		t.Fatal("no Will to Protect hit")
	}
	r.d.chorus[r.partner] = 2
	r.waitAnim(action.ActionAttack)
	if err := r.c.Player.Exec(action.ActionAttack, keys.Danica, map[string]int{"hold": 1}); err != nil {
		t.Fatal(err)
	}
	if r.d.form != formCombat || r.d.edictLive() {
		t.Fatalf("form %v edict %v at the held attack", r.d.form, r.d.edictLive())
	}
	r.tick(purgeHitmark + 2)
	hits := r.hits[onFieldAbil+stellarText]
	if len(hits) == 0 || !near(hits[0].Info.Mult, 1.5*skillOnfield[9]) {
		t.Fatalf("the Edict's Will to Purge: %d hits, want one at 150%% of the row", len(hits))
	}
	if r.d.combatUses != 1 {
		t.Fatalf("uses %d after the held attack", r.d.combatUses)
	}
	if r.d.chorus[r.partner] != 10 {
		t.Fatalf("Raise a Chorus %d after the held attack, want reset to 10", r.d.chorus[r.partner])
	}
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("the Royal Aegis outlived Royal Guard form")
	}
	// once per fight
	r.d.endAnchor("test")
	r.d.DeleteStatus(entryCDKey)
	r.swapToPartner(t)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	if r.instances(entryAbil+stellarText) != 1 {
		t.Fatal("a second combat-entry Will to Protect in one fight")
	}

	// leaving the field removes the Edict
	r = newRig(t, 2, 0)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	r.swapToPartner(t)
	r.swapToDanica(t)
	if r.d.edictLive() {
		t.Fatal("Cleansing Edict survived leaving the field")
	}
}

func TestDanicaC4Energy(t *testing.T) {
	r := newRig(t, 4, 7200)
	partner := r.c.Player.ByIndex(r.partner)
	dan := r.c.Player.ByIndex(r.d.Index())
	land := func() {
		atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, Abil: "test", AttackTag: attacks.AttackTagDirectStellarConduct}}
		r.c.Events.Emit(event.OnEnemyDamage, r.enemies[0], atk, 1.0, false)
	}
	r.summon()
	dan.Energy = 0
	partner.Energy = 0

	// no shield: nothing
	land()
	if dan.Energy != 0 {
		t.Fatalf("Energy %v with no shield", dan.Energy)
	}

	// shielded active character: the OTHER members regain 3, once per 3.5 s
	r.d.enterForm(formGuardian)
	r.d.genShield(0)
	land()
	if dan.Energy != 3 || partner.Energy != 0 {
		t.Fatalf("Danica %v partner %v, want 3 and 0 (the active character regains none)", dan.Energy, partner.Energy)
	}
	r.tick(209)
	land()
	if dan.Energy != 3 {
		t.Fatalf("Energy %v inside 3.5 s", dan.Energy)
	}
	r.tick(2)
	land()
	if dan.Energy != 6 {
		t.Fatalf("Energy %v after 3.5 s", dan.Energy)
	}

	// a plain hit gives nothing
	r.tick(220)
	plain := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, Abil: "test", AttackTag: attacks.AttackTagNormal}}
	r.c.Events.Emit(event.OnEnemyDamage, r.enemies[0], plain, 1.0, false)
	if dan.Energy != 6 {
		t.Fatalf("Energy %v from a plain hit", dan.Energy)
	}
}

// C4 also shields on entering Cleaner form; leaving the field destroys it, not the Royal Guard one.
func TestDanicaC4CombatShield(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.bringOnField()
	r.summon()
	r.useOnFieldE2(t)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("a Cleaner form shield at C0")
	}

	r = newRig(t, 4, 7200)
	r.bringOnField()
	r.summon()
	r.useOnFieldE2(t)
	if r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("no Cleaner form shield at C4")
	}
	first := r.c.Player.Shields.Get(shield.DanicaSkill)
	r.waitAnim(action.ActionSkill)
	r.useOnFieldE2(t)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != first {
		t.Fatal("a second Will to Purge made a new shield: only entering the form does")
	}
	r.swapToPartner(t)
	r.tick(2)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("the Cleaner form shield survived her leaving the field")
	}

	r = newRig(t, 4, 7200)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(purgeHitmark + 2)
	r.swapToPartner(t)
	r.tick(2)
	if r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("leaving the field destroyed the Royal Guard shield")
	}
}

func TestDanicaC6Elevation(t *testing.T) {
	r := newRig(t, 6, 0)
	if atk := r.stellarHitBy(r.partner); atk.Info.Elevation != 0 {
		t.Fatal("Elevation with no Anchor")
	}
	r.summon()
	if atk := r.stellarHitBy(r.partner); !near(atk.Info.Elevation, 0.15) {
		t.Fatalf("Elevation %v, want 15%%", atk.Info.Elevation)
	}
	plain := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagNormal}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], plain)
	if plain.Info.Elevation != 0 {
		t.Fatal("a plain hit took C6's Elevation")
	}
	r = newRig(t, 5, 0)
	r.summon()
	if atk := r.stellarHitBy(r.partner); atk.Info.Elevation != 0 {
		t.Fatal("Elevation at C5")
	}
}

// C6's form lines: Guardian, the active character's Stellar-Conduct DMG +10% per 1000 of her ATK,
// at most 40%; Combat, Will to Purge CRIT Rate +2.5% and CRIT DMG +25% per 500, at most 10% and
// 100%.
func TestDanicaC6FormLines(t *testing.T) {
	sc := info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct}
	r := newRig(t, 6, 6000)
	r.summon()
	partner := r.c.Player.ByIndex(r.partner)
	if got := partner.ReactBonus(sc); got != 0 {
		t.Fatalf("bonus %v with no form", got)
	}
	r.d.enterForm(formGuardian)
	want := min(r.d.TotalAtk()/1000*0.1, 0.4)
	if got := partner.ReactBonus(sc); !near(got, want) {
		t.Fatalf("Guardian bonus %v, want %v", got, want)
	}
	if got := r.d.ReactBonus(sc); got != 0 {
		t.Fatalf("an off-field member took it: %v", got)
	}
	r.d.exitForm("test")

	r.summon()
	r.d.enterForm(formCombat)
	atk := &info.AttackEvent{Info: info.AttackInfo{
		ActorIndex: r.d.Index(), Abil: onFieldAbil + stellarText, AttackTag: attacks.AttackTagDirectStellarConduct,
	}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemies[0], atk)
	steps := r.d.TotalAtk() / 500
	if got, want := atk.Snapshot.Stats[attributes.CR], min(steps*0.025, 0.1); !near(got, want) {
		t.Fatalf("CR +%v, want %v", got, want)
	}
	if got, want := atk.Snapshot.Stats[attributes.CD], min(steps*0.25, 1); !near(got, want) {
		t.Fatalf("CD +%v, want %v", got, want)
	}
	if !near(atk.Info.Elevation, 0.15) {
		t.Fatalf("Elevation %v", atk.Info.Elevation)
	}
}

// C3 raises the Burst, C5 the Skill.
func TestDanicaConsTalents(t *testing.T) {
	r := newRig(t, 0, 0)
	if r.d.BurstCon != 3 || r.d.SkillCon != 5 {
		t.Fatalf("Burst %v Skill %v, want 3 and 5", r.d.BurstCon, r.d.SkillCon)
	}
}

// The 1 stack add scales with neither the row nor the base bonus.
func TestDanicaChorusLandsThroughTheDirectPath(t *testing.T) {
	r := newRig(t, 2, 7200)
	r.summon()
	r.c.QueueAttack(
		r.d.stellarHit("zero row", 0),
		info.AttackPattern{Shape: info.NewCircle(info.Point{X: 0, Y: 2}, 0.5, info.DefaultDirection(), 360)},
		0, 1,
	)
	r.tick(2)
	got := r.dmg["zero row"+stellarText]
	if len(got) != 2 || got[0] <= 0 {
		t.Fatalf("a zero-multiplier Stellar hit on two enemies with Raise a Chorus dealt %v, want only the add on each", got)
	}
	// a stack is spent per enemy hit
	if r.d.chorus[r.d.Index()] != 10-2 {
		t.Fatalf("Raise a Chorus %d after a hit on two enemies, want 8", r.d.chorus[r.d.Index()])
	}
	// at RES -15% (A1, near the Anchor), with DEF ignored: 80% of her ATK x 1.075, no crit
	if want := r.d.TotalAtk() * 0.8 * 1.075; !near(got[0], want) {
		t.Fatalf("damage %v, want the flat add %v", got[0], want)
	}
}

// enterForm puts her in a form directly, as the E2 moves do (tests only).
func (c *char) enterForm(f form) {
	if f == formGuardian {
		c.enterGuardian()
		return
	}
	c.enterCombat()
}

// The state changes come before the hit: at the press she is already in the form, Will
// to Cleanse is 0, and the hit lands in that form.
func TestDanicaFormBeginsBeforeTheHit(t *testing.T) {
	r := newRig(t, 0, 7200)
	r.summon()
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(1)
	if r.d.form != formGuardian || r.d.excitement != 0 || r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatalf("one frame into Will to Protect: form %v, Will to Cleanse %v", r.d.form, r.d.excitement)
	}
	if len(r.hits[entryAbil+stellarText]) != 0 {
		t.Fatal("setup: the hit already landed")
	}

	r = newRig(t, 0, 7200)
	r.bringOnField()
	r.summon()
	r.d.excitement = excitementCap
	r.exec(t, action.ActionSkill)
	if r.d.form != formCombat || r.d.excitement != 0 || r.d.a4Stacks != 1 || r.d.skipLevel != 1 {
		t.Fatalf("at Will to Purge's press: form %v, Will to Cleanse %v, A4 %d, skip %d",
			r.d.form, r.d.excitement, r.d.a4Stacks, r.d.skipLevel)
	}
	if r.d.combatUses != 0 {
		t.Fatal("the use is counted at the hit, not the press")
	}
	r.tick(purgeHitmark + 1)
	if r.d.combatUses != 1 {
		t.Fatalf("uses %d after the hit, want 1", r.d.combatUses)
	}
}

// Will to Protect "resets the duration of the Storm Anchor": 25s from the move, not the old end
// plus 25s. The form and Aegis also last 25s from it.
func TestDanicaWillToProtectResetsTheAnchor(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	first := r.d.anchorExpiry
	if first-r.c.F != 25*60 {
		t.Fatalf("Anchor %d f, want 25 s", first-r.c.F)
	}
	r.tick(10 * 60)
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(1)
	entry := r.d.formSrc
	if got := r.d.anchorExpiry; got != entry+25*60 {
		t.Fatalf("Anchor ends at %d after Will to Protect, want 25 s from the move (%d)", got, entry+25*60)
	}
	// the form, the Aegis and the Anchor all end 25 s after the move
	r.tick(entry + 25*60 - r.c.F - 1)
	if r.d.form != formGuardian || !r.d.anchorLive() || r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("the form, the Anchor or the Aegis ended before 25 s")
	}
	r.tick(3)
	if r.d.form != formNone || r.d.anchorLive() || r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatalf("form %v anchor %v after 25 s, want none, gone and no Aegis", r.d.form, r.d.anchorLive())
	}
}

// Will to Protect's reset ends the Anchor and Royal Guard form together, so the other form never
// opens on the same Anchor.
func TestDanicaFormsLockForTheWholeAnchor(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.tick(10 * 60)
	r.d.excitement = excitementCap
	r.swapToDanica(t)
	r.tick(1)
	end := r.d.anchorExpiry
	r.tick(end - r.c.F - 1)
	r.d.excitement = excitementCap
	if r.d.form != formGuardian || r.d.onFieldE2Ready() {
		t.Fatalf("form %v, Will to Purge ready %v one frame before the Anchor ends", r.d.form, r.d.onFieldE2Ready())
	}
	r.tick(2)
	if r.d.form != formNone || r.d.anchorLive() || r.d.onFieldE2Ready() {
		t.Fatalf("form %v anchor %v Purge ready %v after the Anchor", r.d.form, r.d.anchorLive(), r.d.onFieldE2Ready())
	}
}

// A fresh Skill (no Anchor out) clears Will to Protect's 16 s gate.
func TestDanicaSkillClearsTheProtectGate(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.d.AddStatus(entryCDKey, 16*60, false)
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 1)
	if !r.d.anchorLive() || r.d.StatusIsActive(entryCDKey) {
		t.Fatal("the gate survived a fresh Skill")
	}
	// with the Anchor out the Skill changes nothing
	r.d.AddStatus(entryCDKey, 16*60, false)
	r.d.ResetActionCooldown(action.ActionSkill)
	r.exec(t, action.ActionSkill)
	r.tick(skillHitmark + 1)
	if !r.d.StatusIsActive(entryCDKey) {
		t.Fatal("a Skill with the Anchor out cleared the gate")
	}
}

// Hit to hit without hitlag: 34, 37, 14, 52 f.
func TestDanicaNormalStringIsTheCountedOne(t *testing.T) {
	var at []int
	start := 0
	for i, hits := range attackHitmarks {
		for _, h := range hits {
			at = append(at, start+h)
		}
		start += attackFrames[i][action.ActionAttack]
	}
	want := []int{34, 37, 14, 52}
	for i, w := range want {
		if got := at[i+1] - at[i]; got != w {
			t.Errorf("hit %d to hit %d: %d f, counted %d", i+1, i+2, got, w)
		}
	}
}
