package anastasya

import (
	"math"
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
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/shortcut"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Expected values are from the talent text, level 10 unless stated. Hit marks come from frames.go.

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

type rig struct {
	c       *core.Core
	a       *char
	partner int
	enemy   *enemy.Enemy
	hits    map[string][]*info.AttackEvent
}

// newRig: Anastasya (talents 10/10/10, CRIT Rate removed) and Xiangling (Pyro), with Anastasya
// active.
func newRig(t *testing.T, cons int) *rig {
	t.Helper()
	c, _ := core.New(core.Opt{Seed: 1})
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)

	prof := testhelper.DefaultProfile(keys.Anastasya, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Base.Ascension = 6
	prof.Talents = info.TalentProfile{Attack: 10, Skill: 10, Burst: 10}
	prof.Stats[attributes.CR] = -1
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatal(err)
	}
	partner, err := c.AddChar(testhelper.DefaultProfile(keys.Xiangling, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Combat.DefaultTarget = e.Key()

	r := &rig{
		c:       c,
		a:       c.Player.ByIndex(idx).Character.(*char),
		partner: partner,
		enemy:   e,
		hits:    map[string][]*info.AttackEvent{},
	}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		r.hits[atk.Info.Abil] = append(r.hits[atk.Info.Abil], atk)
	}, "test-hits")
	return r
}

func (r *rig) tick(n int) {
	for range n {
		r.c.F++
		r.c.Tick()
	}
}

func (r *rig) wait(next action.Action) {
	for range 3600 {
		if !r.c.Player.IsAnimationLocked(next) && r.c.Player.SwapCD == 0 {
			return
		}
		r.tick(1)
	}
}

func (r *rig) exec(t *testing.T, a action.Action, k keys.Char, p map[string]int) {
	t.Helper()
	r.wait(a)
	if p == nil {
		p = map[string]int{}
	}
	if err := r.c.Player.ReadyCheck(a, k, p); err != nil {
		t.Fatalf("%v not ready: %v", a, err)
	}
	if err := r.c.Player.Exec(a, k, p); err != nil {
		t.Fatalf("%v: %v", a, err)
	}
}

func (r *rig) tap(t *testing.T) { r.exec(t, action.ActionSkill, keys.Anastasya, nil) }
func (r *rig) hold(t *testing.T) {
	r.exec(t, action.ActionSkill, keys.Anastasya, map[string]int{"hold": 1})
}

func (r *rig) burst(t *testing.T) {
	t.Helper()
	r.a.Energy = r.a.EnergyMax
	r.a.ResetActionCooldown(action.ActionBurst)
	r.exec(t, action.ActionBurst, keys.Anastasya, nil)
}

func (r *rig) swapTo(t *testing.T, k keys.Char) {
	t.Helper()
	r.exec(t, action.ActionSwap, k, nil)
	r.tick(r.c.Player.Delays.Swap + 1)
}

func (r *rig) partnerKey() keys.Char { return r.c.Player.ByIndex(r.partner).Base.Key }

// a party member's Stellar Glimmer hit landing
func (r *rig) partnerStellarHit(tag attacks.AttackTag) {
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: tag}}
	r.c.Events.Emit(event.OnEnemyDamage, r.enemy, atk, 1.0, false)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// textNear: the talent text shows 6 significant digits
func textNear(a, b float64) bool { return math.Abs(a-b) <= 5e-6*b }

func TestTalentRows(t *testing.T) {
	const lv10 = 9
	for _, tc := range []struct {
		name string
		row  []float64
		want float64
	}{
		{"N1", attack[0], 0.783173},
		{"N3", attack[2], 0.499069},
		{"N5", attack[4], 1.29899},
		{"aimed", aim, 0.867},
		{"fully-charged", aimFull, 2.232},
		{"plunge", plunge, 1.12336},
		{"low plunge", lowPlunge, 2.24624},
		{"high plunge", highPlunge, 2.80568},
		{"tap", skillTap, 2.1276},
		{"hold", skillHold, 2.8368},
		{"crown", skillCrown, 1.152},
		{"crown ssc", skillCrownSSC, 0.6048},
		{"crown ssw", skillCrownSSw, 0.9072},
		{"spear 1", lance[0], 1.12857},
		{"spear 5", lance[4], 0.63779},
		{"spear 1 ssc", skillLance1SSC, 0.780051},
		{"spear 1 ssw", skillLance1SSw, 1.17008},
		{"spear 5 ssc", skillLance5SSC, 1.38368},
		{"spear 5 ssw", skillLance5SSw, 2.07552},
		{"to the new world", burstLove, 3.6072},
		{"to the new world bonus", burstLoveBonus, 0.3},
		{"crown additional ssc", burstCrownSSC, 0.2016},
		{"triumph ssc", burstTriumphSSC, 4.008},
		{"triumph ssw", burstTriumphSSw, 6.012},
		{"evernight ssc", burstHonorSSC, 5.6112},
		{"doom 1 cryo", burstDoom1, 0.48096},
		{"doom 1 ssc", burstDoom1SSC, 1.2024},
		{"doom 2 ssc", burstDoom2SSC, 2.004},
		{"doom 3 ssc", burstDoom3SSC, 2.8056},
		{"doom 3 ssw", burstDoom3SSw, 4.2084},
	} {
		if len(tc.row) != 15 {
			t.Errorf("%v: %d levels, expected 15", tc.name, len(tc.row))
		}
		if !textNear(tc.row[lv10], tc.want) {
			t.Errorf("%v at Lv10: %v, expected %v", tc.name, tc.row[lv10], tc.want)
		}
	}
	if skillCrownDur != 20 || skillHonorDur != 15 || skillCD != 15 || burstLoveDur != 20 || burstHonorDur != 14 || burstCD != 18 {
		t.Error("a duration or cooldown row is wrong")
	}
}

