package lohen

import (
	"math"

	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Every animation length is an estimate (see the issues in config.yml).

// In Masterstroke (Skill) Lohen's Cryo attacks build Joy and teammates' damage
// builds Will to Win. At full Joy the Skill becomes Etched Into Bone and Soul.
// Etched and the burst scale with Will to Win.
type char struct {
	*tmpl.Character

	// Masterstroke
	modeSrc  int  // frame the current (or last) Masterstroke started; -1 before the first
	modeLive bool // its length is the modeKey status

	joy        float64
	will       float64
	willMax    float64 // 100, 300 at C1
	willEff    float64 // 1, 5 at C1
	etchedUsed int
	etchedMax  int // 3, 5 at C6
	c6Mark     bool
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	c.modeSrc = -1

	c.willMax = willMaxBase
	c.willEff = 1
	if c.Base.Cons >= 1 {
		// C1: "500% as much" Will to Win and a "300%" max, as 1 + ratio
		c.willMax *= 1 + c1Max
		c.willEff *= 1 + c1Eff
	}
	c.etchedMax = etchedMaxBase
	if c.Base.Cons >= 6 {
		c.etchedMax += c6ExtraEtched
	}

	hex, ok := p.Params["hexerei"]
	if !ok {
		// default hexerei is enabled
		hex = 1
	}
	c.IsHexerei = hex != 0

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.modeInit()
	c.willInit()
	c.a4Init()
	return nil
}

// AnimationStartDelay: Xingqiu / Yelan N0 delays are unmeasured for Lohen, so
// the template defaults apply.

// inMode reports whether Masterstroke is live.
func (c *char) inMode() bool {
	return c.modeLive && c.StatusIsActive(modeKey)
}

// TalentLvlSkill adds High Spirits' +1. It only overrides *char: reads through
// the CharWrapper outside this package do not see it.
func (c *char) TalentLvlSkill() int {
	lvl := c.Character.TalentLvlSkill()
	if c.StatusIsActive(highSpiritsKey) {
		lvl++
	}
	return min(lvl, 14)
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	// Etched has no cooldown; it needs full Joy and a use left
	if a == action.ActionSkill && c.inMode() {
		if c.joy >= joyMax && c.etchedUsed < c.etchedMax {
			return true, action.NoFailure
		}
		return false, action.SkillCD
	}
	return c.Character.ActionReady(a, p)
}

// ActionStam: the Charged Attack costs 10 Stamina in Masterstroke, 25 outside.
func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge && c.inMode() {
		return modeCAStam
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "mode":
		if !c.inMode() {
			return 0, nil
		}
		return c.StatusDuration(modeKey), nil
	case "joy":
		return c.joy, nil
	case "will":
		return c.will, nil
	case "etched":
		return c.etchedUsed, nil
	case "highspirits":
		return c.StatusIsActive(highSpiritsKey), nil
	default:
		return c.Character.Condition(fields)
	}
}

// fracCeil returns ceil(l * frac): a fraction of a state, rounded up.
func fracCeil(l int, frac float64) int {
	return int(math.Ceil(float64(l)*frac - 1e-9))
}
