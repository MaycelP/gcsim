package albedo

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/fischl"
	_ "github.com/genshinsim/gcsim/internal/characters/noelle"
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
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Expected numbers come from the talent text, except: A1 and C6 bonuses skip the
// cast and initial hits, C1 gives no Energy for Silver blossoms, C2 blossom timing.

func init() {
	testhelper.RegisterTestWeapon()
}

type rig struct {
	t      *testing.T
	core   *core.Core
	albedo *char
	aIdx   int
	hexIdx int // a Hexerei party member
	othIdx int // a party member who is not Hexerei
	trg    *enemy.Enemy
	hits   []info.AttackInfo
}

type rigOpt struct {
	cons           int
	hexerei        bool // Albedo's hexerei param
	partnerHexerei bool // whether the partner is Hexerei too
	flatDef        float64
	// target next to the player, so blossoms spawned near the active character hit it
	trgNearPlayer bool
}

func newRig(t *testing.T, o rigOpt) *rig {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	trgY := 3.0
	if o.trgNearPlayer {
		trgY = 0.5
	}
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: trgY, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Albedo, testhelper.TestWeaponKey)
	prof.Base.Cons = o.cons
	prof.Stats[attributes.DEF] = o.flatDef
	if o.hexerei {
		prof.Params["hexerei"] = 1
	}
	aIdx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("add albedo: %v", err)
	}
	// Fischl is Hexerei unless her hexerei param is 0; Noelle never is
	pprof := testhelper.DefaultProfile(keys.Fischl, testhelper.TestWeaponKey)
	if !o.partnerHexerei {
		pprof.Params["hexerei"] = 0
	}
	hexIdx, err := c.AddChar(pprof)
	if err != nil {
		t.Fatalf("add partner: %v", err)
	}
	if c.Player.ByIndex(hexIdx).IsHexerei != o.partnerHexerei {
		t.Fatalf("test setup: partner hexerei should be %v", o.partnerHexerei)
	}
	othIdx, err := c.AddChar(testhelper.DefaultProfile(keys.Noelle, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("add other: %v", err)
	}
	c.Player.SetActive(aIdx)
	if err := c.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()

	r := &rig{
		t:      t,
		core:   c,
		albedo: c.Player.ByIndex(aIdx).Character.(*char),
		aIdx:   aIdx,
		hexIdx: hexIdx,
		othIdx: othIdx,
		trg:    trg,
	}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		r.hits = append(r.hits, atk.Info)
	}, "test-hits")
	return r
}

func (r *rig) advance(n int) {
	for range n {
		r.core.F++
		r.core.Tick()
	}
}

func (r *rig) exec(a action.Action) {
	r.t.Helper()
	for range 600 {
		if !r.core.Player.CanQueueNextAction() {
			r.advance(1)
			continue
		}
		err := r.core.Player.Exec(a, keys.Albedo, map[string]int{})
		switch {
		case err == nil:
			return
		case errors.Is(err, player.ErrActionNotReady), errors.Is(err, player.ErrPlayerNotReady), errors.Is(err, player.ErrActionNoOp):
			r.advance(1)
		default:
			r.t.Fatalf("exec %v: %v", a, err)
		}
	}
	r.t.Fatalf("exec %v: never became ready", a)
}

// poke makes a party member deal a small hit to the target.
func (r *rig) poke(idx int) {
	ai := info.AttackInfo{
		ActorIndex: idx,
		Abil:       "test poke",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		Element:    attributes.Physical,
		FlatDmg:    100,
	}
	r.core.QueueAttack(ai, combat.NewSingleTargetHit(r.trg.Key()), 0, 0)
}

// skillHit fakes one of Albedo's Elemental Skill hits on the target.
func (r *rig) skillHit() {
	r.core.Events.Emit(event.OnEnemyHit, r.trg, &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: r.aIdx, AttackTag: attacks.AttackTagElementalArt},
	})
}