func TestBaseStats(t *testing.T) {
	base, err := character.AvatarBaseStat(info.CharacterBase{Level: 90, MaxLevel: 90, Ascension: 6}, catalog.CharacterMap[keys.Anastasya])
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		stat attributes.Stat
		want float64
	}{
		{attributes.BaseHP, 12736},
		{attributes.BaseATK, 356},
		{attributes.BaseDEF, 779},
	} {
		if got := math.Round(base[tc.stat]); got != tc.want {
			t.Errorf("Lv90 %v: %v, expected %v", tc.stat, got, tc.want)
		}
	}
	if shortcut.CharNameToKey["anastasya"] != keys.Anastasya {
		t.Error("no shortcut")
	}
	r := newRig(t, 0)
	if r.a.Base.Element != attributes.Cryo || r.a.Weapon.Class != info.WeaponClassBow {
		t.Errorf("element %v, weapon class %v", r.a.Base.Element, r.a.Weapon.Class)
	}
	if r.a.EnergyMax != 50 || r.a.BurstCon != 3 || r.a.SkillCon != 5 {
		t.Errorf("energy %v, burst con %v, skill con %v", r.a.EnergyMax, r.a.BurstCon, r.a.SkillCon)
	}
}

// Tap: the Blessing of Love and the Palestar Crown: 2 instances of AoE Cryo DMG every 2s, 20s.
func TestTapCrown(t *testing.T) {
	r := newRig(t, 0)
	r.tap(t)
	if r.a.blessing() != blessLove {
		t.Fatal("tap did not give the Blessing of Love")
	}
	r.tick(skillTapHitmark + 1)
	if h := r.hits[skillAbil]; len(h) != 1 || !textNear(h[0].Info.Mult, 2.1276) {
		t.Fatalf("tap hit: %v", h)
	}
	if !r.a.crownLive() {
		t.Fatal("no Palestar Crown")
	}
	r.tick(crownFirst + crownGap + 2)
	h := r.hits[crownAbil]
	if len(h) != 2 {
		t.Fatalf("%d Crown instances after one attack, expected 2", len(h))
	}
	if !textNear(h[0].Info.Mult, 1.152) || h[0].Info.Element != attributes.Cryo {
		t.Fatalf("Crown instance %+v", h[0].Info)
	}
	r.tick(20 * 60)
	if r.a.crownLive() {
		t.Fatal("the Crown lasted longer than 20s")
	}
	n := len(r.hits[crownAbil])
	r.tick(300)
	if len(r.hits[crownAbil]) != n {
		t.Fatal("the Crown attacked after it ended")
	}
}

// In Radiance the second instance of each Crown attack is the corresponding Stellar Glimmer DMG.
func TestCrownInRadiance(t *testing.T) {
	r := newRig(t, 0)
	r.tap(t)
	r.a.AddStatus(reactable.PolestarFieldKey, 3600, false)
	r.tick(skillTapHitmark + crownFirst + crownGap + 3)
	ssc := r.hits[crownAbil+stellarConductText]
	if len(ssc) != 1 || ssc[0].Info.AttackTag != attacks.AttackTagDirectStellarConduct || !textNear(ssc[0].Info.Mult, 0.6048) {
		t.Fatalf("Stellar-Conduct instance: %v", ssc)
	}
	if ssc[0].Info.Element != attributes.Cryo || ssc[0].Info.Durability != 0 || ssc[0].Info.IgnoreDefPercent != 1 {
		t.Fatalf("Stellar-Conduct instance %+v", ssc[0].Info)
	}
	if n := len(r.hits[crownAbil]); n != 1 {
		t.Fatalf("%d Cryo instances, expected 1", n)
	}

	r = newRig(t, 0)
	r.tap(t)
	r.a.AddStatus(reactable.RadianceSwirlKey, 3600, false)
	r.tick(skillTapHitmark + crownFirst + crownGap + 3)
	ssw := r.hits[crownAbil+stellarSwirlText]
	if len(ssw) != 1 || ssw[0].Info.AttackTag != attacks.AttackTagDirectStellarSwirl || !textNear(ssw[0].Info.Mult, 0.9072) {
		t.Fatalf("Stellar Swirl instance: %v", ssw)
	}
}

