package kachina

// Credit: the file layout, the names and the talent rows start from gcsim PR
// #2697 "feat: add Kachina" by danieldlc01 (unmerged).
//
// Tap E throws Turbo Twirly, which spends Nightsoul points to slam on its own;
// hold E rides it (Normal Attack is then the mounted slam). E again mounts or
// dismounts. The burst creates the Turbo Drill Field.

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/internal/template/nightsoul"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Frames from the count by pi45 and caramielle (config.yml docs.frames), except
// the mounted slam cycle, tap E -> mount and mount -> first slam, which are our
// own count. Those marked "estimate" or "not counted" have no count (see
// config.yml docs.issues).

type twirlyState int

const (
	twirlyNone twirlyState = iota
	twirlyIndependent
	twirlyRiding
)

type char struct {
	*tmpl.Character
	nightsoulState *nightsoul.State

	// Turbo Twirly
	twirly    twirlyState
	twirlySrc int        // incremented on every create / mount / removal; queued tasks check it
	twirlyPos info.Point // position of the independent Turbo Twirly
	consKey   int        // key of the live Geo Construct entry, 0 = none
	slamEnd   int        // frame the current mounted slam action ends (no riding drain before it)

	// Turbo Drill Field
	fieldSrc    int
	fieldEnd    int
	fieldCenter info.Point

	c6Keys map[c6Key]bool
	a1Buff []float64
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = burstEnergy
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	c.nightsoulState = nightsoul.New(s, w)
	c.nightsoulState.MaxPoints = nightsoulMax

	c.c6Keys = map[c6Key]bool{}
	c.fieldEnd = -1

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.swapInit()
	c.a1Init()
	c.c1Init()
	c.c6Init()
	return nil
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	switch a {
	case action.ActionSkill:
		// with a Turbo Twirly out the Skill mounts it, while riding it
		// dismounts; neither has a cooldown
		if c.twirly != twirlyNone {
			return true, action.NoFailure
		}
	case action.ActionCharge, action.ActionDash:
		// no Charged Attack and no dash while riding (an inference)
		if c.twirly == twirlyRiding {
			return false, action.NoFailure
		}
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	switch {
	case a == action.ActionJump && c.twirly == twirlyRiding:
		return 0 // the riding jump is Turbo Twirly's (an inference)
	case a == action.ActionCharge:
		return chargeStam
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "nightsoul":
		return c.nightsoulState.Condition(fields)
	case "twirly":
		return int(c.twirly), nil
	case "field":
		return c.fieldLeft(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) fieldLeft() int {
	if c.fieldEnd < 0 || c.Core.F >= c.fieldEnd {
		return 0
	}
	return c.fieldEnd - c.Core.F
}

// earliestCancel returns the smallest entry of a frames slice, the
// CanQueueAfter of that action.
func earliestCancel(f []int) int {
	m := f[0]
	for _, v := range f[1:] {
		m = min(m, v)
	}
	return m
}
