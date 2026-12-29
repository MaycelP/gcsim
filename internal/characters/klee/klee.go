package klee

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	c1Chance float64
	// number of Explosive Sparks held; only meaningful while a1SparkKey is active
	sparks int
	// source frame of the current Sparks 'n' Splash; -1 when none is running or it was ended by leaving the field
	burstSrc int
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	c.SetNumCharges(action.ActionSkill, 2)

	// Witch's Eve Rite quest upgrade, opt-in with hexerei=1
	c.IsHexerei = p.Params["hexerei"] != 0

	c.burstSrc = -1

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.onExitField()
	c.boomBadgeInit()
	return nil
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		if c.sparkCount() > 0 {
			return 0
		}
		return 50
	}
	return c.Character.ActionStam(a, p)
}

// Hexerei: Secret Rite: during Sparks 'n' Splash the Normal Attack sequence does not reset.
func (c *char) ResetNormalCounter() {
	if c.secretRiteNormals() && c.Core.Status.Duration(burstKey) > 0 {
		return
	}
	c.Character.ResetNormalCounter()
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "sparks":
		return c.sparkCount(), nil
	case "boom-badges":
		return c.boomBadgeCount(), nil
	default:
		return c.Character.Condition(fields)
	}
}