// flatOnHit fakes a hit by a party member on the target and returns the flat
// DMG the on-hit effects added to it.
func (r *rig) flatOnHit(idx int, tag attacks.AttackTag, abil string) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: idx, AttackTag: tag, Abil: abil}}
	r.core.Events.Emit(event.OnEnemyHit, r.trg, ae)
	return ae.Info.FlatDmg
}

func (r *rig) hitsByAbil(abil string) []info.AttackInfo {
	var out []info.AttackInfo
	for i := range r.hits {
		h := &r.hits[i]
		if h.Abil == abil {
			out = append(out, *h)
		}
	}
	return out
}

func (r *rig) def() float64 { return r.albedo.TotalDef(false) }

func (r *rig) silvers() int { return len(r.albedo.liveSilvers()) }

// dmgBonus is the DMG% the character's attack mods give an attack with this tag.
func dmgBonus(ch *character.CharWrapper, tag attacks.AttackTag, durability info.Durability, trg info.Target) float64 {
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: ch.Index(), AttackTag: tag, Durability: durability}}
	ch.ApplyAttackMods(ae, trg)
	return ae.Snapshot.Stats[attributes.DmgP]
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// Without the hexerei param there is no upgrade, even at C6 with a Hexerei partner.
func TestHexereiOffByDefault(t *testing.T) {
	r := newRig(t, rigOpt{cons: 6, partnerHexerei: true})
	if r.albedo.IsHexerei {
		t.Fatal("albedo should not be Hexerei without the param")
	}
	defBefore := r.def()
	r.exec(action.ActionSkill)
	r.advance(60)
	if r.silvers() != 0 {
		t.Errorf("expected no Silver Isotoma, got %v", r.silvers())
	}
	if !near(r.def(), defBefore) {
		t.Errorf("DEF changed from %v to %v without the upgrade", defBefore, r.def())
	}
	for _, idx := range []int{r.aIdx, r.hexIdx, r.othIdx} {
		if b := dmgBonus(r.core.Player.ByIndex(idx), attacks.AttackTagNormal, 25, r.trg); b != 0 {
			t.Errorf("char %v: expected no DMG bonus, got %v", idx, b)
		}
	}
	r.albedo.AddEnergy("test", 40)
	r.exec(action.ActionBurst)
	r.advance(200)
	for _, h := range r.hitsByAbil("Rite of Progeniture: Tectonic Tide") {
		if h.FlatDmg != 0 {
			t.Errorf("burst flat dmg should be 0 with no stacks, got %v", h.FlatDmg)
		}
	}
	blossoms := r.hitsByAbil("Rite of Progeniture: Tectonic Tide (Blossom)")
	if len(blossoms) == 0 {
		t.Fatal("expected fatal blossoms")
	}
	for _, h := range blossoms {
		if h.FlatDmg != 0 {
			t.Errorf("fatal blossom flat dmg should be 0, got %v", h.FlatDmg)
		}
	}
}

// Silver Isotomas and the party buffs need Hexerei: Secret Rite (2 Hexerei
// characters); the upgraded C1 only needs Albedo to be Hexerei.
func TestSecretRiteNeedsTwoHexerei(t *testing.T) {
	r := newRig(t, rigOpt{cons: 1, hexerei: true})
	defBefore := r.def()
	r.exec(action.ActionSkill)
	r.advance(60)
	if r.silvers() != 0 {
		t.Errorf("expected no Silver Isotoma without Secret Rite, got %v", r.silvers())
	}
	for _, idx := range []int{r.aIdx, r.hexIdx, r.othIdx} {
		if b := dmgBonus(r.core.Player.ByIndex(idx), attacks.AttackTagNormal, 25, r.trg); b != 0 {
			t.Errorf("char %v: expected no DMG bonus, got %v", idx, b)
		}
	}
	// all DEF here is base DEF, so +50% DEF is x1.5
	if !near(r.def(), 1.5*defBefore) {
		t.Errorf("C1 hexerei: expected DEF %v, got %v", 1.5*defBefore, r.def())
	}
}

