package characters

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/anemo/aether"
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/dendro/lumine"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/electro/aether"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/geo/aether"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/hydro/lumine"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/pyro/lumine"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Tests for the special Charged Attacks of the Traveler's Foreign talents (True Moon). Expected
// values come from the talent descriptions; each attack can be triggered once every 15s.

const foreignTol = 1e-9

type foreignHit struct {
	abil string
	ele  attributes.Element
	tag  attacks.AttackTag
	icd  attacks.ICDTag
	mult float64
	f    int // frame the hit landed, relative to the start of the Charged Attack
	tags []attacks.AttackTag
}

type foreignRig struct {
	t    *testing.T
	c    *core.Core
	key  keys.Char
	idx  int
	trg  info.Target
	hits []foreignHit
	caF  int
}

func newForeignRig(t *testing.T, key keys.Char, upgrade bool) *foreignRig {
	t.Helper()
	return newForeignRigWith(t, key, upgrade, nil)
}

// newForeignRigWith is newForeignRig with a hook to change the Traveler's profile.
func newForeignRigWith(t *testing.T, key keys.Char, upgrade bool, edit func(p *info.CharacterProfile)) *foreignRig {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(key, testhelper.TestWeaponKey)
	if !upgrade {
		prof.Params[common.TrueMoonParam] = 0
	}
	if edit != nil {
		edit(&prof)
	}
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	r := &foreignRig{t: t, c: c, key: key, idx: idx, trg: trg[0]}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		r.hits = append(r.hits, foreignHit{
			abil: atk.Info.Abil,
			ele:  atk.Info.Element,
			tag:  atk.Info.AttackTag,
			icd:  atk.Info.ICDTag,
			mult: atk.Info.Mult,
			f:    c.F - r.caF,
			tags: slices.Clone(atk.Info.AdditionalTags),
		})
	}, "foreign-test-hits")
	advanceCoreFrame(c)
	return r
}

func (r *foreignRig) advance(frames int) {
	for range frames {
		advanceCoreFrame(r.c)
	}
}

func (r *foreignRig) blades() int {
	r.t.Helper()
	v, err := r.c.Player.ByIndex(r.idx).Condition([]string{"blades"})
	if err != nil {
		r.t.Fatalf("blades condition: %v", err)
	}
	return v.(int)
}

// charge performs a Charged Attack, waits `wait` frames and returns the hits that landed meanwhile.
func (r *foreignRig) charge(wait int) []foreignHit {
	r.t.Helper()
	for !r.c.Player.CanQueueNextAction() {
		advanceCoreFrame(r.c)
	}
	r.hits = nil
	r.caF = r.c.F
	if err := r.c.Player.Exec(action.ActionCharge, r.key, nil); err != nil {
		r.t.Fatalf("charge failed: %v", err)
	}
	r.advance(wait)
	return r.hits
}

// elementHit lands an attack of the given element on the opponent, as if from a party member.
func (r *foreignRig) elementHit(ele attributes.Element) {
	r.c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: r.idx,
			Abil:       "test source",
			Element:    ele,
			Durability: 25,
		},
		Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
	}, 0)
	advanceCoreFrame(r.c)
}

func caHits(hits []foreignHit) []foreignHit {
	var out []foreignHit
	for _, h := range hits {
		if strings.HasPrefix(h.abil, "Charge") {
			out = append(out, h)
		}
	}
	return out
}

func checkNormalCA(t *testing.T, hits []foreignHit) {
	t.Helper()
	ca := caHits(hits)
	if len(ca) != 2 || len(hits) != 2 {
		t.Fatalf("expected 2 normal Charged Attack hits and nothing else, got %+v", hits)
	}
	for i, h := range ca {
		if h.ele != attributes.Physical || h.icd != attacks.ICDTagNormalAttack || h.tag != attacks.AttackTagExtra {
			t.Errorf("hit %v should be a normal physical Charged Attack hit, got %+v", i, h)
		}
		if h.abil != []string{"Charge 0", "Charge 1"}[i] {
			t.Errorf("hit %v abil: %v", i, h.abil)
		}
	}
}

