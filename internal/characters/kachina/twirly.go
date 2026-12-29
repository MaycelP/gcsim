package kachina

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var slamFrames []int

const (
	independentSlamAbil = "Turbo Twirly Independent Slam"
	mountedSlamAbil     = "Turbo Twirly Mounted Slam"

	slamCost     = 10  // Nightsoul points per slam, hit or miss
	dismountCost = 2   // Nightsoul points per dismount
	minPoints    = 0.2 // Turbo Twirly and the blessing end below 0.2 points

	slamRadius      = 4.0
	slamRadiusField = 5.2 // inside the Turbo Drill Field
	fieldRadius     = 10  // the field is a cylinder r10
	mountedOffset   = 0.35

	particleICDKey = "kachina-particle-icd"
	particleICD    = 12 // one roll per 0.2 s, set even when the roll fails
	particleChance = 0.667

	// riding drain, paused during a mounted slam. The per-0.1 s unit is an
	// assumption, as is draining during the burst cast and a riding jump (see
	// config.yml docs.issues).
	rideDrain = 0.923
	drainTick = 6

	// mounted slam cycle; the hitmark is an estimate
	slamLength     = 34
	mountedHitmark = 12

	// independent slams; firstSlam is from the game data and is not counted
	// after a dismount or swap-out
	slamInterval = 118
	firstSlam    = 132
)

func init() {
	// only mounted slam -> mounted slam is counted; the other follow-ups are not
	// counted and set to the same 34 f
	slamFrames = frames.InitAbilSlice(slamLength)
}

// killGadget removes the independent Turbo Twirly (if any) and drops its
// queued slams.
func (c *char) killGadget() {
	c.dropConstruct()
	c.twirlySrc++
	if c.twirly == twirlyIndependent {
		c.twirly = twirlyNone
	}
}

// createIndependent creates an independent Turbo Twirly at pos. It slams
// first after firstSlam frames, then every slamInterval frames. Its timers
// are not affected by Kachina's hitlag.
func (c *char) createIndependent(pos info.Point) {
	c.dropConstruct()
	c.twirlySrc++
	src := c.twirlySrc
	c.twirly = twirlyIndependent
	c.twirlyPos = pos
	c.addConstruct(src, pos)
	c.Core.Log.NewEvent("kachina turbo twirly created (independent)", glog.LogCharacterEvent, c.Index()).
		Write("src", src).
		Write("pos", pos).
		Write("points", c.nightsoulState.Points())
	c.Core.Tasks.Add(func() { c.independentSlam(src) }, firstSlam)
}

func (c *char) independentSlam(src int) {
	if src != c.twirlySrc || c.twirly != twirlyIndependent {
		return
	}
	ai := c.slamInfo(independentSlamAbil, independent[c.TalentLvlSkill()])
	ai.PoiseDMG = 50
	ai.IsDeployable = true
	ap := combat.NewCircleHitOnTarget(c.twirlyPos, nil, c.slamRadius(c.twirlyPos))
	c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
	c.payPoints(slamCost)
	if src == c.twirlySrc && c.twirly == twirlyIndependent {
		c.Core.Tasks.Add(func() { c.independentSlam(src) }, slamInterval)
	}
}

// mountedSlam is Normal Attack while riding. The slam costs 10 points at the
// hit, hit or miss; if the points run out, riding ends when the action ends.
func (c *char) mountedSlam() action.Info {
	src := c.twirlySrc
	c.slamEnd = c.Core.F + slamLength
	c.Core.Tasks.Add(func() {
		if src != c.twirlySrc || c.twirly != twirlyRiding {
			return
		}
		ai := c.slamInfo(mountedSlamAbil, mounted[c.TalentLvlSkill()])
		ai.PoiseDMG = 75
		ai.HitlagHaltFrames = 0.02 * 60
		ai.HitlagFactor = 0.01
		ai.CanBeDefenseHalted = false
		player := c.Core.Combat.Player()
		ap := combat.NewCircleHitOnTarget(player, info.Point{Y: mountedOffset}, c.slamRadius(player.Pos()))
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
		c.nightsoulState.ConsumePoints(slamCost)
		if c.nightsoulState.Points() < minPoints {
			c.Core.Tasks.Add(func() {
				if src == c.twirlySrc && c.twirly == twirlyRiding {
					c.endTwirly("points spent (mounted slam)")
				}
			}, slamLength-mountedHitmark)
		}
	}, mountedHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(slamFrames),
		AnimationLength: slamFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(slamFrames),
		State:           action.SkillState,
	}
}