func TestSilverIsotomaLifecycle(t *testing.T) {
	r := newRig(t, rigOpt{hexerei: true, partnerHexerei: true})
	a := r.albedo

	// no skill used yet: hits do not create Silver Isotomas
	r.skillHit()
	if r.silvers() != 0 {
		t.Fatalf("silver created outside the 20s window")
	}

	a.silverOnSkill() // window opens at F=0
	r.skillHit()
	if r.silvers() != 1 {
		t.Fatalf("expected 1 silver, got %v", r.silvers())
	}
	r.advance(3)
	r.skillHit() // within 0.1s
	if r.silvers() != 1 {
		t.Fatalf("expected the 0.1s cooldown to block a second silver, got %v", r.silvers())
	}
	// a non-skill hit never creates one
	r.advance(10)
	r.core.Events.Emit(event.OnEnemyHit, r.trg, &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: r.aIdx, AttackTag: attacks.AttackTagNormal},
	})
	if r.silvers() != 1 {
		t.Fatalf("normal attack created a silver")
	}
	r.skillHit() // F=13
	if r.silvers() != 2 {
		t.Fatalf("expected 2 silvers, got %v", r.silvers())
	}
	first := a.liveSilvers()[0].src
	r.advance(7)
	r.skillHit() // F=20, third one: at most two exist
	live := a.liveSilvers()
	if len(live) != 2 {
		t.Fatalf("expected at most 2 silvers, got %v", len(live))
	}
	for _, s := range live {
		if s.src == first {
			t.Errorf("oldest silver should have been replaced")
		}
	}
	// each lasts 10s: the F=13 one ends at F=613, the F=20 one at F=620
	r.advance(613 - 20 - 1)
	if r.silvers() != 2 {
		t.Errorf("F=%v: expected 2 silvers, got %v", r.core.F, r.silvers())
	}
	r.advance(1)
	if r.silvers() != 1 {
		t.Errorf("F=%v: expected 1 silver, got %v", r.core.F, r.silvers())
	}
	r.advance(7)
	if r.silvers() != 0 {
		t.Errorf("F=%v: expected 0 silvers, got %v", r.core.F, r.silvers())
	}
	// the window closes 20s after the skill (a status is active on its expiry frame)
	r.advance(1201 - r.core.F)
	r.skillHit()
	if r.silvers() != 0 {
		t.Errorf("silver created after the 20s window")
	}
}

func TestSecretRiteBuffs(t *testing.T) {
	cases := []struct {
		name    string
		flatDef float64
	}{
		{"uncapped", 0},
		{"capped", 5000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, rigOpt{hexerei: true, partnerHexerei: true, flatDef: tc.flatDef})
			r.exec(action.ActionSkill)
			start := r.core.F
			r.advance(40) // Solar Isotoma and the first Silver Isotoma exist
			if r.silvers() == 0 {
				t.Fatal("expected a silver isotoma from the skill hit")
			}
			def := r.def()
			solar := math.Min(def/1000*0.04, 0.12)
			silver := math.Min(def/1000*0.10, 0.30)
			if tc.flatDef > 0 && (solar != 0.12 || silver != 0.30) {
				t.Fatalf("test setup: DEF %v should hit both caps", def)
			}
			hex := r.core.Player.ByIndex(r.hexIdx)
			oth := r.core.Player.ByIndex(r.othIdx)
			for _, tag := range hexBuffTags {
				if b := dmgBonus(hex, tag, 25, r.trg); !near(b, solar+silver) {
					t.Errorf("hexerei member, tag %v: expected %v, got %v", tag, solar+silver, b)
				}
				if b := dmgBonus(oth, tag, 25, r.trg); !near(b, solar) {
					t.Errorf("other member, tag %v: expected %v, got %v", tag, solar, b)
				}
			}
			// other damage types are not buffed
			if b := dmgBonus(hex, attacks.AttackTagNone, 25, r.trg); b != 0 {
				t.Errorf("untagged damage should not be buffed, got %v", b)
			}
			// 20s from the Isotoma's creation, 25 frames after the skill
			r.advance(start + 25 + 1200 - 1 - r.core.F)
			if b := dmgBonus(oth, attacks.AttackTagNormal, 25, r.trg); !near(b, solar) {
				t.Errorf("solar buff should still be active, got %v", b)
			}
			r.advance(1)
			if b := dmgBonus(oth, attacks.AttackTagNormal, 25, r.trg); b != 0 {
				t.Errorf("solar buff should have ended, got %v", b)
			}
		})
	}
}