// Hold: the Blessing of Honor (15s); Normal Attacks are the Blessed Spear string (1, 2, 1, 3, 3
// instances of AoE Cryo DMG that cannot be overridden), and no Charged Attacks.
func TestHoldSpear(t *testing.T) {
	r := newRig(t, 0)
	r.hold(t)
	if r.a.blessing() != blessHonor || r.a.crownLive() {
		t.Fatal("hold: expected the Blessing of Honor and no Crown")
	}
	r.tick(skillHoldHitmark + 1)
	if h := r.hits[skillAbil]; len(h) != 1 || !textNear(h[0].Info.Mult, 2.8368) {
		t.Fatalf("hold hit: %v", h)
	}
	for stage, n := range []int{1, 2, 1, 3, 3} {
		r.exec(t, action.ActionAttack, keys.Anastasya, nil)
		hm := lanceHitmarks[stage]
		r.tick(hm[len(hm)-1] + 2)
		abil := "Blessed Spear " + string(rune('0'+stage))
		h := r.hits[abil]
		if len(h) != n {
			t.Fatalf("stage %d: %d instances, expected %d", stage+1, len(h), n)
		}
		if i := h[0].Info; i.Element != attributes.Cryo || !i.IgnoreInfusion || i.AttackTag != attacks.AttackTagNormal || !textNear(i.Mult, lance[stage][9]) {
			t.Fatalf("stage %d: %+v", stage+1, i)
		}
	}
	if err := r.c.Player.ReadyCheck(action.ActionAim, keys.Anastasya, nil); err == nil {
		if _, err := r.a.Aimed(map[string]int{}); err == nil {
			t.Fatal("aimed shot allowed in the Blessing of Honor")
		}
	}
	r.tick(15 * 60)
	if r.a.blessing() != blessLove {
		t.Fatal("the Blessing of Honor lasted longer than 15s")
	}
}

func TestSpearInRadiance(t *testing.T) {
	r := newRig(t, 0)
	r.hold(t)
	r.a.AddStatus(reactable.PolestarFieldKey, 3600, false)
	r.a.NormalCounter = 4
	r.exec(t, action.ActionAttack, keys.Anastasya, nil)
	r.tick(lanceHitmarks[4][2] + 2)
	if n := len(r.hits["Blessed Spear 4"]); n != 2 {
		t.Fatalf("%d Cryo instances, expected 2", n)
	}
	h := r.hits["Blessed Spear 4"+stellarConductText]
	if len(h) != 1 || !textNear(h[0].Info.Mult, 1.38368) || h[0].Info.AttackTag != attacks.AttackTagDirectStellarConduct {
		t.Fatalf("final instance: %v", h)
	}
}

// The Crown and the spear have their own attack groups; the 5 Cryo hits of Doom's first stage
// share one tag in the standard group.
func TestICD(t *testing.T) {
	if got := attacks.ICDGroupResetTimer[attacks.ICDGroupAnastasyaCrown]; got != 96 {
		t.Errorf("Crown reset %d, expected 1.6s", got)
	}
	if seq := attacks.ICDGroupEleApplicationSequence[attacks.ICDGroupAnastasyaCrown]; len(seq) != 2 || seq[0] != 1 || seq[1] != 0 {
		t.Errorf("Crown sequence %v, expected [1 0]", seq)
	}
	if got := attacks.ICDGroupResetTimer[attacks.ICDGroupAnastasyaLance]; got != 150 {
		t.Errorf("spear reset %d, expected 2.5s", got)
	}
	seq := attacks.ICDGroupEleApplicationSequence[attacks.ICDGroupAnastasyaLance]
	if len(seq) != 8 {
		t.Fatalf("spear sequence %v, expected 8 entries", seq)
	}
	for i, v := range seq {
		if want := float64((i + 1) % 2); v != want {
			t.Errorf("spear sequence %v: entry %d is %v, expected %v", seq, i, v, want)
		}
	}
}

// 5 particles, once per 15s; a Skill pressed exactly off cooldown still generates them.
func TestParticles(t *testing.T) {
	r := newRig(t, 0)
	total := 0.0
	r.c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		total += args[0].(character.Particle).Num
	}, "test-particles")
	r.tap(t)
	r.tick(200)
	if total != 5 {
		t.Fatalf("%v particles, expected 5", total)
	}
	r.tick(15*60 - 200)
	r.tap(t)
	r.tick(200)
	if total != 10 {
		t.Fatalf("%v particles after a second Skill, expected 10", total)
	}
}

// To the New World: party Stellar Glimmer reaction DMG +30% for 20s, the Crown's timer paused,
// and 1 additional Crown instance considered Stellar-Conduct reaction DMG.
func TestToTheNewWorld(t *testing.T) {
	r := newRig(t, 0)
	partner := r.c.Player.ByIndex(r.partner)
	ssc := info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct}
	r.tap(t)
	if got := partner.ReactBonus(ssc); got != 0 {
		t.Fatalf("bonus %v before the Burst", got)
	}
	r.burst(t)
	for _, tag := range []attacks.AttackTag{attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl} {
		if got := partner.ReactBonus(info.AttackInfo{AttackTag: tag}); !near(got, 0.3) {
			t.Fatalf("%v bonus %v, expected 30%%", tag, got)
		}
	}
	if got := partner.ReactBonus(info.AttackInfo{AttackTag: attacks.AttackTagElementalArt}); got != 0 {
		t.Fatalf("a Skill hit got the bonus: %v", got)
	}
	r.tick(burstLoveHitmark + 1)
	if h := r.hits[tnwAbil]; len(h) != 1 || !textNear(h[0].Info.Mult, 3.6072) || h[0].Info.Durability != 25 {
		t.Fatalf("burst hit %v", h)
	}
	remaining := r.a.crownRemainNow()
	r.tick(10 * 60)
	if r.a.crownRemainNow() != remaining {
		t.Fatal("the Crown's timer ran during To the New World")
	}
	h := r.hits[crownAbil+" (To the New World)"+stellarConductText]
	if len(h) == 0 || !textNear(h[0].Info.Mult, 0.2016) {
		t.Fatalf("additional Crown instance %v", h)
	}
	r.tick(10*60 + 1)
	if got := partner.ReactBonus(ssc); got != 0 {
		t.Fatalf("bonus %v after 20s", got)
	}
}

