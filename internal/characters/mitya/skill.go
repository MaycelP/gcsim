package mitya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Elemental Skill: Principle: Variable Detection. Tap creates a Steady State Detection
// Core, hold an Overloaded one. At the hit the previous Core ends, the cooldown starts and
// a 6s window to change the Core's state opens, its 1.5s state change cooldown running.

var skillFrames [][]int

const (
	// TODO: frames are estimates (tap hit from the beta test; hold frames are Lauma's).
	skillTapHitmark  = 12
	skillHoldHitmark = 45
	switchFrames     = 20

	skillCD      = 18 * 60
	coreDuration = 25 * 60
	coreTick     = 90 // 1.5s
	detonateLag  = 15 // 0.25s
	switchWindow = 6 * 60
	switchCD     = 90
	switchCDKey  = "mitya-switch-cd"
	particleICD  = "mitya-particle-icd"
	coreParticle = 5
)

func init() {
	skillFrames = make([][]int, 2)

	// tap
	skillFrames[0] = frames.InitAbilSlice(16)
	skillFrames[0][action.ActionSkill] = 13
	skillFrames[0][action.ActionBurst] = 13
	skillFrames[0][action.ActionSwap] = 13

	// hold (Lauma's)
	skillFrames[1] = frames.InitAbilSlice(64)
	skillFrames[1][action.ActionAttack] = 57
	skillFrames[1][action.ActionCharge] = 57
	skillFrames[1][action.ActionBurst] = 58
	skillFrames[1][action.ActionJump] = 57
	skillFrames[1][action.ActionWalk] = 58
	skillFrames[1][action.ActionSwap] = 56
}

// coreNow returns the live Core state.
func (c *char) coreNow() coreState {
	if c.core != coreNone && c.Core.F >= c.coreExpiry {
		return coreNone
	}
	return c.core
}

// c6Up: at C6 the Steady State Core deals 115% of its original DMG.
func (c *char) c6Up() float64 {
	if c.Base.Cons >= 6 {
		return c6SteadyDmg
	}
	return 1
}

func (c *char) canSwitch() bool {
	return c.coreNow() != coreNone && c.Core.F < c.switchUntil && !c.StatusIsActive(switchCDKey)
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.canSwitch() {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.canSwitch() {
		return c.switchState(), nil
	}
	hold := p["hold"] != 0

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Principle: Variable Detection (Tap)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillTap[c.TalentLvlSkill()],
	}
	hitmark := skillTapHitmark
	state := coreSteady
	f := skillFrames[0]
	canQueue := min(f[action.ActionSwap], f[action.ActionBurst])
	if hold {
		ai.Abil = "Principle: Variable Detection (Hold)"
		ai.AttackTag = attacks.AttackTagElementalArtHold
		ai.Mult = skillHold[c.TalentLvlSkill()]
		hitmark = skillHoldHitmark
		state = coreOverloaded
		f = skillFrames[1]
		canQueue = f[action.ActionSwap]
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, skillRadius),
		hitmark,
		hitmark,
		c.particleCB,
	)

	c.Core.Tasks.Add(func() { c.newCore(state) }, hitmark)
	c.SetCDWithDelay(action.ActionSkill, skillCD, hitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   canQueue,
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICD) {
		return
	}
	c.AddStatus(particleICD, 30, true)
	c.Core.QueueParticle(c.Base.Key.String(), coreParticle, attributes.Electro, c.ParticleDelay)
}

// switchState changes the Core's state without creating a Core: no detonation, the Beacons
// and the Core's duration stay, and C1 creates no Beacon.
func (c *char) switchState() action.Info {
	c.AddStatus(switchCDKey, switchCD, true)
	if c.core == coreSteady {
		c.core = coreOverloaded
		c.tickGen++
	} else {
		c.core = coreSteady
		c.startCoreTicks()
	}
	c.Core.Log.NewEvent("mitya switches core state", glog.LogCharacterEvent, c.Index()).
		Write("state", int(c.core))
	f := frames.InitAbilSlice(switchFrames)
	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: switchFrames,
		CanQueueAfter:   switchFrames,
		State:           action.SkillState,
	}
}