func TestA1HexereiFlatDmg(t *testing.T) {
	for _, hex := range []bool{false, true} {
		r := newRig(t, rigOpt{hexerei: hex, partnerHexerei: true})
		r.exec(action.ActionSkill)
		r.advance(40)
		// the first cast hit creates the first Silver Isotoma, so it is not boosted
		casts := r.hitsByAbil(skillAbilInitial)
		if len(casts) != 1 {
			t.Fatalf("hexerei=%v: expected 1 cast hit, got %v", hex, len(casts))
		}
		if casts[0].FlatDmg != 0 {
			t.Errorf("hexerei=%v: first cast hit should have no flat dmg, got %v", hex, casts[0].FlatDmg)
		}
		r.poke(r.hexIdx)
		r.advance(5)
		blossoms := r.hitsByAbil(skillAbilTick)
		if len(blossoms) != 1 {
			t.Fatalf("hexerei=%v: expected 1 transient blossom, got %v", hex, len(blossoms))
		}
		want := 0.0
		if hex {
			want = 2.4 * r.def()
		}
		if !near(blossoms[0].FlatDmg, want) {
			t.Errorf("hexerei=%v: expected flat dmg %v, got %v", hex, want, blossoms[0].FlatDmg)
		}
		// on a recast only Transient Blossoms get the bonus
		r.advance(240)
		if hex && r.silvers() == 0 {
			t.Fatal("expected a silver isotoma before the recast")
		}
		r.exec(action.ActionSkill)
		r.advance(40)
		casts = r.hitsByAbil(skillAbilInitial)
		if len(casts) != 2 {
			t.Fatalf("hexerei=%v: expected 2 cast hits, got %v", hex, len(casts))
		}
		if casts[1].FlatDmg != 0 {
			t.Errorf("hexerei=%v: recast hit should have no flat dmg, got %v", hex, casts[1].FlatDmg)
		}
		if hex && r.silvers() == 0 {
			t.Fatal("expected a silver isotoma after the recast")
		}
		// the next Transient Blossom is boosted again
		r.poke(r.hexIdx)
		r.advance(5)
		blossoms = r.hitsByAbil(skillAbilTick)
		if len(blossoms) != 2 {
			t.Fatalf("hexerei=%v: expected 2 transient blossoms, got %v", hex, len(blossoms))
		}
		if want = 0.0; hex {
			want = 2.4 * r.def()
		}
		if !near(blossoms[1].FlatDmg, want) {
			t.Errorf("hexerei=%v: second blossom expected flat dmg %v, got %v", hex, want, blossoms[1].FlatDmg)
		}
		// other characters' skill hits are not affected
		if got := r.flatOnHit(r.hexIdx, attacks.AttackTagElementalArt, skillAbilTick); got != 0 {
			t.Errorf("hexerei=%v: partner skill hit got flat dmg %v", hex, got)
		}
		// nor is the Elemental Burst
		if got := r.flatOnHit(r.aIdx, attacks.AttackTagElementalBurst, burstAbilBlossom); got != 0 {
			t.Errorf("hexerei=%v: burst hit got A1 flat dmg %v", hex, got)
		}
	}
}

// With no Solar Isotoma on the field, a Silver Isotoma generates the Transient
// Blossoms instead.
func TestSilverGeneratesBlossomsWithoutSolar(t *testing.T) {
	for _, hex := range []bool{false, true} {
		r := newRig(t, rigOpt{hexerei: hex, partnerHexerei: true})
		r.exec(action.ActionSkill)
		r.advance(40)
		if !r.core.Constructs.Destroy(r.albedo.lastConstruct) {
			t.Fatal("could not destroy the solar isotoma")
		}
		if r.albedo.skillActive {
			t.Fatal("solar isotoma should be gone")
		}
		r.advance(130) // past the 2s cooldown
		before := len(r.hitsByAbil(skillAbilTick))
		r.poke(r.hexIdx)
		r.advance(5)
		got := len(r.hitsByAbil(skillAbilTick)) - before
		want := 0
		if hex {
			want = 1
		}
		if got != want {
			t.Errorf("hexerei=%v: expected %v transient blossoms, got %v", hex, want, got)
		}
	}
}

