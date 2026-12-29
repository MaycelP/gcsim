package kachina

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
	attackFrames [][]int
	// N2 has two hits.
	attackHitmarks = [][]int{{11}, {14, 18}, {21}, {15}}

	attackPoiseDMG    = [][]float64{{45.95}, {25.65, 28.49}, {65.51}, {72.03}}
	attackHitlagHaltF = [][]float64{{0.06}, {0.06, 0.06}, {0}, {0.01}}
	attackDefHalt     = [][]bool{{true}, {true, true}, {false}, {true}}
)

const normalHitNum = 4

func init() {
	// N -> N / CA / walk and N4 -> N1 / walk are counted. Every other follow-up
	// is not counted: the hitmark is used.
	attackFrames = make([][]int, normalHitNum)
	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 31) // N1 -> Walk
	attackFrames[0][action.ActionAttack] = 18
	attackFrames[0][action.ActionCharge] = 20

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][1], 52) // N2 -> Walk
	attackFrames[1][action.ActionAttack] = 41
	attackFrames[1][action.ActionCharge] = 41

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][0], 52) // N3 -> Walk
	attackFrames[2][action.ActionAttack] = 44
	attackFrames[2][action.ActionCharge] = 45

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 51) // N4 -> N1
	attackFrames[3][action.ActionWalk] = 49
}

// Normal Attack: while riding Turbo Twirly, Normal Attack is the mounted slam
// (twirly.go).
func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.twirly == twirlyRiding {
		return c.mountedSlam(), nil
	}

	for i, mult := range attack[c.NormalCounter] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", c.NormalCounter),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			PoiseDMG:           attackPoiseDMG[c.NormalCounter][i],
			Mult:               mult[c.TalentLvlAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltF[c.NormalCounter][i] * 60,
			CanBeDefenseHalted: attackDefHalt[c.NormalCounter][i],
		}
		hm := attackHitmarks[c.NormalCounter][i]
		c.Core.QueueAttack(ai, c.attackPattern(c.NormalCounter, i), hm, hm)
	}

	defer c.AdvanceNormalIndex()
	hm := attackHitmarks[c.NormalCounter]
	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   hm[len(hm)-1],
		State:           action.NormalAttackState,
	}, nil
}

func (c *char) attackPattern(n, i int) info.AttackPattern {
	player := c.Core.Combat.Player()
	switch {
	case n == 1 && i == 0:
		return combat.NewBoxHitOnTarget(player, info.Point{Y: -0.3}, 1.8, 2.5)
	case n == 2:
		return combat.NewCircleHitOnTarget(player, info.Point{Y: 0.4}, 2.3)
	case n == 3:
		return combat.NewBoxHitOnTarget(player, nil, 1.8, 4.0)
	default:
		return combat.NewCircleHitOnTargetFanAngle(player, info.Point{Y: 0.5}, 2.0, 270)
	}
}
