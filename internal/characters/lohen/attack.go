package lohen

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	// estimate: based on Flins; N3's three hits are estimates of their own
	attackHitmarks = [][]int{{11}, {11}, {12, 16, 20}, {20}, {20, 29}}
	attackFrames   [][]int

	attackStrike = [][]attacks.StrikeType{
		{attacks.StrikeTypeSpear},
		{attacks.StrikeTypeSpear},
		{attacks.StrikeTypeSlash, attacks.StrikeTypeSlash, attacks.StrikeTypeSlash},
		{attacks.StrikeTypeDefault},
		{attacks.StrikeTypeSlash, attacks.StrikeTypeSlash},
	}
	attackPoise  = [][]float64{{50.2}, {52.5}, {24, 24, 24}, {70}, {43, 43}}
	attackHitlag = [][]float64{{0}, {0.02}, {0, 0, 0.02}, {0}, {0.02, 0.03}}
	// defense halt on N2 and N5-2; assumed on the other hits with hitlag
	attackDefHalt = [][]bool{{false}, {true}, {false, false, true}, {false}, {true, true}}
)

const normalHitNum = 5

func init() {
	// Normal Attack, estimates, mostly from Flins. After N5 the CA starts from
	// standby, like N5 -> N1.
	attackFrames = make([][]int, normalHitNum)
	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 31) // N1 -> walk
	attackFrames[0][action.ActionAttack] = 14
	attackFrames[0][action.ActionCharge] = 18

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 31) // N2 -> walk
	attackFrames[1][action.ActionAttack] = 16
	attackFrames[1][action.ActionCharge] = 27

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][2], 45) // N3 -> walk
	attackFrames[2][action.ActionAttack] = 26
	attackFrames[2][action.ActionCharge] = 28

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 67) // N4 -> walk
	attackFrames[3][action.ActionAttack] = 40
	attackFrames[3][action.ActionCharge] = 42

	attackFrames[4] = frames.InitNormalCancelSlice(attackHitmarks[4][1], 68) // N5 -> N1 / CA
	attackFrames[4][action.ActionWalk] = 58
}

// Attack is Physical, or in Masterstroke Cryo off the Skill's rows (read at the
// hit) and not infusable.
func (c *char) Attack(p map[string]int) (action.Info, error) {
	n := c.NormalCounter
	mode := c.inMode()

	for i, hitmark := range attackHitmarks[n] {
		c.QueueCharTask(func() { c.attackHit(n, i, mode) }, hitmark)
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[n][len(attackHitmarks[n])-1],
		State:           action.NormalAttackState,
	}, nil
}

func (c *char) attackHit(n, i int, mode bool) {
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               fmt.Sprintf("Normal %v", n),
		AttackTag:          attacks.AttackTagNormal,
		ICDTag:             attacks.ICDTagNormalAttack,
		ICDGroup:           attacks.ICDGroupLohenElementalArt,
		StrikeType:         attackStrike[n][i],
		Element:            attributes.Physical,
		Durability:         25,
		PoiseDMG:           attackPoise[n][i],
		Mult:               attack[n][i][c.TalentLvlAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   attackHitlag[n][i] * 60,
		CanBeDefenseHalted: attackDefHalt[n][i],
	}
	var cbs []info.AttackCBFunc
	if mode {
		ai.Abil = fmt.Sprintf("Masterstroke %v", n)
		ai.Element = attributes.Cryo
		ai.IgnoreInfusion = true
		ai.Mult = modeAttack[n][i][c.TalentLvlSkill()]
		cbs = append(cbs, c.joyNACB, c.particleCB, c.c2CB)
	}
	c.Core.QueueAttack(ai, c.attackPattern(n, i, mode), 0, 0, cbs...)
}

// attackPattern returns the hit shape; Masterstroke enlarges some of them.
func (c *char) attackPattern(n, i int, mode bool) info.AttackPattern {
	pl := c.Core.Combat.Player()
	pick := func(out, in float64) float64 {
		if mode {
			return in
		}
		return out
	}
	switch n {
	case 0:
		return combat.NewCircleHitOnTargetFanAngle(pl, info.Point{Y: 0.5}, pick(2.8, 3.2), 135)
	case 1:
		return combat.NewBoxHitOnTarget(pl, info.Point{Y: -0.2}, 2.2, 3.5)
	case 2:
		switch i {
		case 0:
			return combat.NewBoxHitOnTarget(pl, nil, 2.7, pick(2.8, 3.1))
		case 1:
			return combat.NewBoxHitOnTarget(pl, nil, 2.5, 3.1)
		default:
			return combat.NewBoxHitOnTarget(pl, nil, 2.2, 2.7)
		}
	case 3:
		return combat.NewCircleHitOnTargetFanAngle(pl, info.Point{Y: 0.5}, pick(2.8, 3.3), 150)
	default:
		if i == 0 {
			return combat.NewBoxHitOnTarget(pl, info.Point{Y: -0.4}, 2.2, pick(3.8, 4.1))
		}
		return combat.NewCircleHitOnTarget(pl, info.Point{Y: 1.2}, pick(2.8, 3.0))
	}
}