func TestC1HexereiDef(t *testing.T) {
	for _, hex := range []bool{false, true} {
		r := newRig(t, rigOpt{cons: 1, hexerei: hex})
		base := r.def()
		r.exec(action.ActionSkill)
		start := r.core.F
		r.advance(1)
		want := base
		if hex {
			want = 1.5 * base
		}
		if !near(r.def(), want) {
			t.Errorf("hexerei=%v: expected DEF %v, got %v", hex, want, r.def())
		}
		// gone after 20s
		r.advance(start + 1200 + 1 - r.core.F)
		if !near(r.def(), base) {
			t.Errorf("hexerei=%v: DEF bonus should end after 20s, got %v", hex, r.def())
		}
	}
}

// C1 restores Energy for the Solar Isotoma's Transient Blossoms only. The
// Silver Isotoma's still grant Fatal Reckoning stacks.
func TestC1EnergyFromSolarBlossomsOnly(t *testing.T) {
	for _, hex := range []bool{false, true} {
		r := newRig(t, rigOpt{cons: 2, hexerei: hex, partnerHexerei: true})
		var gained []float64
		r.core.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
			if args[3].(string) == "albedo-c1" {
				gained = append(gained, args[2].(float64))
			}
		}, "test-c1-energy")
		r.exec(action.ActionSkill)
		r.advance(40)
		r.poke(r.hexIdx)
		r.advance(5)
		if n := len(r.hitsByAbil(skillAbilTick)); n != 1 {
			t.Fatalf("hexerei=%v: expected 1 solar blossom, got %v", hex, n)
		}
		if len(gained) != 1 || !near(gained[0], 1.2) {
			t.Errorf("hexerei=%v: solar blossom should restore 1.2 energy once, got %v", hex, gained)
		}
		if !hex {
			continue
		}
		if !r.core.Constructs.Destroy(r.albedo.lastConstruct) {
			t.Fatal("could not destroy the solar isotoma")
		}
		r.advance(130) // past the 2s cooldown
		r.poke(r.hexIdx)
		r.advance(5)
		if n := len(r.hitsByAbil(skillAbilTick)); n != 2 {
			t.Fatalf("expected a silver blossom after the solar one, got %v blossoms", n)
		}
		if len(gained) != 1 {
			t.Errorf("silver blossom should restore no energy, got %v", gained[1:])
		}
		if r.albedo.c2stacks != 2 {
			t.Errorf("silver blossom should grant a C2 stack: want 2 stacks, got %v", r.albedo.c2stacks)
		}
	}
}

func TestC2HexereiOffField(t *testing.T) {
	for _, hex := range []bool{false, true} {
		// Secret Rite is not needed: the partner is not Hexerei
		r := newRig(t, rigOpt{cons: 2, hexerei: hex, trgNearPlayer: true})
		r.exec(action.ActionSkill)
		r.advance(40)
		r.core.Player.SetActive(r.hexIdx)
		// one Transient Blossom per 2s; poke until 4 stacks have been gained
		for range 9 * 60 / 30 {
			r.poke(r.hexIdx)
			r.advance(30)
			if len(r.hitsByAbil(c2HexBlossomAbil)) > 0 {
				break
			}
		}
		r.advance(60)
		got := r.hitsByAbil(c2HexBlossomAbil)
		if !hex {
			if len(got) != 0 {
				t.Errorf("hexerei off: expected no off-field blossoms, got %v", len(got))
			}
			if r.albedo.c2stacks != 4 {
				t.Errorf("hexerei off: stacks should stay at 4, got %v", r.albedo.c2stacks)
			}
			continue
		}
		if len(got) != 3 {
			t.Fatalf("expected 3 off-field fatal blossoms, got %v", len(got))
		}
		for _, h := range got {
			if h.Mult != 3 || !h.UseDef || h.AttackTag != attacks.AttackTagElementalBurst || h.Element != attributes.Geo {
				t.Errorf("unexpected blossom attack: mult %v usedef %v tag %v element %v", h.Mult, h.UseDef, h.AttackTag, h.Element)
			}
		}
		if r.albedo.c2stacks > 1 {
			t.Errorf("stacks should have been consumed, got %v", r.albedo.c2stacks)
		}
		// Homuncular Nature: EM +125 for the party
		for _, idx := range []int{r.aIdx, r.hexIdx, r.othIdx} {
			if !r.core.Player.ByIndex(idx).StatModIsActive("albedo-a4") {
				t.Errorf("char %v: expected the A4 EM bonus", idx)
			}
		}
	}
}

