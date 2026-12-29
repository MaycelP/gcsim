package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// Seals: a Sealed character cannot be switched in. Each Seal ends when a gauge fills with time
// and play; it is kept as the frame at which it will be full.
//   - Love: she Seals herself on leaving the field during To the New World. 20s on time alone,
//     less with party Stellar Glimmer hits. Full in time: switching her in uses Triumph, until
//     5s after the Burst ends.
//   - Honor: The Evernight Seals the others; spear stages speed the gauge. Full in time: her
//     Skill becomes Doom until the Burst ends.
// TODO: gauge start frames unconfirmed; here the Burst's press (Honor) and the swap (Love).

var (
	triumphFrames []int
	doomFrames    [][]int

	// frames each Blessed Spear stage takes off the others' gauge: 10, 20, 20, 30, 30 points at 5 per
	// second
	sealHonorStage = [lanceHitNum]int{120, 240, 240, 360, 360}
)

const (
	triumphAbil = "Palestar Edict: Triumph"
	doomAbil    = "Palestar Edict: Doom"
	sealHitKey  = "anastasya-seal-hit-icd"

	sealLoveFull   = 20 * 60 // 100 at 5 per second
	sealLovePerHit = 24      // 2 points = 0.4s
	sealLoveHitICD = 6       // 0.1s
	sealLoveWindow = 2 * 60
	sealLoveInWin  = 5 // 10 points per window = 5 hits
	triumphGrace   = 5 * 60

	sealHonorFull        = 24 * 60 // 120 at 5 per second
	sealHonorStage5Delay = 39      // 0.65s into the fifth stage

	doomHits   = 5
	doomHitGap = 6 // stage 1: 0.1s between the 5 Cryo hits, and from the 5th to the Stellar hit

	// Palestar Edict: Triumph. Hit: estimate. Recovery: Dehya's Ranging Flame.
	triumphHitmark = 27

	// Palestar Edict: Doom. Stage 1 is five slashes then an arrow (doomHitGap).
	doom1Hitmark = 4
	doom2Hitmark = 25
	doom3Hitmark = 77
)

func init() {
	// Triumph (recovery: Dehya's)
	triumphFrames = frames.InitAbilSlice(74)

	// Doom: to the lance or a swap; the next Doom stage can start sooner
	doomFrames = make([][]int, 3)
	doomFrames[0] = frames.InitAbilSlice(41)
	doomFrames[0][action.ActionSkill] = 38
	doomFrames[1] = frames.InitAbilSlice(55)
	doomFrames[1][action.ActionSkill] = 45
	doomFrames[2] = frames.InitAbilSlice(102)
}

func (c *char) selfSealed() bool   { return c.Core.F < c.selfSealUntil }
func (c *char) othersSealed() bool { return c.Core.F < c.othersUntil }
func (c *char) triumphReady() bool { return c.Core.F < c.triumphUntil && !c.selfSealed() }
func (c *char) doomReady() bool {
	return c.evernightOn && !c.othersSealed() && c.Core.F < c.doomUntil && c.doomStage < 3
}

func (c *char) sealInit() {
	c.doomPending = make([]bool, len(c.Core.Player.Chars()))

	// a Sealed character cannot be switched in; nor can a member whose selection would use a
	// pending Doom stage (her Skill uses it here)
	c.Core.Player.SwapBlocked = func(k keys.Char) bool {
		if k == c.Base.Key {
			return c.selfSealed()
		}
		if c.othersSealed() {
			return true
		}
		if char, ok := c.Core.Player.ByKey(k); ok && c.doomReady() && c.doomPending[char.Index()] {
			return true
		}
		return false
	}

	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == c.Index() {
			c.onLeaveField()
		}
		if next == c.Index() {
			c.Core.Tasks.Add(c.tryTriumph, 0)
		}
	}, "anastasya-seal-swap")

	// any party member's Stellar Glimmer DMG fills her gauge
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellar() {
			return
		}
		if !c.selfSealed() || c.StatusIsActive(sealHitKey) {
			return
		}
		// TODO: the window is assumed to open at its first gain
		if c.Core.F >= c.sealWinStart+sealLoveWindow {
			c.sealWinStart = c.Core.F
			c.sealWinHits = 0
		}
		if c.sealWinHits >= sealLoveInWin {
			return
		}
		c.sealWinHits++
		c.AddStatus(sealHitKey, sealLoveHitICD, false)
		c.shortenSelfSeal(sealLovePerHit)
	}, "anastasya-seal-love")
}