// slamInfo builds a slam's AttackInfo when it hits; A4 adds 20% of her
// current DEF as flat damage to both slams.
func (c *char) slamInfo(abil string, mult float64) info.AttackInfo {
	ai := info.AttackInfo{
		ActorIndex:     c.Index(),
		Abil:           abil,
		AttackTag:      attacks.AttackTagElementalArt,
		AdditionalTags: []attacks.AttackTag{attacks.AttackTagNightsoul},
		ICDTag:         attacks.ICDTagElementalArt,
		ICDGroup:       attacks.ICDGroupDefault,
		StrikeType:     attacks.StrikeTypeBlunt,
		Element:        attributes.Geo,
		Durability:     25,
		Mult:           mult,
		UseDef:         true,
		IgnoreInfusion: true,
	}
	if c.Base.Ascension >= 4 {
		ai.FlatDmg = a4Flat * c.TotalDef(false)
	}
	return ai
}

// slamRadius is 5.2 while p is within the Turbo Drill Field, else 4.
func (c *char) slamRadius(p info.Point) float64 {
	if c.fieldLeft() > 0 && p.Distance(c.fieldCenter) <= fieldRadius {
		return slamRadiusField
	}
	return slamRadius
}

// payPoints spends Nightsoul points; below 0.2 Turbo Twirly and the blessing
// end.
func (c *char) payPoints(v float64) {
	c.nightsoulState.ConsumePoints(v)
	if c.nightsoulState.Points() < minPoints {
		c.endTwirly("points spent")
	}
}

// endTwirly ends Turbo Twirly and the blessing (Phlogiston is not
// implemented).
func (c *char) endTwirly(why string) {
	c.dropConstruct()
	c.twirlySrc++
	c.twirly = twirlyNone
	c.nightsoulState.ExitBlessing()
	c.Core.Log.NewEvent("kachina turbo twirly ends: "+why, glog.LogCharacterEvent, c.Index()).
		Write("points", c.nightsoulState.Points())
}

// leaveTwirly: she stops riding, leaving an independent Turbo Twirly if enough
// points remain.
func (c *char) leaveTwirly(why string) {
	if c.nightsoulState.Points() < minPoints {
		c.endTwirly(why)
		return
	}
	c.Core.Log.NewEvent("kachina leaves turbo twirly: "+why, glog.LogCharacterEvent, c.Index())
	c.createIndependent(c.Core.Combat.Player().Pos())
}

// startDrain starts the riding drain; the first tick is delay + 6 f after the
// call. The drain is on Kachina, so her hitlag delays it.
func (c *char) startDrain(src, delay int) {
	var tick func()
	tick = func() {
		if src != c.twirlySrc || c.twirly != twirlyRiding {
			return
		}
		if c.Core.F > c.slamEnd {
			c.payPoints(rideDrain)
			if src != c.twirlySrc {
				return
			}
		}
		c.QueueCharTask(tick, drainTick)
	}
	c.QueueCharTask(tick, delay+drainTick)
}

// swapInit: leaving the field while riding leaves an independent Turbo Twirly
// behind. Swapping out with an independent Turbo Twirly out changes nothing.
func (c *char) swapInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		if prev != c.Index() || c.twirly != twirlyRiding {
			return
		}
		c.leaveTwirly("swap out")
		c.c1Absorb()
	}, "kachina-swap-out")
}

// particleCB: at most one roll per 0.2 s on slams that hit an enemy; 66.7%
// for 1 Geo particle.
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICD, false)
	if c.Core.Rand.Float64() < particleChance {
		c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Geo, c.ParticleDelay)
	}
}