// Stacks gained on-field bloom when Albedo leaves the field.
func TestC2HexereiOnSwap(t *testing.T) {
	r := newRig(t, rigOpt{cons: 2, hexerei: true, trgNearPlayer: true})
	a := r.albedo
	a.AddStatus(c2key, 1800, true)
	a.c2stacks = 4
	a.c2HexereiOffField()
	r.advance(60)
	if n := len(r.hitsByAbil(c2HexBlossomAbil)); n != 0 {
		t.Fatalf("no blossoms while Albedo is on-field, got %v", n)
	}
	r.core.Player.SetActive(r.hexIdx)
	r.core.Events.Emit(event.OnCharacterSwap, r.aIdx, r.hexIdx)
	r.advance(60)
	if n := len(r.hitsByAbil(c2HexBlossomAbil)); n != 3 {
		t.Errorf("expected 3 blossoms after swapping out, got %v", n)
	}
	if a.c2stacks != 0 {
		t.Errorf("expected stacks consumed, got %v", a.c2stacks)
	}
}

func TestC4HexereiJump(t *testing.T) {
	r := newRig(t, rigOpt{cons: 4, hexerei: true, partnerHexerei: true})
	r.exec(action.ActionSkill)
	r.advance(40)
	before := r.silvers()
	if before == 0 {
		t.Fatal("expected a silver isotoma")
	}
	r.exec(action.ActionJump)
	if r.silvers() != before-1 {
		t.Errorf("jump should destroy one silver: %v -> %v", before, r.silvers())
	}
	active := r.core.Player.ActiveChar()
	if !active.StatusIsActive(c4HexKey) {
		t.Fatal("expected the plunge buff on the jumping character")
	}
	// only the ground impact (the hit that applies Geo/element) gets the extra 30%
	diff := dmgBonus(active, attacks.AttackTagPlunge, 25, r.trg) - dmgBonus(active, attacks.AttackTagPlunge, 0, r.trg)
	if !near(diff, 0.3) {
		t.Errorf("expected +30%% on ground impact only, got %v", diff)
	}
	// removed 0.1s after a ground impact hit
	r.core.Events.Emit(event.OnEnemyDamage, r.trg, &info.AttackEvent{
		Info: info.AttackInfo{ActorIndex: active.Index(), AttackTag: attacks.AttackTagPlunge, Durability: 25},
	}, 1.0, false)
	r.advance(5)
	if !active.StatusIsActive(c4HexKey) {
		t.Error("buff should still be active 5 frames after the hit")
	}
	r.advance(1)
	if active.StatusIsActive(c4HexKey) {
		t.Error("buff should be removed 0.1s after the ground impact")
	}

	// otherwise it lasts 3s
	r2 := newRig(t, rigOpt{cons: 4, hexerei: true, partnerHexerei: true})
	r2.exec(action.ActionSkill)
	r2.advance(40)
	r2.exec(action.ActionJump)
	act2 := r2.core.Player.ActiveChar()
	r2.advance(180)
	if !act2.StatusIsActive(c4HexKey) {
		t.Error("buff should last 3s")
	}
	r2.advance(1)
	if act2.StatusIsActive(c4HexKey) {
		t.Error("buff should end after 3s")
	}
}