// checkSpecialCA checks that hits holds the 2 hits of the special Charged Attack and that each one is
// the matching normal hit plus bonus x ATK, as the element, landing on the same frame.
func checkSpecialCA(t *testing.T, normal, hits []foreignHit, name string, ele attributes.Element, bonus float64) {
	t.Helper()
	ca := caHits(hits)
	norm := caHits(normal)
	if len(ca) != 2 || len(norm) != 2 {
		t.Fatalf("expected 2 Charged Attack hits, got %+v (normal %+v)", ca, norm)
	}
	for i, h := range ca {
		if want := norm[i].abil + " (" + name + ")"; h.abil != want {
			t.Errorf("hit %v abil: want %v, got %v", i, want, h.abil)
		}
		if h.ele != ele {
			t.Errorf("hit %v element: want %v, got %v", i, ele, h.ele)
		}
		if h.tag != attacks.AttackTagExtra {
			t.Errorf("hit %v should still be Charged Attack DMG, got tag %v", i, h.tag)
		}
		if h.icd != attacks.ICDTagTravelerEnhancedCA {
			t.Errorf("hit %v ICD tag: got %v", i, h.icd)
		}
		if math.Abs(h.mult-norm[i].mult-bonus) > foreignTol {
			t.Errorf("hit %v: want normal mult %v + %v, got %v", i, norm[i].mult, bonus, h.mult)
		}
		if h.f != norm[i].f {
			t.Errorf("hit %v: want it on the normal hitmark %v, got %v", i, norm[i].f, h.f)
		}
	}
}

type foreignCase struct {
	name string
	key  keys.Char
	// fill gives the Traveler enough Blades for the special Charged Attack
	fill func(r *foreignRig)
	// Blades held right after the special Charged Attack: Tidebound's own 10% Max HP cost is a 5% HP
	// change of a party member, so it grants a new Blade of Many Waters
	after int
}

func pyroFill(r *foreignRig) {
	for range 2 {
		r.c.Events.Emit(event.OnNightsoulBurst, r.trg, &info.AttackEvent{})
	}
}

func electroFill(r *foreignRig) {
	for range 3 {
		r.c.Events.Emit(event.OnBurst)
	}
}

// statuses in gcsim are still active on their expiry frame, so "once every Xs" sources are spaced
// one frame more than X seconds apart

func geoFill(r *foreignRig) {
	for range 3 {
		r.c.Events.Emit(event.OnConstructSpawned, nil)
		r.advance(61)
	}
}

func hydroFill(r *foreignRig) {
	for range 3 {
		r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.06 * r.c.Player.ByIndex(r.idx).MaxHP()})
		r.advance(4*60 + 1)
	}
}

func dendroFill(r *foreignRig) {
	r.advance(4*60 + 1)
	r.c.Events.Emit(event.OnDendroCore, nil, &info.AttackEvent{})
	r.c.Player.AddVerdantDew()
	r.advance(4*60 + 1)
	r.c.Events.Emit(event.OnDendroCore, nil, &info.AttackEvent{})
}

func anemoFill(r *foreignRig) {
	r.elementHit(attributes.Pyro)
	r.elementHit(attributes.Hydro)
}

var foreignCases = []foreignCase{
	{"pyro", keys.LuminePyro, pyroFill, 0},
	{"electro", keys.AetherElectro, electroFill, 0},
	{"geo", keys.AetherGeo, geoFill, 0},
	{"hydro", keys.LumineHydro, hydroFill, 1},
	{"dendro", keys.LumineDendro, dendroFill, 0},
	{"anemo", keys.AetherAnemo, anemoFill, 0},
}

// With true_moon_story_buff=0 nothing grants Blades and every Charged Attack stays the normal one.
func TestTravelerForeignOffUnchanged(t *testing.T) {
	for _, tc := range foreignCases {
		t.Run(tc.name, func(t *testing.T) {
			base := newForeignRig(t, tc.key, false)
			want := base.charge(12 * 60)
			checkNormalCA(t, want)

			r := newForeignRig(t, tc.key, false)
			tc.fill(r)
			if r.blades() != 0 {
				t.Errorf("no Blades expected with the upgrade off, got %v", r.blades())
			}
			got := r.charge(12 * 60)
			if !slices.EqualFunc(want, got, func(a, b foreignHit) bool {
				return a.abil == b.abil && a.ele == b.ele && a.mult == b.mult && a.f == b.f && a.icd == b.icd
			}) {
				t.Errorf("upgrade off: Charged Attack changed\nwant %+v\ngot  %+v", want, got)
			}
		})
	}
}

