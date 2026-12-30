package danica

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// With the Storm Anchor out, Normal Attacks are Electro Anchor attacks on the Skill talent.
// Poise, hitlag and hitboxes are Dehya's (her N3 poise split over two hits).

var (
	attackFrames   [][]int
	attackHitmarks = [][]int{{19}, {26}, {26, 26 + 14}, {41}} // N1 estimate, N2-N4 Dehya's (N3/N4 split unresolved)
	attackNext     = []int{27, 37, 51, 85}                    // N4's 85 is Dehya's

	attackPoiseDMG        = []float64{93.33, 92.72, 57.57, 143.17}
	attackHitlagHaltFrame = []float64{0.09, 0.10, 0.08, 0.12}
	attackHitboxes        = [][]float64{{2.2}, {2.3, 4.3}, {1.8}, {3, 4.3}}
	attackOffsets         = []float64{0.5, -1.3, 0.5, -0.8}

	normalRows = [normalHitNum][]float64{attackN1, attackN2, attackN3, attackN4}
	anchorRows = [normalHitNum][]float64{skillAnchor1, skillAnchor2, skillAnchor3, skillAnchor4}
)

const (
	normalHitNum = 4

	exciteOnField = 25.0
	a4ExtraPer    = 25.0
)

func init() {
	attackFrames = make([][]int, normalHitNum)
	for i := range normalHitNum {
		last := attackHitmarks[i][len(attackHitmarks[i])-1]
		attackFrames[i] = frames.InitNormalCancelSlice(last, max(attackNext[i], last))
	}
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if p["hold"] == 1 {
		if !c.edictLive() {
			return action.Info{}, errors.New("danica: attack[hold=1] needs C2's Cleansing Edict")
		}
		return c.edictPurge(), nil
	}
	anchored := c.anchorLive()
	if anchored {
		c.applySkip()
	}
	n := c.NormalCounter

	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               fmt.Sprintf("Normal %v", n),
		AttackTag:          attacks.AttackTagNormal,
		ICDTag:             attacks.ICDTagNormalAttack,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           attackPoiseDMG[n],
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               normalRows[n][c.TalentLvlAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
		CanBeDefenseHalted: true,
	}
	var cb info.AttackCBFunc
	if anchored {
		ai.Abil = fmt.Sprintf("Anchor Normal %v", n)
		ai.Element = attributes.Electro
		ai.IgnoreInfusion = true
		ai.Mult = anchorRows[n][c.TalentLvlSkill()]
		cb = c.anchorNACB()
	}

	var ap info.AttackPattern
	if n == 1 || n == 3 {
		ap = combat.NewBoxHitOnTarget(
			c.Core.Combat.Player(),
			info.Point{Y: attackOffsets[n]},
			attackHitboxes[n][0],
			attackHitboxes[n][1],
		)
	} else {
		ap = combat.NewCircleHitOnTarget(
			c.Core.Combat.Player(),
			info.Point{Y: attackOffsets[n]},
			attackHitboxes[n][0],
		)
	}
	// on her own clock: hitlag delays the second hit
	for _, h := range attackHitmarks[n] {
		c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0, cb) }, h)
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[n][len(attackHitmarks[n])-1],
		State:           action.NormalAttackState,
	}, nil
}

// Each Will to Purge makes every later Anchor string in the form skip one more stage (max 3).
// Counting the use that enters the form is inferred (estimate).
func (c *char) applySkip() {
	if c.NormalCounter != 0 || c.skipLevel == 0 {
		return
	}
	c.NormalCounter = min(c.skipLevel, normalHitNum-1)
}

// once per stage, none in Royal Guard form
func (c *char) anchorNACB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy || done {
			return
		}
		done = true
		switch c.form {
		case formGuardian:
		case formCombat:
			c.addExcitement(exciteOnField+a4ExtraPer*float64(c.a4Stacks), "anchor normal attack")
		default:
			c.addExcitement(exciteOnField, "anchor normal attack")
		}
	}
}