func TestC6HexereiBurst(t *testing.T) {
	for _, partnerHex := range []bool{false, true} {
		r := newRig(t, rigOpt{cons: 6, hexerei: true, partnerHexerei: partnerHex})
		r.exec(action.ActionSkill)
		r.advance(40)
		hadSilver := r.silvers() > 0
		if hadSilver != partnerHex {
			t.Fatalf("partnerHex=%v: silver present = %v", partnerHex, hadSilver)
		}
		r.albedo.AddEnergy("test", 40)
		r.exec(action.ActionBurst)
		if r.silvers() != 0 {
			t.Errorf("burst should destroy all silvers, %v left", r.silvers())
		}
		r.advance(200)
		def := r.def()
		wantBurst, wantBlossom := 0.0, 0.0
		if partnerHex {
			// 4 Fatal Reckoning stacks at 30% DEF each on every burst hit, and
			// +250% DEF on the Fatal Blossoms only
			wantBurst = 4 * 0.3 * def
			wantBlossom = 4*0.3*def + 2.5*def
		}
		burst := r.hitsByAbil(burstAbilInitial)
		if len(burst) != 1 {
			t.Fatalf("expected 1 burst hit, got %v", len(burst))
		}
		if !near(burst[0].FlatDmg, wantBurst) {
			t.Errorf("partnerHex=%v: burst flat dmg want %v got %v", partnerHex, wantBurst, burst[0].FlatDmg)
		}
		blossoms := r.hitsByAbil(burstAbilBlossom)
		if len(blossoms) == 0 {
			t.Fatal("expected fatal blossoms")
		}
		for _, h := range blossoms {
			if !near(h.FlatDmg, wantBlossom) {
				t.Errorf("partnerHex=%v: blossom flat dmg want %v got %v", partnerHex, wantBlossom, h.FlatDmg)
			}
		}
		if r.albedo.StatusIsActive(c6HexKey) != partnerHex {
			t.Errorf("partnerHex=%v: c6 status active = %v", partnerHex, r.albedo.StatusIsActive(c6HexKey))
		}
	}
}

// The C6 bonus applies to every Fatal Blossom while it lasts, never to Tectonic
// Tide's initial hit.
func TestC6HexereiFatalBlossomDmg(t *testing.T) {
	for _, hex := range []bool{false, true} {
		r := newRig(t, rigOpt{cons: 6, hexerei: hex, partnerHexerei: true})
		a := r.albedo
		a.AddStatus(c6HexKey, c6HexDur, true)
		want := 0.0
		if hex {
			want = 2.5 * r.def()
		}
		if got := r.flatOnHit(r.aIdx, attacks.AttackTagElementalBurst, burstAbilBlossom); !near(got, want) {
			t.Errorf("hexerei=%v: fatal blossom want %v got %v", hex, want, got)
		}
		if got := r.flatOnHit(r.aIdx, attacks.AttackTagElementalBurst, burstAbilInitial); got != 0 {
			t.Errorf("hexerei=%v: Tectonic Tide's initial hit should get no C6 bonus, got %v", hex, got)
		}
		if got := r.flatOnHit(r.aIdx, attacks.AttackTagElementalArt, skillAbilTick); got != 0 {
			t.Errorf("hexerei=%v: skill hit should get no C6 bonus, got %v", hex, got)
		}
		if got := r.flatOnHit(r.hexIdx, attacks.AttackTagElementalBurst, burstAbilBlossom); got != 0 {
			t.Errorf("hexerei=%v: partner burst should get no C6 bonus, got %v", hex, got)
		}
		// the Hexerei C2 Fatal Blossoms are Elemental Burst DMG
		if hex {
			r.core.Player.SetActive(r.hexIdx)
			a.AddStatus(c2key, 1800, true)
			a.c2stacks = 4
			a.c2HexereiOffField()
			r.advance(60)
			got := r.hitsByAbil(c2HexBlossomAbil)
			if len(got) != 3 {
				t.Fatalf("expected 3 off-field blossoms, got %v", len(got))
			}
			for _, h := range got {
				if !near(h.FlatDmg, want) {
					t.Errorf("c2 blossom flat dmg want %v got %v", want, h.FlatDmg)
				}
			}
		}
		if hex {
			checkLaterBurst(t, r)
		}
		// gone after 20s
		r.advance(c6HexDur)
		if got := r.flatOnHit(r.aIdx, attacks.AttackTagElementalBurst, burstAbilBlossom); got != 0 {
			t.Errorf("hexerei=%v: C6 bonus should end after 20s, got %v", hex, got)
		}
	}
}