// Shared rules: the special Charged Attack needs the Blades, consumes them all, and has a 15s cooldown
// during which Charged Attacks stay normal even with full Blades.
func TestTravelerForeignCooldown(t *testing.T) {
	for _, tc := range foreignCases {
		t.Run(tc.name, func(t *testing.T) {
			r := newForeignRig(t, tc.key, true)
			normal := r.charge(60)
			checkNormalCA(t, normal)

			tc.fill(r)
			special := caHits(r.charge(60))
			if special[0].ele == attributes.Physical {
				t.Fatalf("expected a special Charged Attack, got %+v", special)
			}
			if r.blades() != tc.after {
				t.Errorf("all Blades should be consumed: want %v, got %v", tc.after, r.blades())
			}
			firstSpecial := r.caF

			// refill right away: still on cooldown
			tc.fill(r)
			if got := caHits(r.charge(60)); got[0].ele != attributes.Physical {
				t.Errorf("special Charged Attack should be on its 15s cooldown, got %+v", got)
			}
			if r.blades() == 0 {
				t.Errorf("a normal Charged Attack must not consume Blades")
			}

			// 15s after the first special Charged Attack the Blades are used again
			r.advance(firstSpecial + 15*60 + 30 - r.c.F)
			if got := caHits(r.charge(60)); got[0].ele == attributes.Physical {
				t.Errorf("special Charged Attack should be off cooldown after 15s, got %+v", got)
			}
		})
	}
}

func TestTravelerForeignInferno(t *testing.T) {
	r := newForeignRig(t, keys.LuminePyro, true)
	normal := r.charge(60)

	// 1 stack is not enough
	r.c.Events.Emit(event.OnNightsoulBurst, r.trg, &info.AttackEvent{})
	checkNormalCA(t, r.charge(60))
	// max 2 stacks
	for range 3 {
		r.c.Events.Emit(event.OnNightsoulBurst, r.trg, &info.AttackEvent{})
	}
	if r.blades() != 2 {
		t.Errorf("Blade of the Sacred Flame should cap at 2, got %v", r.blades())
	}
	hits := r.charge(60)
	checkSpecialCA(t, normal, hits, "Inferno", attributes.Pyro, 2.0)
	for _, h := range caHits(hits) {
		if !slices.Contains(h.tags, attacks.AttackTagNightsoul) {
			t.Errorf("Inferno hit should be Nightsoul-aligned: %+v", h)
		}
	}
}

func TestTravelerForeignDetonate(t *testing.T) {
	r := newForeignRig(t, keys.AetherElectro, true)
	normal := r.charge(60)

	r.c.Events.Emit(event.OnBurst)
	r.c.Events.Emit(event.OnBurst)
	checkNormalCA(t, r.charge(60))
	r.c.Events.Emit(event.OnBurst)
	r.c.Events.Emit(event.OnBurst)
	if r.blades() != 3 {
		t.Errorf("Blade of Resounding Thunder should cap at 3, got %v", r.blades())
	}

	hits := r.charge(5 * 60)
	checkSpecialCA(t, normal, hits, "Detonate", attributes.Electro, 1.0)
	firstHit := caHits(hits)[0].f
	var strikes []foreignHit
	for _, h := range hits {
		if h.abil == "Detonate Lightning Strike" {
			strikes = append(strikes, h)
		}
	}
	if len(strikes) != 1 {
		t.Fatalf("expected 1 lightning strike, got %+v", hits)
	}
	s := strikes[0]
	if s.ele != attributes.Electro || s.tag != attacks.AttackTagExtra || math.Abs(s.mult-2.0) > foreignTol {
		t.Errorf("lightning strike should be 200%% ATK Electro Charged Attack DMG, got %+v", s)
	}
	if s.f != firstHit+3*60 {
		t.Errorf("lightning strike should land 3s after the first hit (%v), got %v", firstHit+3*60, s.f)
	}
	// the Abundance Amulet it creates is picked up
	if !r.c.Player.ActiveChar().StatModIsActive("abundance-amulet-detonate") {
		t.Errorf("expected the Abundance Amulet from Detonate to have been picked up")
	}
}