// newCore ends the previous Core (a Steady one detonates) and creates the new one.
func (c *char) newCore(state coreState) {
	if c.core == coreSteady {
		c.detonate()
	}
	c.core = state
	c.coreGen++
	c.tickGen++
	c.coreExpiry = c.Core.F + coreDuration
	c.switchUntil = c.Core.F + switchWindow
	c.AddStatus(switchCDKey, switchCD, true)
	c.queueCoreEnd(c.coreGen)
	if state == coreSteady {
		c.startCoreTicks()
	}
	c.c1OnSkill()
	c.c2Shred()
	c.c2Ticks(c.coreGen)
	c.Core.Log.NewEvent("mitya detection core created", glog.LogCharacterEvent, c.Index()).
		Write("state", int(state)).
		Write("expiry", c.coreExpiry)
}

// queueCoreEnd ends the Core at its expiry, which Gradient Detonation can push back.
func (c *char) queueCoreEnd(gen int) {
	c.Core.Tasks.Add(func() {
		if gen != c.coreGen || c.core == coreNone {
			return
		}
		if c.Core.F < c.coreExpiry {
			c.queueCoreEnd(gen)
			return
		}
		if c.core == coreSteady {
			c.detonate()
		}
		c.core = coreNone
		c.tickGen++
		c.Core.Log.NewEvent("mitya detection core ends", glog.LogCharacterEvent, c.Index())
	}, c.coreExpiry-c.Core.F)
}

// detonate: when a Steady Core ends it consumes every Beacon in ONE hit, row x count.
// C4 and C6 count the Beacons one per 0.1s. The Beacon timer keeps running.
func (c *char) detonate() {
	n := c.beaconCount()
	if n == 0 {
		return
	}
	c.beacons = 0
	mult := coreDet[c.TalentLvlSkill()] * float64(n) * c.c6Up()
	c.Core.QueueAttack(
		c.stellarHit("Steady State Core Detonation", mult),
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, coreRadius),
		detonateLag,
		detonateLag,
	)
	c.Core.Log.NewEvent("mitya steady core detonates", glog.LogCharacterEvent, c.Index()).
		Write("beacons", n)
	for i := 1; i <= n; i++ {
		c.Core.Tasks.Add(func() {
			c.c4Count(true)
			c.c6Consume()
		}, i*chargeThink)
	}
}

// startCoreTicks: the Steady Core attacks every 1.5s, the first one interval after it
// appears.
func (c *char) startCoreTicks() {
	c.tickGen++
	gen := c.tickGen
	var tick func()
	tick = func() {
		if gen != c.tickGen || c.coreNow() != coreSteady {
			return
		}
		c.Core.QueueAttack(
			c.coreTickHit(),
			combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, coreRadius),
			0,
			0,
		)
		c.Core.Tasks.Add(tick, coreTick)
	}
	c.Core.Tasks.Add(tick, coreTick)
}

// coreTickHit is a plain Electro ATK hit. It shares its attenuation tag with Gradient
// Detonation's first hit.
func (c *char) coreTickHit() info.AttackInfo {
	return info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Steady State Core",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       coreHit[c.TalentLvlSkill()] * c.c6Up(),
	}
}

// overShard: a Beacon created at the cap is consumed by a Steady Core (if one is still out).
func (c *char) overShard() {
	if c.coreNow() != coreSteady {
		return
	}
	c.Core.Log.NewEvent("mitya steady core consumes a beacon", glog.LogCharacterEvent, c.Index())
	c.Core.QueueAttack(
		c.stellarHit("Steady State Core Beacon Consumption", coreConsume[c.TalentLvlSkill()]*c.c6Up()),
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, coreRadius),
		0,
		0,
	)
	c.useShard()
}

// useShard counts a consumed Beacon for C4 and C6.
func (c *char) useShard() {
	c.c4Count(false)
	c.c6Consume()
}