// a later burst without a Silver Isotoma: no stacks cleared, Fatal Blossoms
// still get the 250% DEF
func checkLaterBurst(t *testing.T, r *rig) {
	a := r.albedo
	r.core.Player.SetActive(r.aIdx)
	a.c2stacks = 0
	r.exec(action.ActionSkill)
	r.advance(40)
	a.destroyAllSilvers()
	a.c2stacks = 0
	a.AddEnergy("test", 80)
	r.exec(action.ActionBurst)
	r.advance(200)
	if !a.StatusIsActive(c6HexKey) {
		t.Fatal("test setup: the C6 bonus should still be active")
	}
	initial := r.hitsByAbil(burstAbilInitial)
	if len(initial) != 1 {
		t.Fatalf("expected 1 burst hit, got %v", len(initial))
	}
	if initial[0].FlatDmg != 0 {
		t.Errorf("later burst: initial hit should have no flat dmg, got %v", initial[0].FlatDmg)
	}
	blossoms := r.hitsByAbil(burstAbilBlossom)
	if len(blossoms) == 0 {
		t.Fatal("expected fatal blossoms")
	}
	for i := range blossoms {
		h := &blossoms[i]
		if !near(h.FlatDmg, 2.5*r.def()) {
			t.Errorf("later burst: blossom flat dmg want %v got %v", 2.5*r.def(), h.FlatDmg)
		}
	}
}

// The Hexerei C2 blossoms land 0.50s, 0.63s and 0.76s after the trigger.
func TestC2HexereiBlossomTiming(t *testing.T) {
	r := newRig(t, rigOpt{cons: 2, hexerei: true, trgNearPlayer: true})
	a := r.albedo
	var frames []int
	r.core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Abil == c2HexBlossomAbil {
			frames = append(frames, r.core.F)
		}
	}, "test-c2-frames")
	r.core.Player.SetActive(r.hexIdx)
	start := r.core.F
	a.AddStatus(c2key, 1800, true)
	a.c2stacks = 4
	a.c2HexereiOffField()
	r.advance(60)
	want := []int{30, 38, 46}
	if len(frames) != len(want) {
		t.Fatalf("expected %v blossoms, got %v", len(want), len(frames))
	}
	for i, f := range frames {
		if f-start != want[i] {
			t.Errorf("blossom %v: expected to land %v frames after the trigger, got %v", i, want[i], f-start)
		}
	}
}

// The Secret Rite party buffs are extended by the member's hitlag.
func TestSecretRiteBuffsHitlag(t *testing.T) {
	r := newRig(t, rigOpt{hexerei: true, partnerHexerei: true})
	r.exec(action.ActionSkill)
	start := r.core.F
	r.advance(40)
	hex := r.core.Player.ByIndex(r.hexIdx)
	without := dmgBonus(hex, attacks.AttackTagNormal, 25, r.trg)
	if without == 0 {
		t.Fatal("expected the Secret Rite buffs")
	}
	// 60 frames of hitlag at factor 0.01 extend the buffs by 59.4 frames
	hex.ApplyHitlag(0.01, 60)
	r.advance(start + 25 + 1200 + 30 - r.core.F)
	if b := dmgBonus(hex, attacks.AttackTagNormal, 25, r.trg); b == 0 {
		t.Error("buffs should have been extended by hitlag")
	}
	// the member without hitlag lost the solar buff on time
	oth := r.core.Player.ByIndex(r.othIdx)
	if b := dmgBonus(oth, attacks.AttackTagNormal, 25, r.trg); b != 0 {
		t.Errorf("solar buff on a member without hitlag should have ended, got %v", b)
	}
}