// The Detonate amulet is separate from Lightning Blade's: casting Lightning Blade between strike
// and pickup neither removes it nor collects Lightning Blade's amulets early. A4 does not apply.
func TestTravelerForeignDetonateAmulet(t *testing.T) {
	r := newForeignRigWith(t, keys.AetherElectro, true, func(p *info.CharacterProfile) {
		p.Base.Ascension = 6
	})
	char := r.c.Player.ByIndex(r.idx)
	type gain struct {
		f   int
		src string
		e   float64
	}
	var gains []gain
	r.c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		src := args[3].(string)
		if strings.HasPrefix(src, "abundance-amulet") {
			gains = append(gains, gain{r.c.F, src, args[2].(float64)})
		}
	}, "foreign-test-amulet-energy")

	electroFill(r)
	hits := r.charge(3*60 + 30)
	strikeF := -1
	for _, h := range hits {
		if h.abil == "Detonate Lightning Strike" {
			strikeF = r.caF + h.f
		}
	}
	if strikeF < 0 {
		t.Fatalf("expected a lightning strike, got %+v", hits)
	}
	const pickup = 107

	// Lightning Blade right after the strike, before the Detonate amulet is picked up
	for !r.c.Player.CanQueueNextAction() {
		advanceCoreFrame(r.c)
	}
	eF := r.c.F
	if eF >= strikeF+pickup-30 {
		t.Fatalf("setup: Lightning Blade at %v should be well before the Detonate pickup at %v", eF, strikeF+pickup)
	}
	if err := r.c.Player.Exec(action.ActionSkill, r.key, nil); err != nil {
		t.Fatalf("skill failed: %v", err)
	}

	for r.c.F < strikeF+pickup-1 {
		advanceCoreFrame(r.c)
	}
	erBefore := char.Stat(attributes.ER)
	advanceCoreFrame(r.c)
	if len(gains) != 1 || gains[0].src != "abundance-amulet-detonate" || gains[0].f != strikeF+pickup {
		t.Fatalf("only the Detonate amulet should be picked up %vf after the strike (%v), got %+v", pickup, strikeF+pickup, gains)
	}
	if got := char.Stat(attributes.ER) - erBefore; math.Abs(got-0.2) > foreignTol {
		t.Errorf("the Detonate amulet should grant +20%% ER without A4, got %v", got)
	}

	for r.c.F < eF+pickup+5 {
		advanceCoreFrame(r.c)
	}
	if len(gains) != 2 || gains[1].src != "abundance-amulet" || gains[1].f != eF+pickup {
		t.Fatalf("Lightning Blade's amulet should be picked up %vf after the skill (%v), got %+v", pickup, eF+pickup, gains)
	}
	// one Lightning Blade amulet (1 hit) restores the same Energy as the Detonate amulet
	if math.Abs(gains[0].e-gains[1].e) > foreignTol || gains[0].e <= 0 {
		t.Errorf("the Detonate amulet should restore one amulet's Energy (%v), got %v", gains[1].e, gains[0].e)
	}
}

// The Detonate amulet's Energy is assumed to be one Lightning Blade amulet's at its current level
// (C5 included). C4 does not double it.
func TestTravelerForeignDetonateAmuletEnergy(t *testing.T) {
	for _, tc := range travelerElectroAmuletCases {
		t.Run(fmt.Sprintf("talent%v_c%v", tc.talent, tc.cons), func(t *testing.T) {
			r := newForeignRigWith(t, keys.AetherElectro, true, func(p *info.CharacterProfile) {
				p.Talents.Skill = tc.talent
				p.Base.Cons = tc.cons
			})
			r.c.Player.ByIndex(r.idx).Energy = 0
			var gains []float64
			r.c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
				if args[3].(string) == "abundance-amulet-detonate" {
					gains = append(gains, args[2].(float64))
				}
			}, "foreign-test-detonate-amulet-energy")

			electroFill(r)
			r.charge(6 * 60)
			if len(gains) != 1 {
				t.Fatalf("expected 1 Detonate amulet pickup, got %v", gains)
			}
			if math.Abs(gains[0]-tc.want) > foreignTol {
				t.Errorf("the Detonate amulet should restore %v Energy, got %v", tc.want, gains[0])
			}
		})
	}
}

