package nefer

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Charged Attack: held 0.3 s it enters Slither, where Seeds of Deceit are absorbed. In Shadow
// Dance with a charge and Verdant (or Moonridge) Dew it becomes Phantasm Performance, which
// spends 1 of each at its success point. charge[hold=N] Slithers up to N frames waiting for
// dew; charge[short=1] releases before Slither.

var (
	// From the release point. N1 and swap cancels are moved to just after the hit.
	chargeFrames   []int
	phantasmFrames []int
	// charge[cancel=1]
	phantasmCancelFrames []int

	// Shade hits. Shade 3 is counted; shades 1-2 are estimates placed by the game's ratio.
	shadeHitmarks = []int{10, 13, 25}

	shadeRadius = []float64{3.3, 3.3, 4.0}
	shadePoise  = []float64{20, 20, 0}
)

const (
	// Charged Attack and Phantasm Performance.

	// a press still held here enters Slither
	chargeCompletion = 18
	// Phantasm start; also used for dew arriving while Slithering (estimate)
	phantasmAfterCompletion = 2
	// from the release point
	caHitAfterRelease = 26
	// seeds absorbed and Stamina drained
	slitherTick = 6
	// 18.15 Stamina/s while Slithering
	slitherStamPerTick = 18.15 * slitherTick / 60

	// Phantasm Performance, from its start
	phantasmSuccess = 9 // estimate
	phantasmHit1    = 10
	phantasmHit2    = 24
	phantasmLen     = 106 // 126 f from the press
	// charge[cancel=1]; loses Nefer's second hit if it comes before phantasmHit2
	phantasmCancel = 10
	// default dash and burst cancel, after her second hit (not counted)
	phantasmCancelAfterHits = phantasmHit2 + 1

	// C6 extra hit: estimate, not counted
	c6HitDelay = 38

	chargeAbil  = "Charged Attack"
	phantasm1   = "Phantasm Performance (Nefer 1)"
	phantasm2   = "Phantasm Performance (Nefer 2)"
	phantasm2C6 = "Phantasm Performance (Nefer 2, C6 Lunar-Bloom)"
	c6ExtraAbil = "Phantasm Performance (C6 extra)"
	shadeAbil   = "Phantasm Performance (Shade %v)"
)

// She rushes to the target; gcsim does not move the player, so CA and Phantasm hits are
// centred on the target.
const (
	chargeRadius    = 3.0
	chargePoise     = 100
	chargeHitlag    = 0.07
	phantasm1Radius = 3.5
	phantasm1Poise  = 20
	phantasm1Hitlag = 0.06
	phantasm2Radius = 4.0
	phantasm2Hitlag = 0.08
	c6Radius        = 4.5
)

func init() {
	// normal Charged Attack, from the release point
	chargeFrames = frames.InitAbilSlice(72 - chargeCompletion) // CA -> CA
	chargeFrames[action.ActionAttack] = 45 - chargeCompletion
	chargeFrames[action.ActionSwap] = 45 - chargeCompletion
	chargeFrames[action.ActionSkill] = 48 - chargeCompletion
	chargeFrames[action.ActionBurst] = 48 - chargeCompletion
	chargeFrames[action.ActionDash] = 48 - chargeCompletion
	chargeFrames[action.ActionJump] = 48 - chargeCompletion
	chargeFrames[action.ActionWalk] = 71 - chargeCompletion

	// Phantasm Performance plays out; dash or burst can leave after her second hit
	phantasmFrames = frames.InitAbilSlice(phantasmLen)
	phantasmFrames[action.ActionDash] = phantasmCancelAfterHits
	phantasmFrames[action.ActionBurst] = phantasmCancelAfterHits
	phantasmCancelFrames = frames.InitAbilSlice(phantasmLen)
	phantasmCancelFrames[action.ActionDash] = phantasmCancel
	phantasmCancelFrames[action.ActionBurst] = phantasmCancel
}

