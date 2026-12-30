package vesna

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
	// N1 22: counted. N2-N6: counted, +-2.5 to +-5 frames.
	attackHitmarks = [][]int{{22}, {14}, {12, 12 + 15}, {14}, {14}, {21}}
	attackFrames   [][]int
	// attackModeCheck is where a Normal Attack's element is decided.
	attackModeCheck []int

	attackFirstHitNorm = []float64{0.04782609, 0.056451607, 0.044, 0.10359088, 0.05657141, 0.077916615}

	// A box's size is (width, depth), extending forward from its offset.
	attackPoise    = [][]float64{{42.3}, {51.0}, {29.4, 29.4}, {61.9}, {65.3}, {75.6}}
	attackHitlag   = [][]float64{{0.05}, {0.05}, {0.03, 0.03}, {0.02}, {0.03}, {0.08}}
	attackOffsets  = []info.Point{{Y: -1.0}, {Y: 0.98}, {Y: -1.53}, {Y: 0.2}, {Y: 0.5}, {X: -0.43, Y: -0.76}}
	attackBoxes    = [][]float64{{2.26, 5.43}, nil, {2.26, 5.43}, nil, nil, {6, 5}}
	attackRadiuses = []float64{0, 2.4, 0, 3.0, 2.8, 0}
)

const (
	normalHitNum       = 6
	attackHitlagFactor = 0.01
)

func init() {
	naFrozen := make([]int, normalHitNum)
	for n, hits := range attackHitlag {
		for _, halt := range hits {
			naFrozen[n] += hitlagFrames(halt, attackHitlagFactor, true)
		}
	}

	attackModeCheck = make([]int, normalHitNum)
	for n := range normalHitNum {
		attackModeCheck[n] = modeCheckFrame(attackHitmarks[n][0], attackFirstHitNorm[n])
	}

	// Normal Attack. Counted: the attack / charge values passed to realToChar.
	// Estimates: walk, cancels into skill / burst / dash / jump / swap (at the
	// last hit, Odette's shape), N3-N6 lengths, N4 -> CA (Odette's), N5 / N6 ->
	// CA (N6 judged).
	attackFrames = make([][]int, normalHitNum)

	n1 := realToChar(31, naFrozen[0])
	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], n1)
	attackFrames[0][action.ActionAttack] = n1
	attackFrames[0][action.ActionCharge] = n1
	attackFrames[0][action.ActionWalk] = n1

	n2 := realToChar(35, naFrozen[1])
	n2CA := realToChar(36, naFrozen[1])
	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], max(n2, n2CA))
	attackFrames[1][action.ActionAttack] = n2
	attackFrames[1][action.ActionCharge] = n2CA
	attackFrames[1][action.ActionWalk] = 23

	n3 := realToChar(43, naFrozen[2])
	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][1], 69)
	attackFrames[2][action.ActionAttack] = n3
	attackFrames[2][action.ActionCharge] = n3
	attackFrames[2][action.ActionWalk] = 63

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 85)
	attackFrames[3][action.ActionAttack] = realToChar(30, naFrozen[3])
	attackFrames[3][action.ActionCharge] = 73

	attackFrames[4] = frames.InitNormalCancelSlice(attackHitmarks[4][0], 70)
	attackFrames[4][action.ActionAttack] = realToChar(45, naFrozen[4])

	attackFrames[5] = frames.InitNormalCancelSlice(attackHitmarks[5][0], 70)
	attackFrames[5][action.ActionAttack] = realToChar(49, naFrozen[5])
}

// Attack: 6 hits. In Armed for Action they are non-overridable Anemo and summon
// Wind Pinions; the element is decided once, at attackModeCheck.
// At C6, in the Transpose window, the press is Transpose instead, but gcsim
// still treats it as a Normal Attack action (see cons.go).
func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.transposeReady() {
		return c.transpose(), nil
	}
	c.transposed = false

	n := c.NormalCounter

	// queued before the hits, so it runs first on the same frame
	wind := false
	c.QueueCharTask(func() { wind = c.inMode() }, attackModeCheck[n])

	for i, mult := range attack[n] {
		c.QueueCharTask(func() {
			ai := info.AttackInfo{
				ActorIndex:         c.Index(),
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				ICDGroup:           attacks.ICDGroupDefault,
				StrikeType:         attacks.StrikeTypeSlash,
				PoiseDMG:           attackPoise[n][i],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentLvlAttack()],
				HitlagFactor:       attackHitlagFactor,
				HitlagHaltFrames:   attackHitlag[n][i] * 60,
				CanBeDefenseHalted: true,
			}
			if wind {
				ai.Element = attributes.Anemo
				ai.IgnoreInfusion = true
			}
			c.Core.QueueAttack(ai, c.attackPattern(n), 0, 0)
			c.summonPinions(pinionsNA[n][i], pinionTravel)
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

func (c *char) attackPattern(n int) info.AttackPattern {
	if box := attackBoxes[n]; box != nil {
		return combat.NewBoxHitOnTarget(c.Core.Combat.Player(), attackOffsets[n], box[0], box[1])
	}
	return combat.NewCircleHitOnTarget(c.Core.Combat.Player(), attackOffsets[n], attackRadiuses[n])
}