// The two amulets' ER increases are assumed not to add up: the higher applies while both last,
// and each lasts its own 6s.
func TestTravelerForeignDetonateAmuletER(t *testing.T) {
	r := newForeignRigWith(t, keys.AetherElectro, true, func(p *info.CharacterProfile) {
		p.Base.Ascension = 6
	})
	char := r.c.Player.ByIndex(r.idx)
	erBase := char.Stat(attributes.ER)
	// A4: +10% of the Traveler's Energy Recharge on top of the amulet's 20%
	wantBlade := 0.2 + 0.1*char.NonExtraStat(attributes.ER)
	if wantBlade <= 0.2+foreignTol {
		t.Fatalf("setup: A4 should make Lightning Blade's amulet stronger than 20%%, got %v", wantBlade)
	}

	electroFill(r)
	hits := r.charge(100)
	ca := caHits(hits)
	if len(ca) == 0 || ca[0].ele != attributes.Electro {
		t.Fatalf("expected Detonate, got %+v", hits)
	}
	const pickup = 107
	const buff = 6 * 60
	strikeF := r.caF + ca[0].f + 3*60
	detonatePickup := strikeF + pickup

	// Lightning Blade 60f before the strike: its amulet is picked up 60f before the Detonate amulet
	for r.c.F < strikeF-60 {
		advanceCoreFrame(r.c)
	}
	if !r.c.Player.CanQueueNextAction() {
		t.Fatalf("setup: the Charged Attack should be over by frame %v", r.c.F)
	}
	if err := r.c.Player.Exec(action.ActionSkill, r.key, map[string]int{"hits": 1}); err != nil {
		t.Fatalf("skill failed: %v", err)
	}
	bladePickup := r.c.F + pickup

	check := func(f int, want float64, what string) {
		t.Helper()
		for r.c.F < f {
			advanceCoreFrame(r.c)
		}
		if got := char.Stat(attributes.ER) - erBase; math.Abs(got-want) > foreignTol {
			t.Errorf("frame %v, %v: want +%v ER, got +%v", f, what, want, got)
		}
	}
	check(bladePickup-2, 0, "before any pickup")
	check(bladePickup+2, wantBlade, "Lightning Blade amulet picked up")
	check(detonatePickup+2, wantBlade, "Detonate amulet picked up while Lightning Blade's lasts")
	// every frame up to the end of both: there must be no frame without an increase where Lightning
	// Blade's amulet hands over to the Detonate amulet
	for f := detonatePickup + 3; f < bladePickup+buff; f++ {
		check(f, wantBlade, "Lightning Blade's amulet still lasts")
	}
	for f := bladePickup + buff; f < detonatePickup+buff; f++ {
		check(f, 0.2, "only the Detonate amulet left")
	}
	check(detonatePickup+buff, 0, "both over")
	check(detonatePickup+buff+5, 0, "both over")
}

func TestTravelerForeignRockfell(t *testing.T) {
	r := newForeignRig(t, keys.AetherGeo, true)
	normal := r.charge(60)

	// up to 1 stack per second, from shields and Geo Constructs alike
	r.c.Events.Emit(event.OnShielded, nil)
	r.c.Events.Emit(event.OnConstructSpawned, nil)
	r.c.Events.Emit(event.OnShielded, nil)
	if r.blades() != 1 {
		t.Errorf("only 1 Blade of Archaic Petra per second, got %v", r.blades())
	}
	r.advance(61)
	r.c.Events.Emit(event.OnShielded, nil)
	r.advance(61)
	r.c.Events.Emit(event.OnConstructSpawned, nil)
	r.advance(61)
	r.c.Events.Emit(event.OnShielded, nil)
	if r.blades() != 3 {
		t.Errorf("Blade of Archaic Petra should cap at 3, got %v", r.blades())
	}

	if b := r.c.Player.Shields.ShieldBonus(); b != 0 {
		t.Fatalf("no shield strength bonus expected before Rockfell, got %v", b)
	}
	hits := r.charge(60)
	checkSpecialCA(t, normal, hits, "Rockfell", attributes.Geo, 1.2)
	if b := r.c.Player.Shields.ShieldBonus(); math.Abs(b-0.2) > foreignTol {
		t.Errorf("shield strength should be +20%% after Rockfell hits, got %v", b)
	}
	// lasts 15s from the hit
	r.advance(15*60 - 60 - 5)
	if b := r.c.Player.Shields.ShieldBonus(); math.Abs(b-0.2) > foreignTol {
		t.Errorf("shield strength bonus should last 15s, got %v", b)
	}
	r.advance(60)
	if b := r.c.Player.Shields.ShieldBonus(); b != 0 {
		t.Errorf("shield strength bonus should expire after 15s, got %v", b)
	}
}

