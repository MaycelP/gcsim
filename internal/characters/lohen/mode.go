package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Masterstroke, Joy and particle values.
const (
	modeFrames    = modeDuration * 60 // 13 s
	modeCap       = 20 * 60           // extensions never leave more than 20 s
	burstExtend   = 99                // +1.65 s
	c6Extend      = 75                // +1.25 s
	joyMax        = 100.0
	joyNA         = 17.0 // per Normal Attack hit
	joyCA         = 17.0 // per Charged Attack hit (each of the two hits)
	joyGate       = 6    // 0.1 s per source
	willMaxBase   = 100.0
	willThreshold = 10.0 // x Base ATK
	willSuccess   = 20.0
	willFail      = 1.0
	willGate      = 6 // 0.1 s per party member and tier
	etchedMaxBase = 3
	c6ExtraEtched = 2
	modeCAStam    = 10
	particleGate  = 2 * 60

	joyNAKey    = "lohen-joy-na"
	joyCAAKey   = "lohen-joy-ca-a"
	joyCABKey   = "lohen-joy-ca-b"
	particleKey = "lohen-particle-icd"
	modeKey     = "lohen-masterstroke"
)

func (c *char) modeInit() {
	// leaving the field ends Masterstroke at once
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		if prev == c.Index() && c.modeLive {
			c.exitMode("swap")
		}
	}, "lohen-mode-swap")
}

// enterMode starts Masterstroke. It is a status on Lohen, so his hitlag extends
// it; whether the game does is unknown.
func (c *char) enterMode() {
	f := c.Core.F
	c.modeSrc = f
	c.modeLive = true
	c.AddStatus(modeKey, modeFrames, true)
	c.joy = 0
	c.will = 0
	c.etchedUsed = 0
	c.c6Mark = false
	c.Core.Log.NewEvent("masterstroke started", glog.LogCharacterEvent, c.Index()).
		Write("expiry", c.StatusExpiry(modeKey))

	c.a3OnModeEnter()
	c.c4OnModeEnter()

	c.QueueCharTask(c.modeTimer(f), modeFrames)
}

// modeTimer ends Masterstroke when its (possibly extended) status runs out.
func (c *char) modeTimer(src int) func() {
	return func() {
		if c.modeSrc != src || !c.modeLive {
			return
		}
		if left := c.StatusDuration(modeKey); left > 0 {
			c.QueueCharTask(c.modeTimer(src), left)
			return
		}
		c.exitMode("timer")
	}
}

func (c *char) exitMode(reason string) {
	if !c.modeLive {
		return
	}
	c.modeLive = false
	c.DeleteStatus(modeKey)
	c.joy = 0
	c.will = 0
	c.c6Mark = false
	c.Core.Log.NewEvent("masterstroke ended", glog.LogCharacterEvent, c.Index()).
		Write("reason", reason).
		Write("etched", c.etchedUsed)
}

// extendMode adds ext frames to a live Masterstroke, never past 20 s left.
func (c *char) extendMode(ext int, src string) {
	if !c.inMode() {
		return
	}
	left := c.StatusDuration(modeKey)
	if add := min(left+ext, modeCap) - left; add > 0 {
		c.ExtendStatus(modeKey, add)
	}
	c.Core.Log.NewEvent("masterstroke extended", glog.LogCharacterEvent, c.Index()).
		Write("source", src).
		Write("ext", ext).
		Write("expiry", c.StatusExpiry(modeKey))
}

// addJoy: +amt on a Masterstroke Normal / Charged Attack hit on an enemy,
// while Etched uses are left, each source at most once per 0.1 s.
func (c *char) addJoy(a info.AttackCB, gate string, amt float64) {
	if a.Target.Type() != info.TargettableEnemy || !c.inMode() {
		return
	}
	if c.etchedUsed >= c.etchedMax {
		return
	}
	if c.StatusIsActive(gate) {
		return
	}
	c.AddStatus(gate, joyGate, true)
	c.joy = min(c.joy+amt, joyMax)
	c.Core.Log.NewEvent("lohen joy", glog.LogCharacterEvent, c.Index()).
		Write("source", gate).
		Write("joy", c.joy)
}

func (c *char) joyNACB(a info.AttackCB)  { c.addJoy(a, joyNAKey, joyNA) }
func (c *char) joyCAACB(a info.AttackCB) { c.addJoy(a, joyCAAKey, joyCA) }
func (c *char) joyCABCB(a info.AttackCB) { c.addJoy(a, joyCABKey, joyCA) }

// particleCB: 1 Cryo particle at most once per 2 s, only in Masterstroke,
// from Cryo Normal / Charged / Plunging Attack and Etched hits on an enemy.
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || !c.inMode() {
		return
	}
	if c.StatusIsActive(particleKey) {
		return
	}
	c.AddStatus(particleKey, particleGate, true)
	c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Cryo, c.ParticleDelay)
}