// Her own Seal: full before the Burst ends gives Triumph on switch-in, once per Burst.
func TestSelfSealAndTriumph(t *testing.T) {
	r := newRig(t, 0)
	r.tap(t)
	r.burst(t)
	burstEnd := r.a.tnwUntil
	r.a.crownActive = false // the Crown's own Stellar hits would fill the gauge too
	r.swapTo(t, r.partnerKey())
	if !r.a.selfSealed() {
		t.Fatal("not Sealed after switching off-field")
	}
	if err := r.c.Player.ReadyCheck(action.ActionSwap, keys.Anastasya, nil); err == nil {
		t.Fatal("a Sealed character could be switched in")
	}
	if got := r.a.selfGaugeAt - r.a.selfSealSrc; got != 20*60 {
		t.Fatalf("gauge fills in %d f on time alone, expected 20s", got)
	}
	if r.a.selfSealUntil != burstEnd {
		t.Fatalf("with no hits the Seal ends at %d, expected the Burst's end %d", r.a.selfSealUntil, burstEnd)
	}

	before := r.a.selfGaugeAt
	r.partnerStellarHit(attacks.AttackTagDirectStellarConduct)
	if got := before - r.a.selfGaugeAt; got != 24 {
		t.Fatalf("one hit: %d f, expected 24 (0.4s)", got)
	}
	r.partnerStellarHit(attacks.AttackTagDirectStellarSwirl)
	if got := before - r.a.selfGaugeAt; got != 24 {
		t.Fatal("a hit within 0.1s counted")
	}
	r.tick(7)
	r.partnerStellarHit(attacks.AttackTagElementalArt)
	if got := before - r.a.selfGaugeAt; got != 24 {
		t.Fatal("a non-Stellar hit counted")
	}
	for i := 2; i <= 6; i++ {
		r.partnerStellarHit(attacks.AttackTagReactionStellarSwirl)
		if got, want := before-r.a.selfGaugeAt, 24*min(i, 5); got != want {
			t.Fatalf("after hit %d: %d f, expected %d", i, got, want)
		}
		r.tick(7)
	}
	r.tick(2 * 60)
	r.partnerStellarHit(attacks.AttackTagDirectStellarConduct)
	if got := before - r.a.selfGaugeAt; got != 24*6 {
		t.Fatalf("a hit in the next window: %d f in all, expected %d", got, 24*6)
	}

	r.a.shortenSelfSeal(10 * 60)
	r.tick(r.a.selfSealUntil - r.c.F + 1)
	if r.a.selfSealed() || !r.a.triumphReady() {
		t.Fatal("a full gauge did not end the Seal into Triumph")
	}
	if r.a.triumphUntil != burstEnd+5*60 {
		t.Fatalf("Triumph until %d, expected the Burst's end %d + 5s", r.a.triumphUntil, burstEnd)
	}
	r.swapTo(t, keys.Anastasya)
	r.tick(triumphHitmark + 40)
	h := r.hits[triumphAbil+stellarConductText]
	if len(h) != 1 || !textNear(h[0].Info.Mult, 4.008) || h[0].Info.AttackTag != attacks.AttackTagDirectStellarConduct {
		t.Fatalf("Triumph %v", h)
	}
	if r.c.F >= burstEnd {
		t.Fatal("setup: the Burst should still be active")
	}
	r.swapTo(t, r.partnerKey())
	if r.a.selfSealed() || r.a.triumphReady() {
		t.Fatal("a second Seal or Triumph in one Burst")
	}

	// the Burst ends first: no Triumph
	r = newRig(t, 0)
	r.tap(t)
	r.burst(t)
	r.a.crownActive = false
	r.swapTo(t, r.partnerKey())
	r.tick(r.a.selfSealUntil - r.c.F + 1)
	if r.a.selfSealed() || r.a.triumphReady() {
		t.Fatalf("sealed %v, triumph %v after the gauge did not fill", r.a.selfSealed(), r.a.triumphReady())
	}
	r.swapTo(t, keys.Anastasya)
	r.tick(triumphHitmark + 40)
	if len(r.hits[triumphAbil+stellarConductText]) != 0 {
		t.Fatal("Triumph without a full gauge")
	}
}