// onLeaveField: during To the New World's Seal effect, leaving the field Seals her anew.
func (c *char) onLeaveField() {
	if c.Core.F >= c.mercyUntil || c.selfSealed() {
		return
	}
	c.selfSealSrc = c.Core.F
	c.selfGaugeAt = c.Core.F + sealLoveFull
	c.sealWinStart = -sealLoveWindow
	c.sealWinHits = 0
	c.setSelfSealEnd()
	c.Core.Log.NewEvent("anastasya seals herself", glog.LogCharacterEvent, c.Index()).
		Write("gauge_full_at", c.selfGaugeAt).
		Write("until", c.selfSealUntil)
}

// setSelfSealEnd: her Seal ends when the gauge is full or To the New World ends, whichever is first.
func (c *char) setSelfSealEnd() {
	c.selfSealUntil = max(min(c.selfGaugeAt, c.mercyUntil), c.Core.F+1)
	src, until := c.selfSealSrc, c.selfSealUntil
	c.Core.Tasks.Add(func() {
		if c.selfSealSrc != src || c.selfSealUntil != until {
			return
		}
		c.onSelfSealEnd()
	}, until-c.Core.F)
}

func (c *char) shortenSelfSeal(by int) {
	if !c.selfSealed() {
		return
	}
	c.selfGaugeAt -= by
	c.setSelfSealEnd()
}

func (c *char) onSelfSealEnd() {
	c.selfShareUntil = c.Core.F + a1ShareDelay
	if c.selfGaugeAt > c.Core.F || c.Core.F >= c.mercyUntil {
		c.mercyUntil = 0
		c.Core.Log.NewEvent("anastasya seal ends with to the new world: no triumph", glog.LogCharacterEvent, c.Index())
		return
	}
	c.triumphUntil = c.mercyUntil + triumphGrace
	c.Core.Log.NewEvent("anastasya seal ends", glog.LogCharacterEvent, c.Index()).
		Write("triumph_until", c.triumphUntil)
}

// tryTriumph: switching her in after her gauge filled uses Triumph, ending the Seal effect.
func (c *char) tryTriumph() {
	if c.Core.Player.Active() != c.Index() || !c.triumphReady() {
		return
	}
	c.triumphUntil = 0
	c.mercyUntil = 0
	// she uses it herself, as an Elemental Skill; it does not go through Player.Exec, so the
	// event is emitted here
	c.Core.Events.Emit(event.OnSkill)
	c.triumph(1)

	act := action.Info{
		Frames:          frames.NewAbilFunc(triumphFrames),
		AnimationLength: triumphFrames[action.InvalidAction],
		CanQueueAfter:   triumphFrames[action.InvalidAction],
		State:           action.SkillState,
	}
	c.Core.Player.SetActionUsed(c.Index(), action.ActionSkill, &act)
	c.Core.Player.LastAction.Type = action.ActionSkill
	c.Core.Player.LastAction.Char = c.Index()
}

// triumph: AoE Cryo DMG considered Stellar-Conduct reaction DMG (Stellar Swirl in Radiance:
// Stellar Swirl). It emits no event: C6's copy is not a Skill use by anyone.
func (c *char) triumph(scale float64) {
	c.Core.Log.NewEvent("anastasya palestar edict: triumph", glog.LogCharacterEvent, c.Index())
	lvl := c.TalentLvlBurst()
	c.Core.Tasks.Add(func() {
		ai := c.glimmerInfo(triumphAbil, burstTriumphSSC, burstTriumphSSw, lvl)
		ai.Mult *= scale
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 6), 0, 1)
	}, triumphHitmark)
}

// sealOthers: The Evernight Yields to Dawn Seals the other party members on a new gauge.
func (c *char) sealOthers() {
	c.othersSrc = c.Core.F
	c.evernightEnd = c.Core.F + int(burstHonorDur*60)
	c.othersGaugeAt = c.Core.F + sealHonorFull
	c.doomStage = 0
	c.doomUntil = 0
	for i := range c.doomPending {
		c.doomPending[i] = i != c.Index()
	}
	c.setOthersSealEnd()
	c.Core.Log.NewEvent("anastasya seals the other party members", glog.LogCharacterEvent, c.Index()).
		Write("gauge_full_at", c.othersGaugeAt).
		Write("until", c.othersUntil)
}

func (c *char) setOthersSealEnd() {
	c.othersUntil = max(min(c.othersGaugeAt, c.evernightEnd), c.Core.F+1)
	src, until := c.othersSrc, c.othersUntil
	c.Core.Tasks.Add(func() {
		if c.othersSrc != src || c.othersUntil != until {
			return
		}
		c.onOthersSealEnd()
	}, until-c.Core.F)
}