type chargeRun struct {
	src       int
	held      bool
	hold      int
	resolved  bool
	phantasm  bool
	start     int // from the press: the Phantasm start or the normal CA release
	cancelled bool
	committed bool
	paid      float64 // Stamina taken at the press
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	short := p["short"]
	if short != 0 && short != 1 {
		return action.Info{}, fmt.Errorf("nefer: charge short must be 0 or 1, got %v", short)
	}
	cancel := p["cancel"]
	if cancel != 0 && cancel != 1 {
		return action.Info{}, fmt.Errorf("nefer: charge cancel must be 0 or 1, got %v", cancel)
	}
	hold := p["hold"]
	if hold < 0 || hold > maxHold {
		return action.Info{}, fmt.Errorf("nefer: charge hold must be 0-%v, got %v", maxHold, hold)
	}
	if short == 1 && hold > 0 {
		return action.Info{}, fmt.Errorf("nefer: charge hold needs a held press, got short=1 and hold=%v", hold)
	}
	pf := phantasmFrames
	if cancel == 1 {
		pf = phantasmCancelFrames
	}

	run := &chargeRun{src: c.Core.F, held: short == 0, hold: hold}
	// Exec has just taken the cost for the route the press expected
	run.paid = c.Core.Player.AbilStamCost(c.Index(), action.ActionCharge, p)
	c.chargeSrc = run.src
	c.QueueCharTask(func() { c.chargeComplete(run) }, chargeCompletion)

	maxLen := chargeCompletion + hold + max(phantasmAfterCompletion+phantasmLen, chargeFrames[action.InvalidAction])
	canQueue := chargeCompletion + min(phantasmAfterCompletion+minFrame(pf), minFrame(chargeFrames))

	return action.Info{
		Frames: func(next action.Action) int {
			if !run.resolved {
				return maxLen
			}
			if run.phantasm {
				return run.start + pf[next]
			}
			return run.start + chargeFrames[next]
		},
		AnimationLength: maxLen,
		CanQueueAfter:   canQueue,
		State:           action.ChargeAttackState,
		OnRemoved: func(next action.AnimationState) {
			run.cancelled = true
			if c.chargeSrc == run.src {
				c.slithering = false
			}
		},
	}, nil
}

func minFrame(f []int) int {
	m := f[0]
	for _, v := range f[1:] {
		m = min(m, v)
	}
	return m
}

func (c *char) chargeComplete(run *chargeRun) {
	if run.cancelled || c.chargeSrc != run.src {
		return
	}
	if run.held {
		c.slithering = true
		c.absorb()
	}
	switch {
	case c.phantasmReady():
		c.resolvePhantasm(run, chargeCompletion+phantasmAfterCompletion)
	case !run.held || run.hold == 0:
		c.releaseCharge(run, chargeCompletion)
	default:
		// refunded so that the press cost does not shorten the Slither
		c.settleStam(run, true)
		c.QueueCharTask(func() { c.slither(run, 1) }, 1)
	}
}

// slither is one frame of a held Charged Attack waiting for dew, t frames
// after the charge completion.
func (c *char) slither(run *chargeRun, t int) {
	if run.cancelled || c.chargeSrc != run.src {
		c.slithering = false
		return
	}
	if t%slitherTick == 0 {
		c.Core.Player.UseStam(slitherStamPerTick, action.ActionCharge)
		c.absorb()
	}
	switch {
	case c.phantasmReady():
		c.resolvePhantasm(run, chargeCompletion+t+phantasmAfterCompletion)
	case t >= run.hold || c.Core.Player.Stam <= 0:
		c.releaseCharge(run, chargeCompletion+t)
	default:
		c.QueueCharTask(func() { c.slither(run, t+1) }, 1)
	}
}

// settleStam matches the press's Stamina cost to the route that resolved.
func (c *char) settleStam(run *chargeRun, phantasm bool) {
	want := 0.0
	if !phantasm {
		want = max(0, 1+c.Core.Player.StamPercentMod(action.ActionCharge)) * c.normalChargeStam()
	}
	switch d := want - run.paid; {
	case d > 0:
		c.Core.Player.UseStam(d, action.ActionCharge)
	case d < 0:
		c.Core.Player.RestoreStam(-d)
	}
	run.paid = want
}

func (c *char) releaseCharge(run *chargeRun, at int) {
	c.settleStam(run, false)
	run.resolved = true
	run.phantasm = false
	run.start = at
	c.slithering = false
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               chargeAbil,
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupNeferExtraAttack,
		StrikeType:         attacks.StrikeTypeDefault,
		PoiseDMG:           chargePoise,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               charge[c.TalentLvlAttack()],
		HitlagFactor:       attackHitlagFactor,
		HitlagHaltFrames:   chargeHitlag * 60,
		CanBeDefenseHalted: true,
	}
	c.QueueCharTask(func() {
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, chargeRadius), 0, 0)
	}, caHitAfterRelease)
}

// resolvePhantasm commits to Phantasm Performance, starting at frame `at` from
// the press.
func (c *char) resolvePhantasm(run *chargeRun, at int) {
	c.settleStam(run, true)
	run.resolved = true
	run.phantasm = true
	run.start = at
	c.QueueCharTask(func() { c.phantasmStart(run) }, phantasmAfterCompletion)
}