// The Evernight Seals the others; a full gauge unlocks Doom's 3 stages.
func TestEvernightAndDoom(t *testing.T) {
	r := newRig(t, 0)
	r.hold(t)
	r.tick(skillHoldHitmark + 1)
	r.burst(t)
	if !r.a.evernightOn || !r.a.othersSealed() {
		t.Fatal("no Evernight")
	}
	if got := r.a.evernightEnd - r.a.othersSrc; got != 14*60 {
		t.Fatalf("Evernight lasts %d f, expected 14s", got)
	}
	if got := r.a.othersGaugeAt - r.a.othersSrc; got != 24*60 {
		t.Fatalf("gauge fills in %d f on time alone, expected 24s", got)
	}
	if err := r.c.Player.ReadyCheck(action.ActionSwap, r.partnerKey(), nil); err == nil {
		t.Fatal("a Sealed member could be switched in")
	}
	r.tick(burstHonorHitmark + 2)
	h := r.hits[evernightAbil+stellarConductText]
	if len(h) != 1 || !textNear(h[0].Info.Mult, 5.6112) || h[0].Info.AttackTag != attacks.AttackTagDirectStellarConduct {
		t.Fatalf("Evernight hit %v", h)
	}
	held := r.a.honorRemainNow()
	r.tick(60)
	if r.a.honorRemainNow() != held {
		t.Fatal("the Blessing's timer ran during the Evernight")
	}

	for n, want := range sealHonorStage {
		before := r.a.othersGaugeAt
		r.exec(t, action.ActionAttack, keys.Anastasya, nil)
		if n == 4 {
			r.tick(sealHonorStage5Delay - 1)
			if r.a.othersGaugeAt != before {
				t.Fatal("the fifth stage's gain came before 0.65s")
			}
			r.tick(2)
		} else {
			r.tick(1)
		}
		if got := before - r.a.othersGaugeAt; got != want {
			t.Fatalf("stage %d: %d f, expected %d", n+1, got, want)
		}
	}
	r.tick(2)
	if r.a.othersSealed() || !r.a.doomReady() {
		t.Fatalf("after five stages: sealed %v, doom %v", r.a.othersSealed(), r.a.doomReady())
	}
	if r.a.doomUntil != r.a.evernightEnd {
		t.Fatal("Doom should last until the Burst ends")
	}
	if ok, _ := r.a.ActionReady(action.ActionSkill, nil); !ok {
		t.Fatal("Doom not ready while the Skill is on cooldown")
	}
	if err := r.c.Player.ReadyCheck(action.ActionSwap, r.partnerKey(), nil); err == nil {
		t.Fatal("a member whose selection would use Doom could be switched in")
	}

	var landed []int
	r.c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if args[1].(*info.AttackEvent).Info.Abil == doomAbil+" 1" {
			landed = append(landed, r.c.F)
		}
	}, "test-doom-frames")
	r.tap(t)
	r.tick(doom1Hitmark + doomHits*doomHitGap + 3)
	if len(landed) != 5 {
		t.Fatalf("%d Doom stage 1 Cryo hits, expected 5", len(landed))
	}
	for i := 1; i < 5; i++ {
		if got := landed[i] - landed[i-1]; got != 6 {
			t.Fatalf("Doom stage 1 hits %d and %d are %d f apart, expected 0.1s", i, i+1, got)
		}
	}
	if i := r.hits[doomAbil+" 1"][0].Info; i.AttackTag != attacks.AttackTagElementalArt || !textNear(i.Mult, 0.48096) {
		t.Fatalf("Doom stage 1 Cryo hit %+v", i)
	}
	if g := r.hits[doomAbil+stellarConductText]; len(g) != 1 || !textNear(g[0].Info.Mult, 1.2024) {
		t.Fatalf("Doom stage 1 Stellar hit %v", g)
	}
	r.tap(t)
	r.tick(doom2Hitmark + 3)
	if g := r.hits[doomAbil+stellarConductText]; len(g) != 2 || !textNear(g[1].Info.Mult, 2.004) {
		t.Fatalf("Doom stage 2 %v", g)
	}
	r.tap(t)
	r.tick(doom3Hitmark + 3)
	if g := r.hits[doomAbil+stellarConductText]; len(g) != 3 || !textNear(g[2].Info.Mult, 2.8056) {
		t.Fatalf("Doom stage 3 %v", g)
	}
	if r.a.evernightOn {
		t.Fatal("stage 3 did not end the Evernight")
	}
	before := r.a.honorRemainNow()
	r.tick(30)
	if r.a.honorRemainNow() >= before {
		t.Fatal("the Blessing's timer did not resume")
	}
	if err := r.c.Player.ReadyCheck(action.ActionSwap, r.partnerKey(), nil); err != nil && r.c.Player.SwapCD == 0 {
		t.Fatalf("member still blocked after Doom: %v", err)
	}
}

// With no spear stage the gauge never fills: no Doom, and everyone is released when the Burst ends.
// An unused Doom also ends with the Burst.
func TestEvernightWithoutDoom(t *testing.T) {
	r := newRig(t, 0)
	r.hold(t)
	r.burst(t)
	end := r.a.evernightEnd
	for r.c.F < end+2 {
		if r.a.doomReady() {
			t.Fatalf("Doom ready at %d without spear stages", r.c.F)
		}
		r.tick(1)
	}
	if r.a.evernightOn || r.a.othersSealed() {
		t.Fatal("the Evernight lasted longer than 14s")
	}

	r = newRig(t, 0)
	r.hold(t)
	r.burst(t)
	for range 5 {
		r.exec(t, action.ActionAttack, keys.Anastasya, nil)
	}
	r.tick(45)
	if !r.a.doomReady() {
		t.Fatal("setup: Doom should be ready")
	}
	r.tick(r.a.evernightEnd - r.c.F + 1)
	if r.a.doomReady() || r.a.evernightOn {
		t.Fatal("Doom outlasted the Burst")
	}
}

