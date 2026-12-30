package danica

import (
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

// At 100 Will to Cleanse: switching to her fires Will to Protect (16s cooldown); on field the Skill
// is Will to Purge, and its fifth use ends the form and the Anchor. State changes precede the hit.
// Both hits are Stellar-Conduct reaction DMG with or without Radiance.

var e2Frames []int // Will to Protect and Will to Purge

const (
	entryAbil   = "Will to Protect"
	onFieldAbil = "Will to Purge"
	stellarText = " (Stellar-Conduct)"

	combatMaxUses = 5
	maxSkip       = 3

	protectRadius = 6
	purgeRadius   = 7

	protectHitmark = 40
	purgeHitmark   = 44
)

func init() {
	// Will to Protect / Will to Purge -> x
	e2Frames = frames.InitAbilSlice(74) // -> N1, Dehya's
	e2Frames[action.ActionSkill] = 59   // estimate; Purge -> Purge may be 5 f fast (unmodelled hitlag)
	e2Frames[action.ActionBurst] = 59   // after Will to Purge: estimate
	e2Frames[action.ActionDash] = 59    // Dehya's offset, estimate
	e2Frames[action.ActionJump] = 63    // Dehya's offset, estimate
	e2Frames[action.ActionSwap] = 58    // Dehya's offset, estimate
}

func (c *char) stellarHit(abil string, mult float64) info.AttackInfo {
	return info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil + stellarText,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeBlunt,
		Element:          attributes.Electro,
		Durability:       0,
		IgnoreDefPercent: 1,
		Mult:             mult,
	}
}

func (c *char) swapInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == c.Index() {
			c.onLeaveField()
		}
		if next == c.Index() {
			// after the swap, so the next action waits for Will to Protect's animation
			c.Core.Tasks.Add(c.tryEntryE2, 0)
		}
	}, "danica-swap")
}

// C2's first switch-in needs no Will or Anchor
func (c *char) tryEntryE2() {
	if c.Core.Player.Active() != c.Index() || c.form == formCombat || c.StatusIsActive(entryCDKey) {
		return
	}
	byC2 := c.c2EntryArmed()
	if !byC2 && (!c.anchorLive() || c.excitement < excitementCap) {
		return
	}
	c.AddStatus(entryCDKey, int(skillEntryCd*60), false)
	c.Core.Log.NewEvent("danica will to protect", glog.LogCharacterEvent, c.Index()).Write("c2_entry", byC2)
	c.Core.Events.Emit(event.OnSkill)

	c.excitement = 0
	c.refreshAnchor()
	c.enterGuardian()
	c.c1OnE2()
	if byC2 {
		c.c2EntryUsed = true
		c.edictUntil = c.Core.F + edictDur
	}

	c.Core.QueueAttack(
		c.stellarHit(entryAbil, skillEntry[c.TalentLvlSkill()]),
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, protectRadius),
		protectHitmark,
		protectHitmark,
		c.particleCB,
	)

	// The game starts this on the switch and the player package has no hook for that, so the action is
	// set here. OnActionExec is not emitted.
	act := c.e2Action()
	c.Core.Player.SetActionUsed(c.Index(), action.ActionSkill, &act)
	c.Core.Player.LastAction.Type = action.ActionSkill
	c.Core.Player.LastAction.Param = nil
	c.Core.Player.LastAction.Char = c.Index()
}

func (c *char) onFieldE2Ready() bool {
	return c.Core.Player.Active() == c.Index() &&
		c.anchorLive() &&
		c.excitement >= excitementCap &&
		c.form != formGuardian
}

// mult is 1.5 for C2's Cleansing Edict
func (c *char) onFieldE2(mult float64) action.Info {
	c.Core.Log.NewEvent("danica will to purge", glog.LogCharacterEvent, c.Index()).Write("uses", c.combatUses+1)

	c.excitement = 0
	entering := c.form != formCombat
	c.enterCombat()
	c.a4AddStack()
	c.c1OnE2()
	if entering {
		c.c4OnCombatEntry()
	}
	c.skipLevel = min(c.skipLevel+1, maxSkip)

	src := c.anchorSrc
	c.Core.Tasks.Add(func() {
		// the enhancement and C2's 150% multiply the hit's base; they are not a reaction DMG bonus
		m := skillOnfield[c.TalentLvlSkill()] * (1 + c.combatEnhancement()) * mult
		c.Core.QueueAttack(
			c.stellarHit(onFieldAbil, m),
			combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, purgeRadius),
			0,
			0,
		)
		if c.anchorSrc != src || !c.anchorLive() {
			return
		}
		// counted at the hit
		c.combatUses++
		if c.combatUses >= combatMaxUses {
			c.endAnchor("five will to purge")
		}
	}, purgeHitmark)
	return c.e2Action()
}

