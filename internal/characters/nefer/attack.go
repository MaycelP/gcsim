package nefer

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
	// Normal Attack: N3 is two hits.
	attackFrames   [][]int
	attackHitmarks = [][]int{{10}, {8}, {10, 26}, {22}}

	// Per hit: poise, hitlag (s), offset ahead of the player, and a circle radius
	// or a box (width, length).
	attackPoise   = [][]float64{{39.5}, {40.9}, {26.35, 26.35}, {63.4}}
	attackHitlag  = [][]float64{{0.035}, {0.035}, {0.03, 0.03}, {0.05}}
	attackOffsets = [][]float64{{0.5}, {1.2}, {1.2, -0.3}, {1.0}}
	attackRadius  = [][]float64{{1.5}, {0}, {2.1, 0}, {2.5}}
	attackBox     = [][][]float64{{nil}, {{2, 3.5}}, {nil, {2.5, 3}}, {nil}}
)

const (
	attackHitlagFactor = 0.01
	normalHitNum       = 4
)

func init() {
	// Normal Attack
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 40) // N1 -> CA
	attackFrames[0][action.ActionAttack] = 15
	attackFrames[0][action.ActionWalk] = 33

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 38) // N2 -> CA
	attackFrames[1][action.ActionAttack] = 20
	attackFrames[1][action.ActionWalk] = 34

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][1], 62) // N3 -> CA
	attackFrames[2][action.ActionAttack] = 49
	attackFrames[2][action.ActionWalk] = 50

	// N4 -> CA not counted; N4 -> N1 is used
	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 63) // N4 -> Walk
	attackFrames[3][action.ActionAttack] = 51
	attackFrames[3][action.ActionCharge] = 51
}

func (c *char) attackPattern(n, i int) info.AttackPattern {
	off := info.Point{Y: attackOffsets[n][i]}
	if attackRadius[n][i] > 0 {
		return combat.NewCircleHitOnTarget(c.Core.Combat.Player(), off, attackRadius[n][i])
	}
	b := attackBox[n][i]
	return combat.NewBoxHitOnTarget(c.Core.Combat.Player(), off, b[0], b[1])
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	n := c.NormalCounter
	for i, mult := range attack[n] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeDefault,
			PoiseDMG:           attackPoise[n][i],
			Element:            attributes.Dendro,
			Durability:         25,
			Mult:               mult[c.TalentLvlAttack()],
			HitlagFactor:       attackHitlagFactor,
			HitlagHaltFrames:   attackHitlag[n][i] * 60,
			CanBeDefenseHalted: true,
		}
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, c.attackPattern(n, i), 0, 0)
		}, attackHitmarks[n][i])
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[n][len(attackHitmarks[n])-1],
		State:           action.NormalAttackState,
	}, nil
}
