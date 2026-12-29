package kachina

import (
	"errors"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	tapFrames      []int
	holdFrames     []int
	mountFrames    []int
	dismountFrames []int
)

const (
	// throwRange is the tap E throw's reach (13 m/s for 3 s). Turbo Twirly lands on
	// the primary target within it, else 2 m ahead (an assumption).
	throwRange = 13 * 3

	// tap E: the CD starts at 10 f and Nightsoul's Blessing (+60) at 8 f
	tapCDDelay       = 10
	tapBlessingDelay = 8
	// estimate: the counted first slam (143 f) minus firstSlam
	tapCreateDelay = 11

	// hold E: estimate
	holdLength = 51
	holdEntry  = 23

	// mount (E with a Turbo Twirly out): only its sum with mountedHitmark is
	// counted, the split is an estimate
	mountLength = 56
)

func init() {
	// tap E -> mount (E) 25 is an upper bound. tap E -> CA and anything else not
	// listed: not counted, 56 (E -> N1).
	tapFrames = frames.InitAbilSlice(56) // E -> N1
	tapFrames[action.ActionSkill] = 25
	tapFrames[action.ActionBurst] = 30
	tapFrames[action.ActionDash] = 55
	tapFrames[action.ActionJump] = 56
	tapFrames[action.ActionWalk] = 45
	tapFrames[action.ActionSwap] = 44

	// estimate, every follow-up (see holdLength)
	holdFrames = frames.InitAbilSlice(holdLength)
	// estimate, every follow-up (see mountLength)
	mountFrames = frames.InitAbilSlice(mountLength)

	// dismount -> dash / jump are counted but unexplained. dismount -> E (mount)
	// / Q / CA: not counted, set to N1's 31.
	dismountFrames = frames.InitAbilSlice(138) // dismount -> Dash
	dismountFrames[action.ActionAttack] = 31
	dismountFrames[action.ActionCharge] = 31 // not counted
	dismountFrames[action.ActionSkill] = 31  // not counted
	dismountFrames[action.ActionBurst] = 31  // not counted
	dismountFrames[action.ActionWalk] = 30
	dismountFrames[action.ActionSwap] = 30
	dismountFrames[action.ActionJump] = 136
}

// Skill is tap or hold; with a Turbo Twirly out it mounts, while riding it
// dismounts.
func (c *char) Skill(p map[string]int) (action.Info, error) {
	hold := p["hold"]
	if hold < 0 || hold > 1 {
		return action.Info{}, errors.New("kachina: skill hold must be 0 or 1")
	}
	switch c.twirly {
	case twirlyRiding:
		if hold == 1 {
			return action.Info{}, errors.New("kachina: skill while riding dismounts; use it without hold")
		}
		return c.dismount(), nil
	case twirlyIndependent:
		if hold == 1 {
			return action.Info{}, errors.New("kachina: skill with Turbo Twirly out mounts it; use it without hold")
		}
		return c.mount(), nil
	}
	if hold == 1 {
		return c.holdE(), nil
	}
	return c.tapE(), nil
}

func (c *char) tapE() action.Info {
	c.SetCDWithDelay(action.ActionSkill, skillCD*60, tapCDDelay)
	c.QueueCharTask(func() {
		c.nightsoulState.EnterBlessing(nightsoulMax)
	}, tapBlessingDelay)
	c.QueueCharTask(func() {
		if !c.nightsoulState.HasBlessing() {
			return
		}
		c.createIndependent(c.throwPoint())
	}, tapCreateDelay)

	return action.Info{
		Frames:          frames.NewAbilFunc(tapFrames),
		AnimationLength: tapFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(tapFrames),
		State:           action.SkillState,
	}
}

func (c *char) throwPoint() info.Point {
	player := c.Core.Combat.Player()
	if t := c.Core.Combat.PrimaryTarget(); t != nil && t.Pos().Distance(player.Pos()) <= throwRange {
		return t.Pos()
	}
	return info.CalcOffsetPoint(player.Pos(), info.Point{Y: 2}, player.Direction())
}

// holdE: the riding drain starts when the action ends (assumed).
func (c *char) holdE() action.Info {
	c.SetCDWithDelay(action.ActionSkill, skillCD*60, holdEntry)
	c.QueueCharTask(func() {
		c.nightsoulState.EnterBlessing(nightsoulMax)
		c.twirlySrc++
		c.twirly = twirlyRiding
		src := c.twirlySrc
		c.Core.Log.NewEvent("kachina rides turbo twirly (hold E)", glog.LogCharacterEvent, c.Index()).
			Write("points", c.nightsoulState.Points())
		c.c1Absorb()
		c.startDrain(src, holdLength-holdEntry)
	}, holdEntry)

	return action.Info{
		Frames:          frames.NewAbilFunc(holdFrames),
		AnimationLength: holdFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(holdFrames),
		State:           action.SkillState,
	}
}

// mount removes the independent Turbo Twirly and rides it. The riding drain
// starts when the mount ends (assumed).
func (c *char) mount() action.Info {
	c.killGadget()
	c.twirly = twirlyRiding
	src := c.twirlySrc
	c.Core.Log.NewEvent("kachina mounts turbo twirly", glog.LogCharacterEvent, c.Index()).
		Write("points", c.nightsoulState.Points())
	c.QueueCharTask(func() {
		if src != c.twirlySrc {
			return
		}
		c.c1Absorb()
	}, mountLength)
	c.startDrain(src, mountLength)

	return action.Info{
		Frames:          frames.NewAbilFunc(mountFrames),
		AnimationLength: mountFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(mountFrames),
		State:           action.SkillState,
	}
}

// dismount costs points and leaves an independent Turbo Twirly if enough
// remain.
func (c *char) dismount() action.Info {
	c.nightsoulState.ConsumePoints(dismountCost)
	c.leaveTwirly("dismount")
	c.c1Absorb()

	return action.Info{
		Frames:          frames.NewAbilFunc(dismountFrames),
		AnimationLength: dismountFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(dismountFrames),
		State:           action.SkillState,
	}
}
