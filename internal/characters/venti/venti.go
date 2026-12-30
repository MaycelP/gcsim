package venti

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	qPos                info.Point
	qAbsorb             attributes.Element
	absorbCheckLocation info.AttackPattern
	aiAbsorb            info.AttackInfo
	snapAbsorb          info.Snapshot
	c4bonus             []float64
	stormeyeExtensions  int
	stormeyeLastTick    int
	stormeyeExtraTicks  int
	stormeyeExtraTick   func()
	absorbedTick        func()
	absorbedLastTick    int
	hexDmgBuff          []float64
	c6HexBonus          []float64
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	// Witch's Homework quest upgrade, opt-in with hexerei=1
	c.IsHexerei = p.Params["hexerei"] != 0

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	if c.Base.Cons >= 4 {
		if c.IsHexerei {
			c.c4Hex()
		} else {
			c.c4()
		}
	}
	if c.Base.Cons >= 6 && c.IsHexerei {
		c.c6Hex()
	}
	c.hexInit()
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 9
	}
	return c.Character.AnimationStartDelay(k)
}