// A1: party CRIT DMG +12% for 20s; a Sealed member's Accolades are divided among the others.
func TestAccolades(t *testing.T) {
	r := newRig(t, 0)
	partner := r.c.Player.ByIndex(r.partner)
	me := r.c.Player.ByIndex(r.a.Index())
	base, mine := partner.Stat(attributes.CD), me.Stat(attributes.CD)
	r.tap(t)
	if got := partner.Stat(attributes.CD) - base; !near(got, 0.12) {
		t.Fatalf("partner CRIT DMG +%v, expected 12%%", got)
	}
	r.burst(t)
	r.swapTo(t, r.partnerKey())
	if got := partner.Stat(attributes.CD) - base; !near(got, 0.24) {
		t.Fatalf("partner +%v while she is Sealed, expected her share too", got)
	}
	if got := me.Stat(attributes.CD) - mine; got != 0 {
		t.Fatalf("she kept +%v while Sealed", got)
	}

	r = newRig(t, 0)
	partner = r.c.Player.ByIndex(r.partner)
	me = r.c.Player.ByIndex(r.a.Index())
	base, mine = partner.Stat(attributes.CD), me.Stat(attributes.CD)
	r.hold(t)
	r.burst(t)
	if got := me.Stat(attributes.CD) - mine; !near(got, 0.24) {
		t.Fatalf("she holds +%v with the other member Sealed, expected 24%%", got)
	}
	if got := partner.Stat(attributes.CD) - base; got != 0 {
		t.Fatalf("a Sealed member keeps +%v", got)
	}
	r.tick(20*60 + 2)
	if got := me.Stat(attributes.CD) - mine; got != 0 {
		t.Fatalf("+%v after 20s", got)
	}
}

// Stellar passive: party Stellar base DMG +0.7% per 100 ATK, at most 14%; A4: Stellar Swirl +10%;
// Radiance: Stellar Swirl for 8s after a Stellar Swirl.
func TestStellarPassiveAndA4(t *testing.T) {
	r := newRig(t, 0)
	if r.c.Flags.Custom[reactable.StellarConductEnableKey] != 1 || r.c.Flags.Custom[reactable.StellarSwirlEnableKey] != 1 {
		t.Fatal("Stellar reactions not enabled")
	}
	if r.c.Flags.Custom[reactable.PolestarFieldExtraStacksKey] != 1 || r.c.Flags.Custom[reactable.StellarVortexLevel2Key] != 1 {
		t.Fatal("A4 keys not set")
	}
	want := min(r.a.TotalAtk()/100*0.007, 0.14)
	for _, tag := range []attacks.AttackTag{attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl} {
		atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: tag}}
		r.c.Events.Emit(event.OnEnemyHit, r.enemy, atk)
		w := want
		if tag == attacks.AttackTagDirectStellarSwirl {
			w += 0.10
		}
		if !near(atk.Info.BaseDmgBonus, w) {
			t.Fatalf("%v base DMG bonus %v, expected %v", tag, atk.Info.BaseDmgBonus, w)
		}
	}
	contrib := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagReactionStellarSwirl}}
	r.c.Events.Emit(event.OnSpecialReactionContrib, r.enemy, contrib)
	if !near(contrib.Info.BaseDmgBonus, want+0.10) {
		t.Fatalf("Stellar Swirl reaction base DMG bonus %v, expected %v", contrib.Info.BaseDmgBonus, want+0.10)
	}
	// the final reaction attack is not changed again
	final := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagReactionStellarSwirl}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, final)
	if final.Info.BaseDmgBonus != 0 {
		t.Fatalf("the final reaction attack got +%v", final.Info.BaseDmgBonus)
	}

	r = newRig(t, 0)
	r.a.Base.Ascension = 0
	r.c.Flags.Custom[reactable.PolestarFieldExtraStacksKey] = 0
	if r.a.getRadiance() != radianceNone {
		t.Fatal("Radiance without a field or a swirl")
	}
	r.a.AddStatus(reactable.RadianceSwirlKey, 8*60, false)
	if r.a.getRadiance() != radianceStellarSwirl {
		t.Fatal("no Radiance: Stellar Swirl")
	}
	r.a.AddStatus(reactable.PolestarFieldKey, 60, false)
	if r.a.getRadiance() != radianceStellarConduct {
		t.Fatal("Radiance: Stellar-Conduct should be checked first")
	}
}

// C1: Accolades also give Cryo characters ATK +15% and others EM +60. C4: 130%.
func TestC1C4(t *testing.T) {
	r := newRig(t, 1)
	partner := r.c.Player.ByIndex(r.partner) // Pyro
	me := r.c.Player.ByIndex(r.a.Index())
	em, atk := partner.Stat(attributes.EM), me.Stat(attributes.ATKP)
	r.tap(t)
	if got := partner.Stat(attributes.EM) - em; !near(got, 60) {
		t.Fatalf("Pyro member EM +%v, expected 60", got)
	}
	if got := me.Stat(attributes.ATKP) - atk; !near(got, 0.15) {
		t.Fatalf("her ATK +%v, expected 15%%", got)
	}

	r = newRig(t, 4)
	partner = r.c.Player.ByIndex(r.partner)
	cd, em := partner.Stat(attributes.CD), partner.Stat(attributes.EM)
	r.tap(t)
	if got := partner.Stat(attributes.CD) - cd; !near(got, 0.12*1.3) {
		t.Fatalf("CRIT DMG +%v, expected 12%% x 130%%", got)
	}
	if got := partner.Stat(attributes.EM) - em; !near(got, 60*1.3) {
		t.Fatalf("EM +%v, expected 60 x 130%%", got)
	}
}