// shortenOthersSeal: Blessed Spear stage n (0-based) was started.
func (c *char) shortenOthersSeal(n int) {
	if !c.othersSealed() || !c.evernightOn {
		return
	}
	c.othersGaugeAt -= sealHonorStage[n]
	c.setOthersSealEnd()
}

// onOthersSealEnd: with the gauge full, Doom can be used until the Burst ends. If the Burst ended
// first, everyone is released and there is no Doom.
func (c *char) onOthersSealEnd() {
	if c.othersGaugeAt > c.Core.F || c.Core.F >= c.evernightEnd {
		c.c6OnOthersSealEnd()
		c.endEvernight("ended before the gauge was full: no doom")
		return
	}
	c.doomUntil = c.evernightEnd
	// TODO: in game each Doom stage frees one member; here Accolades stay shared until Burst end
	c.othersShareUntil = c.evernightEnd + a1ShareDelay
	c.c6OnOthersSealEnd()
	src := c.othersSrc
	c.Core.Tasks.Add(func() {
		if c.othersSrc == src && c.evernightOn {
			c.endEvernight("expired")
		}
	}, c.evernightEnd-c.Core.F)
	c.Core.Log.NewEvent("anastasya doom ready", glog.LogCharacterEvent, c.Index()).
		Write("until", c.doomUntil)
}

// doom uses the next stage of Palestar Edict: Doom. Stage 1 is 5 Cryo hits and a Stellar
// Glimmer hit, stages 2 and 3 one Stellar Glimmer hit; stage 3 ends The Evernight Yields to
// Dawn. Each stage uses up one Sealed member's first selection, in party order (the player
// picks in game).
func (c *char) doom() action.Info {
	stage := c.doomStage
	c.doomStage++
	for i, pending := range c.doomPending {
		if pending {
			c.doomPending[i] = false
			break
		}
	}
	lvl := c.TalentLvlBurst()
	c.Core.Log.NewEvent("anastasya palestar edict: doom", glog.LogCharacterEvent, c.Index()).
		Write("stage", stage+1)
	// no OnSkill here: Doom is used through Skill(), and Player.Exec has already emitted it

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 7)
	switch stage {
	case 0:
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       doomAbil + " 1",
			AttackTag:  attacks.AttackTagElementalArt,
			// the 5 hits share one attack tag in the standard group
			ICDTag:         attacks.ICDTagAnastasyaDoom,
			ICDGroup:       attacks.ICDGroupDefault,
			StrikeType:     attacks.StrikeTypeSlash,
			Element:        attributes.Cryo,
			Durability:     25,
			IgnoreInfusion: true,
			Mult:           burstDoom1[lvl],
		}
		c.c2HonorMult(&ai)
		for i := range doomHits {
			c.Core.QueueAttack(ai, ap, doom1Hitmark+i*doomHitGap, doom1Hitmark+i*doomHitGap)
		}
		c.queueDoomStellar(burstDoom1SSC, burstDoom1SSw, lvl, ap, doom1Hitmark+doomHits*doomHitGap)
	case 1:
		c.queueDoomStellar(burstDoom2SSC, burstDoom2SSw, lvl, ap, doom2Hitmark)
	default:
		c.queueDoomStellar(burstDoom3SSC, burstDoom3SSw, lvl, ap, doom3Hitmark)
		c.Core.Tasks.Add(func() { c.endEvernight("doom stage 3") }, doom3Hitmark)
	}

	f := doomFrames[stage]
	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   min(f[action.ActionSkill], f[action.InvalidAction]),
		State:           action.SkillState,
	}
}

func (c *char) queueDoomStellar(ssc, ssw []float64, lvl int, ap info.AttackPattern, delay int) {
	c.Core.Tasks.Add(func() {
		ai := c.glimmerInfo(doomAbil, ssc, ssw, lvl)
		c.c2HonorMult(&ai)
		c.Core.QueueAttack(ai, ap, 0, 1)
	}, delay)
}

// endEvernight: everyone is released and the Blessing of Honor's timer runs again.
func (c *char) endEvernight(reason string) {
	if !c.evernightOn {
		return
	}
	c.evernightOn = false
	c.doomUntil = 0
	c.honorFrom = c.Core.F
	c.othersShareUntil = c.Core.F + a1ShareDelay
	if c.othersSealed() {
		c.othersUntil = c.Core.F
		c.c6OnOthersSealEnd()
	}
	for i := range c.doomPending {
		c.doomPending[i] = false
	}
	if c.honorActive {
		c.queueHonorCheck()
	}
	c.Core.Log.NewEvent("anastasya the evernight yields to dawn ends", glog.LogCharacterEvent, c.Index()).
		Write("reason", reason)
}