// veilMult: +8% per Veil of Falsehood stack, read at the hit.
func (c *char) veilMult() float64 {
	return 1 + a1VeilFactor*float64(c.veilCount())
}

func (c *char) c1Bonus() float64 {
	if c.Base.Cons >= 1 {
		return c1Bonus
	}
	return 0
}

func (c *char) phantasmStart(run *chargeRun) {
	if c.chargeSrc == run.src {
		c.slithering = false
	}

	// success point
	c.QueueCharTask(func() {
		if run.cancelled {
			c.Core.Log.NewEvent("nefer phantasm interrupted before its success point", glog.LogCharacterEvent, c.Index())
			return
		}
		run.committed = true
		used := c.Core.Player.ConsumeDew(1)
		if c.phantasmLeft > 0 {
			c.phantasmLeft--
		}
		c.Core.Log.NewEvent("nefer phantasm", glog.LogCharacterEvent, c.Index()).
			Write("left", c.phantasmLeft).
			Write("dew", c.Core.Player.Dew()).
			Write("dew_used", used).
			Write("veil", c.veilCount())
		if c.phantasmLeft == 0 {
			c.endDance("third phantasm")
		}
	}, phantasmSuccess)

	// Her hitlag is taken to delay the shades too (not confirmed in game). Shade 1 is queued
	// before her own hit on the same frame; the order in game is not known.
	for i, t := range shadeHitmarks {
		c.QueueCharTask(func() {
			if run.committed {
				c.shadeHit(i)
			}
		}, t)
	}
	if c.Base.Cons >= 6 {
		c.QueueCharTask(func() {
			if run.committed {
				c.c6Hit()
			}
		}, c6HitDelay)
	}

	c.QueueCharTask(func() {
		if !run.committed {
			return
		}
		c.neferHit(phantasm1, phantasm1Atk, phantasm1EM, phantasm1Radius, phantasm1Poise, phantasm1Hitlag)
	}, phantasmHit1)

	// a cancel before it lands loses this hit
	c.QueueCharTask(func() {
		if !run.committed || run.cancelled {
			return
		}
		if c.Base.Cons >= 6 {
			c.lunarBloomHit(phantasm2C6, c6Hit2, phantasm2Radius, 0, phantasm2Hitlag)
			return
		}
		c.neferHit(phantasm2, phantasm2Atk, phantasm2EM, phantasm2Radius, 0, phantasm2Hitlag)
	}, phantasmHit2)
}

// neferHit is a Phantasm Performance hit by Nefer herself: Charged Attack DMG
// from ATK and EM.
func (c *char) neferHit(abil string, atk, em []float64, r, poise, hitlag float64) {
	v := c.veilMult()
	lvl := c.TalentLvlSkill()
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               abil,
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeDefault,
		PoiseDMG:           poise,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               atk[lvl] * v,
		FlatDmg:            c.Stat(attributes.EM) * em[lvl] * v,
		HitlagFactor:       attackHitlagFactor,
		HitlagHaltFrames:   hitlag * 60,
		CanBeDefenseHalted: true,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, r), 0, 0)
}

// lunarBloomHit is a Lunar-Bloom hit of Phantasm Performance (the shades and
// the C6 hits): EM x (ratio + C1), increased by Veil of Falsehood.
func (c *char) lunarBloomHit(abil string, ratio, r, poise, hitlag float64) {
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil,
		AttackTag:        attacks.AttackTagDirectLunarBloom,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		PoiseDMG:         poise,
		Element:          attributes.Dendro,
		Durability:       0,
		Mult:             (ratio + c.c1Bonus()) * c.veilMult(),
		UseEM:            true,
		IgnoreDefPercent: 1,
	}
	if hitlag > 0 {
		ai.HitlagFactor = attackHitlagFactor
		ai.HitlagHaltFrames = hitlag * 60
		ai.CanBeDefenseHalted = true
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, r), 0, 0)
}

// Shade hitlag freezes only the shade gadget, so it is not applied.
func (c *char) shadeHit(i int) {
	c.lunarBloomHit(fmt.Sprintf(shadeAbil, i+1), shade[i][c.TalentLvlSkill()], shadeRadius[i], shadePoise[i], 0)
}

func (c *char) c6Hit() {
	c.lunarBloomHit(c6ExtraAbil, c6Extra, c6Radius, 0, 0)
}