// C2: Elevation 5% on party Stellar Glimmer DMG; Love: Stellar Glimmer CRIT DMG +50% for 30s;
// Honor: Normal Attacks, The Evernight and Doom at 130% for 15s.
func TestC2(t *testing.T) {
	r := newRig(t, 0)
	r.tap(t)
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, atk)
	if atk.Info.Elevation != 0 || atk.Snapshot.Stats[attributes.CD] != 0 {
		t.Fatalf("C0: elevation %v, CRIT DMG %v", atk.Info.Elevation, atk.Snapshot.Stats[attributes.CD])
	}

	r = newRig(t, 2)
	r.tap(t)
	atk = &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, atk)
	if !near(atk.Info.Elevation, 0.05) || !near(atk.Snapshot.Stats[attributes.CD], 0.5) {
		t.Fatalf("C2 Love: elevation %v, CRIT DMG %v", atk.Info.Elevation, atk.Snapshot.Stats[attributes.CD])
	}
	contrib := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagReactionStellarSwirl}}
	r.c.Events.Emit(event.OnSpecialReactionContrib, r.enemy, contrib)
	if !near(contrib.Info.Elevation, 0.05) || !near(contrib.Snapshot.Stats[attributes.CD], 0.5) {
		t.Fatalf("C2 Love on a reaction contribution: elevation %v, CRIT DMG %v", contrib.Info.Elevation, contrib.Snapshot.Stats[attributes.CD])
	}
	r.tick(30*60 + 1)
	atk = &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, atk)
	if atk.Snapshot.Stats[attributes.CD] != 0 {
		t.Fatal("C2 Love lasted longer than 30s")
	}

	r = newRig(t, 2)
	r.hold(t)
	r.exec(t, action.ActionAttack, keys.Anastasya, nil)
	r.tick(lanceHitmarks[0][0] + 2)
	if h := r.hits["Blessed Spear 0"]; len(h) != 1 || !textNear(h[0].Info.Mult, 1.12857*1.3) {
		t.Fatalf("C2 Honor spear %v", h)
	}
}

// C6 Love: the next switch to another character triggers Triumph at 200%; party Stellar Glimmer
// Elevated 10% (on top of C2's 5%). C3 raises her Burst to Lv13.
func TestC6Love(t *testing.T) {
	r := newRig(t, 6)
	r.tap(t)
	r.swapTo(t, r.partnerKey())
	r.tick(triumphHitmark + 3)
	if h := r.hits[triumphAbil+stellarConductText]; len(h) != 1 || !textNear(h[0].Info.Mult, 4.73167*2) {
		t.Fatalf("C6 Triumph %v", h)
	}
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, atk)
	if !near(atk.Info.Elevation, 0.05+0.10) {
		t.Fatalf("elevation %v, expected 5%% + 10%%", atk.Info.Elevation)
	}
}

// C6 Honor: the next tapped Skill triggers Doom's third attack at 250%; her own Stellar Glimmer is
// Elevated 20%. C3 raises her Burst to Lv13.
func TestC6Honor(t *testing.T) {
	r := newRig(t, 6)
	r.hold(t)
	r.a.ResetActionCooldown(action.ActionSkill)
	r.tap(t)
	r.tick(skillTapHitmark + 3)
	h := r.hits[c6DoomAbil+stellarConductText]
	if len(h) != 1 || !textNear(h[0].Info.Mult, 3.31217*2.5) {
		t.Fatalf("C6 Doom %v", h)
	}
	if !near(h[0].Info.Elevation, 0.05+0.20) {
		t.Fatalf("elevation %v, expected 5%% + 20%%", h[0].Info.Elevation)
	}
	// the others are not Sealed: she is considered to hold the partner's Accolade too, with C1's
	// ATK (she is Cryo) and C4's 130%; C2 Love adds its 50% CRIT DMG to Stellar Glimmer DMG
	me := r.c.Player.ByIndex(r.a.Index())
	if got, want := h[0].Snapshot.Stats[attributes.CD], me.Stat(attributes.CD)+0.5+0.12*1.3; !near(got, want) {
		t.Fatalf("C6 Doom CRIT DMG %v, expected %v", got, want)
	}
	if got, want := h[0].Snapshot.Stats[attributes.ATKP], me.Stat(attributes.ATKP)+0.15*1.3; !near(got, want) {
		t.Fatalf("C6 Doom ATK%% %v, expected %v", got, want)
	}
}