func (c *char) e2Action() action.Info {
	return action.Info{
		Frames:              frames.NewAbilFunc(e2Frames),
		AnimationLength:     e2Frames[action.InvalidAction],
		CanQueueAfter:       e2Frames[action.ActionSwap],
		State:               action.SkillState,
		FramePausedOnHitlag: c.FramePausedOnHitlag,
	}
}

// the form and the Aegis each last 25s from Will to Protect
func (c *char) enterGuardian() {
	c.form = formGuardian
	c.formSrc = c.Core.F
	src := c.formSrc
	dur := int(skillAnchorDur * 60)
	c.Core.Log.NewEvent("danica enters maid form", glog.LogCharacterEvent, c.Index()).Write("form", int(formGuardian))
	c.Core.Tasks.Add(func() {
		if c.form == formGuardian && c.formSrc == src {
			c.exitForm("royal guard expired")
		}
	}, dur)
	c.endShield()
	c.genShield(dur)
	c.syncEnhancement()
}

// Leaving Royal Guard (C2's held attack) ends the Burst window and the Royal Aegis.
func (c *char) enterCombat() {
	if c.form == formGuardian {
		c.endShield()
		if c.windowUntil > 0 {
			c.windowUntil = 0
			c.Core.Log.NewEvent("danica leaves royal guard: burst window ends", glog.LogCharacterEvent, c.Index())
		}
	}
	if c.form != formCombat {
		c.form = formCombat
		c.formSrc = c.Core.F
		c.Core.Log.NewEvent("danica enters maid form", glog.LogCharacterEvent, c.Index()).Write("form", int(formCombat))
	}
	c.syncEnhancement()
}

func (c *char) exitForm(reason string) {
	c.combatUses = 0
	c.skipLevel = 0
	if c.form == formNone {
		return
	}
	c.form = formNone
	c.a4Stacks = 0
	c.windowUntil = 0
	c.endShield()
	c.syncEnhancement()
	c.Core.Log.NewEvent("danica exits maid form", glog.LogCharacterEvent, c.Index()).Write("reason", reason)
}

// ATK is read when the form begins; dur 0 lasts until the form ends
func (c *char) genShield(dur int) {
	lvl := c.TalentLvlSkill()
	hp := skillShieldPct[lvl]*c.TotalAtk() + skillShieldFlat[lvl]
	expires := math.MaxInt32
	if dur > 0 {
		expires = c.Core.F + dur
	}
	s := &shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     -1,
		Src:        c.Core.F,
		ShieldType: shield.DanicaSkill,
		Name:       "Royal Aegis",
		HP:         hp,
		Ele:        attributes.Electro,
		Expires:    expires,
	}
	c.Core.Player.Shields.Add(s)
	c.curShield = s
	c.c4Aegis = false
}

func (c *char) endShield() {
	if c.curShield == nil {
		return
	}
	// the handler removes a shield the frame after Expires
	c.curShield.Expires = min(c.curShield.Expires, c.Core.F+1)
	c.curShield = nil
	c.c4Aegis = false
}

func (c *char) shieldProtectsActive() bool {
	s := c.Core.Player.Shields.Get(shield.DanicaSkill)
	if s == nil || c.curShield == nil || c.Core.F >= c.curShield.Expires {
		return false
	}
	t := s.ShieldTarget()
	return t == -1 || t == c.Core.Player.Active()
}

// Will to Protect's Aegis stays its 25s off field (not checked in game)
func (c *char) onLeaveField() {
	c.edictUntil = 0
	if c.c4Aegis {
		c.endShield()
	}
}
