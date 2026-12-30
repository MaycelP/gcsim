package valeriy

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character

	momentum      float64 // Impact Momentum; kept while off-field
	naMortarUntil int     // end of the window in which a Normal Attack becomes the Mortar

	// Offensive Directive
	odStacks int
	odExpiry int
	odSpent  float64 // Impact Momentum consumed by the last Mortar (A4)

	// Burst funnel and A1
	funnelGen int
	a1From    int
	a1Until   int
	a1Gained  float64

	c1FirstSkill bool
	c2Overflow   float64 // excess Impact Momentum already added to the live shield
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{c1FirstSkill: true}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.NormalCon = 3
	c.SkillCon = 5

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.directiveInit()
	c.a1Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "momentum":
		return c.momentum, nil
	case "directive":
		return c.odLive(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) momentumCap() float64 {
	if c.Base.Cons >= 4 {
		return 130
	}
	return 100
}

// addMomentum applies C4's +30% charging efficiency and the cap. Any excess
// goes to the shield at C2.
func (c *char) addMomentum(gain float64) {
	if c.Base.Cons >= 4 {
		gain *= 1.3
	}
	room := c.momentumCap() - c.momentum
	add := min(gain, room)
	c.momentum += add
	c.c2OverflowShield(gain - add)
}