// OnSkill: a Doom stage is one Skill use (Player.Exec emits it); switching her in for Triumph is a
// Skill use by her; C6 Love's Triumph on another character's switch-in is not a Skill use.
func TestOnSkillEvents(t *testing.T) {
	count := func(r *rig) *[]int {
		var by []int
		r.c.Events.Subscribe(event.OnSkill, func(args ...any) {
			by = append(by, r.c.Player.Active())
		}, "test-onskill")
		return &by
	}

	r := newRig(t, 0)
	r.hold(t)
	r.tick(skillHoldHitmark + 1)
	r.burst(t)
	for range 5 {
		r.exec(t, action.ActionAttack, keys.Anastasya, nil)
	}
	r.tick(45)
	if !r.a.doomReady() {
		t.Fatal("setup: Doom should be ready")
	}
	by := count(r)
	r.tap(t)
	r.tick(doom1Hitmark + doomHits*doomHitGap + 3)
	if len(*by) != 1 {
		t.Fatalf("a Doom stage emitted OnSkill %d times, expected once", len(*by))
	}

	r = newRig(t, 0)
	r.tap(t)
	r.burst(t)
	r.a.crownActive = false
	r.swapTo(t, r.partnerKey())
	r.a.shortenSelfSeal(20 * 60)
	r.tick(r.a.selfSealUntil - r.c.F + 1)
	if !r.a.triumphReady() {
		t.Fatal("setup: Triumph should be ready")
	}
	by = count(r)
	r.swapTo(t, keys.Anastasya)
	r.tick(triumphHitmark + 3)
	if len(*by) != 1 || (*by)[0] != r.a.Index() {
		t.Fatalf("Triumph: OnSkill with active %v, expected once with her active", *by)
	}

	r = newRig(t, 6)
	r.tap(t)
	by = count(r)
	r.swapTo(t, r.partnerKey())
	r.tick(triumphHitmark + 3)
	if len(r.hits[triumphAbil+stellarConductText]) != 1 {
		t.Fatal("setup: C6 Triumph did not hit")
	}
	if len(*by) != 0 {
		t.Fatalf("C6 Love's Triumph emitted OnSkill with active %v", *by)
	}
}

// c6HonorTap: hold, then tap offset frames later with no cooldown reset (the Skill is ready at
// +900), and return the C6 Doom hit that lands.
func c6HonorTap(t *testing.T, offset int) (*rig, *info.AttackEvent) {
	t.Helper()
	r := newRig(t, 6)
	r.hold(t)
	f0 := r.c.F
	r.tick(f0 + offset - r.c.F)
	r.tap(t)
	r.tick(skillTapHitmark + 3)
	h := r.hits[c6DoomAbil+stellarConductText]
	if len(h) != 1 {
		t.Fatalf("tap at +%d: %d C6 Doom hits, expected 1", offset, len(h))
	}
	return r, h[0]
}

// A Doom fired at +900 or later keeps Honor's Accolades and Elevation even if the tap starts Love.
func TestC6HonorTapAfterCooldown(t *testing.T) {
	for _, offset := range []int{900, 901, 910, 1500} {
		r, h := c6HonorTap(t, offset)
		me := r.c.Player.ByIndex(r.a.Index())
		if got, want := h.Snapshot.Stats[attributes.CD], me.Stat(attributes.CD)+0.5+0.12*1.3; !near(got, want) {
			t.Fatalf("tap at +%d: C6 Doom CRIT DMG %v, expected %v", offset, got, want)
		}
		if got, want := h.Snapshot.Stats[attributes.ATKP], me.Stat(attributes.ATKP)+0.15*1.3; !near(got, want) {
			t.Fatalf("tap at +%d: C6 Doom ATK%% %v, expected %v", offset, got, want)
		}
		// the tap also starts Love's effects: party +10% on top of her own Honor +20% and C2's 5%
		if !near(h.Info.Elevation, 0.05+0.10+0.20) {
			t.Fatalf("tap at +%d: elevation %v, expected 5%% + 10%% + 20%%", offset, h.Info.Elevation)
		}
	}
}

// A Skill pressed exactly off cooldown triggers C6 again: the C6 cooldown ends with the Skill's.
func TestC6CooldownEndsWithSkill(t *testing.T) {
	r := newRig(t, 6)
	r.hold(t)
	f0 := r.c.F
	r.tick(f0 + 900 - r.c.F)
	if ok, _ := r.a.ActionReady(action.ActionSkill, nil); !ok {
		t.Fatal("setup: the Skill should be ready")
	}
	r.tap(t)
	r.swapTo(t, r.partnerKey())
	r.tick(triumphHitmark + 3)
	if len(r.hits[triumphAbil+stellarConductText]) != 1 {
		t.Fatal("a Skill pressed off cooldown did not trigger C6's Triumph")
	}
}

// Honor's and Love's C6 effects are separate: a press of the other Skill form does not end the
// one still running.
func TestC6EffectsOverlap(t *testing.T) {
	// Hold, then Tap 15s later: her 20% runs to +1800 next to Love's party 10%
	r, _ := c6HonorTap(t, 901)
	r.tick(500)
	own := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.a.Index(), AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, own)
	if !near(own.Info.Elevation, 0.05+0.10+0.20) {
		t.Fatalf("hold then tap: her elevation %v, expected 5%% + 10%% + 20%%", own.Info.Elevation)
	}
	partner := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, partner)
	if !near(partner.Info.Elevation, 0.05+0.10) {
		t.Fatalf("hold then tap: party elevation %v, expected 5%% + 10%%", partner.Info.Elevation)
	}

	// Tap, then Hold 15s later: Love's party 10% still runs next to her 20%
	r = newRig(t, 6)
	r.tap(t)
	f0 := r.c.F
	r.tick(f0 + 901 - r.c.F)
	r.hold(t)
	r.tick(500)
	partner = &info.AttackEvent{Info: info.AttackInfo{ActorIndex: r.partner, AttackTag: attacks.AttackTagDirectStellarConduct}}
	r.c.Events.Emit(event.OnEnemyHit, r.enemy, partner)
	if !near(partner.Info.Elevation, 0.05+0.10) {
		t.Fatalf("tap then hold: party elevation %v, expected 5%% + 10%%", partner.Info.Elevation)
	}
}