func TestTravelerForeignTidebound(t *testing.T) {
	r := newForeignRig(t, keys.LumineHydro, true)
	char := r.c.Player.ByIndex(r.idx)
	maxHP := char.MaxHP()
	normal := r.charge(60)

	// a 4% HP change is not enough
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.04 * maxHP})
	if r.blades() != 0 {
		t.Errorf("a 4%% HP change should not grant Blade of Many Waters")
	}
	// 5% grants one; another within 4s does not
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.05 * maxHP})
	r.advance(4*60 - 1)
	r.c.Player.Heal(info.HealInfo{Caller: r.idx, Target: r.idx, Message: "test", Type: info.HealTypePercent, Src: 0.06})
	if r.blades() != 1 {
		t.Errorf("Blade of Many Waters at most once every 4s, got %v", r.blades())
	}
	r.advance(2)
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.06 * maxHP})
	r.advance(4*60 + 1)
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.06 * maxHP})
	if r.blades() != 3 {
		t.Fatalf("expected 3 Blades of Many Waters, got %v", r.blades())
	}

	// HP >= 50%: 10% Max HP consumed, +150% + 100% ATK
	before := char.CurrentHP()
	if char.CurrentHPRatio() < 0.5 {
		t.Fatalf("setup: HP should be at least 50%%")
	}
	hits := r.charge(60)
	checkSpecialCA(t, normal, hits, "Tidebound", attributes.Hydro, 2.5)
	if got := before - char.CurrentHP(); math.Abs(got-0.1*maxHP) > 1e-6 {
		t.Errorf("Tidebound should consume 10%% Max HP (%v), consumed %v", 0.1*maxHP, got)
	}

	// HP < 50%: no HP cost, +150% ATK, heals 25% Max HP once on hit
	r2 := newForeignRig(t, keys.LumineHydro, true)
	char2 := r2.c.Player.ByIndex(r2.idx)
	char2.SetHPByRatio(0.45)
	hydroFill(r2)
	before = char2.CurrentHP()
	hits = r2.charge(60)
	checkSpecialCA(t, normal, hits, "Tidebound", attributes.Hydro, 1.5)
	if got := char2.CurrentHP() - before; math.Abs(got-0.25*maxHP) > 1e-6 {
		t.Errorf("Tidebound below 50%% HP should heal 25%% Max HP once (%v), healed %v", 0.25*maxHP, got)
	}
}

// Blade of Many Waters counts the HP actually lost: a drain larger than the HP left only takes what
// was left, and a drain reduced by an OnPlayerPreHPDrain hook counts at its reduced amount.
func TestTravelerForeignAqualisHPLost(t *testing.T) {
	r := newForeignRig(t, keys.LumineHydro, true)
	char := r.c.Player.ByIndex(r.idx)
	maxHP := char.MaxHP()

	// 3% HP left, a 6% drain only loses 3%
	char.SetHPByRatio(0.03)
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.06 * maxHP})
	if r.blades() != 0 {
		t.Errorf("losing 3%% HP should not grant Blade of Many Waters, got %v", r.blades())
	}

	// a 6% drain reduced to 4% by a hook
	char.SetHPByRatio(0.8)
	r.c.Events.Subscribe(event.OnPlayerPreHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if di.Abil == "reduced" {
			di.Amount = 0.04 * maxHP
		}
	}, "foreign-test-reduce-drain")
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "reduced", Amount: 0.06 * maxHP})
	if r.blades() != 0 {
		t.Errorf("a drain reduced to 4%% HP should not grant Blade of Many Waters, got %v", r.blades())
	}

	// a 6% drain with enough HP left does
	r.c.Player.Drain(info.DrainInfo{ActorIndex: r.idx, Abil: "test", Amount: 0.06 * maxHP})
	if r.blades() != 1 {
		t.Errorf("losing 6%% HP should grant Blade of Many Waters, got %v", r.blades())
	}
}

// Columbina's Moonridge Dew is assumed not to count as Verdant Dew: it grants no Blade of Verdant
// Viridis.
func TestTravelerForeignVerdalumeMoonridgeDew(t *testing.T) {
	r := newForeignRig(t, keys.LumineDendro, true)
	r.c.Player.AddMoonridgeDew()
	if r.blades() != 0 {
		t.Errorf("Moonridge Dew should not grant Blade of Verdant Viridis, got %v", r.blades())
	}
	r.c.Player.AddVerdantDew()
	if r.blades() != 1 {
		t.Errorf("Verdant Dew should grant Blade of Verdant Viridis, got %v", r.blades())
	}
}

func TestTravelerForeignVerdessence(t *testing.T) {
	r := newForeignRig(t, keys.LumineDendro, true)
	normal := r.charge(60)

	// each source is limited to 1 stack every 4s, separately
	r.c.Events.Emit(event.OnDendroCore, nil, &info.AttackEvent{})
	r.c.Events.Emit(event.OnDendroCore, nil, &info.AttackEvent{})
	r.c.Player.AddVerdantDew()
	r.c.Player.AddVerdantDew()
	if r.blades() != 2 {
		t.Errorf("1 Blade per source every 4s: expected 2, got %v", r.blades())
	}
	checkNormalCA(t, r.charge(60))
	r.advance(4*60 + 1)
	r.c.Events.Emit(event.OnDendroCore, nil, &info.AttackEvent{})
	r.c.Player.AddVerdantDew()
	if r.blades() != 3 {
		t.Errorf("Blade of Verdant Viridis should cap at 3, got %v", r.blades())
	}

	hits := r.charge(9 * 60)
	checkSpecialCA(t, normal, hits, "Verdessence", attributes.Dendro, 0.8)
	firstHit := caHits(hits)[0].f
	var cores []foreignHit
	for _, h := range hits {
		if h.abil == "Vinecore" {
			cores = append(cores, h)
		}
	}
	if len(cores) != 2 {
		t.Fatalf("expected 2 Vinecore explosions, got %+v", hits)
	}
	for i, h := range cores {
		if h.ele != attributes.Dendro || h.tag != attacks.AttackTagExtra || math.Abs(h.mult-1.2) > foreignTol {
			t.Errorf("Vinecore should deal 120%% ATK Dendro Charged Attack DMG, got %+v", h)
		}
		if want := firstHit + []int{4 * 60, 8 * 60}[i]; h.f != want {
			t.Errorf("Vinecore %v should explode at %v, got %v", i, want, h.f)
		}
	}
}

func TestTravelerForeignWhirlwind(t *testing.T) {
	r := newForeignRig(t, keys.AetherAnemo, true)
	normal := r.charge(60)

	// the same element only grants 1 Blade; Geo and Anemo grant none
	r.elementHit(attributes.Pyro)
	r.elementHit(attributes.Pyro)
	r.elementHit(attributes.Geo)
	r.elementHit(attributes.Anemo)
	if r.blades() != 1 {
		t.Errorf("expected 1 Blade of the Dawn Breeze, got %v", r.blades())
	}
	checkNormalCA(t, r.charge(60))

	r.elementHit(attributes.Cryo)
	r.elementHit(attributes.Electro)
	if r.blades() != 3 {
		t.Fatalf("expected 3 Blades of the Dawn Breeze, got %v", r.blades())
	}
	hits := r.charge(60)
	checkSpecialCA(t, normal, hits, "Whirlwind", attributes.Anemo, 0.6)
	var winds []attributes.Element
	for _, h := range hits {
		if strings.HasPrefix(h.abil, "Blade Wind") {
			winds = append(winds, h.ele)
			if h.tag != attacks.AttackTagExtra || math.Abs(h.mult-0.5) > foreignTol {
				t.Errorf("Blade Wind should deal 50%% ATK Charged Attack DMG, got %+v", h)
			}
		}
	}
	slices.Sort(winds)
	want := []attributes.Element{attributes.Pyro, attributes.Cryo, attributes.Electro}
	slices.Sort(want)
	if !slices.Equal(winds, want) {
		t.Errorf("expected one Blade Wind per consumed Blade %v, got %v", want, winds)
	}
	// the Blade Winds landed during Whirlwind and must not have granted new Blades
	if r.blades() != 0 {
		t.Errorf("no Blades may be gained during Whirlwind, got %v", r.blades())
	}
}

// Dendro attacks are checked on their own opponent, to keep Burning out of the test above.
func TestTravelerForeignWhirlwindDendro(t *testing.T) {
	r := newForeignRig(t, keys.AetherAnemo, true)
	r.elementHit(attributes.Dendro)
	if r.blades() != 0 {
		t.Errorf("Dendro attacks should not grant Blade of the Dawn Breeze, got %v", r.blades())
	}
}
