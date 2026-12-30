package valeriy

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// TODO: count frames; Normal Attack frames are Kuki Shinobu's (N3 -> N1 uses
// her N3 -> N4).
var (
	attackFrames   [][]int
	attackHitmarks = []int{12, 13, 13}
)

const normalHitNum = 3

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0], 23) // N1 -> CA
	attackFrames[0][action.ActionAttack] = 19                             // N1 -> N2

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1], 27) // N2 -> CA
	attackFrames[1][action.ActionAttack] = 17                             // N2 -> N3

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2], 50) // N3 -> CA
	attackFrames[2][action.ActionAttack] = 42                             // N3 -> N1
}

// For 0.8s after the Skill or Burst animation ends, a Normal Attack with at
// least 40 Impact Momentum and 18 Stamina becomes Direct-Fire Mortar. With
// fewer points the window stays open.
const (
	naMortarWindow = 0.8 * 60
	naMortarStam   = 18
)

func (c *char) openNAMortar() {
	c.naMortarUntil = c.Core.F + naMortarWindow
}

func (c *char) naMortar() bool {
	return c.Core.F < c.naMortarUntil && c.mortarReady() && c.Core.Player.Stam >= naMortarStam
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.naMortar() {
		c.naMortarUntil = 0
		// The converted attack spends the Charged Attack's Stamina; the player
		// only does so for ActionCharge and ActionDash, so it is spent here.
		c.Core.Player.UseStam(c.Core.Player.AbilStamCost(c.Index(), action.ActionCharge, p), action.ActionCharge)
		return c.mortar(false), nil
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("Normal %v", c.NormalCounter),
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       attack[c.NormalCounter][c.TalentLvlAttack()],
	}
	// TODO: hitbox size is an estimate
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 2),
		attackHitmarks[c.NormalCounter],
		attackHitmarks[c.NormalCounter],
	)

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[c.NormalCounter],
		State:           action.NormalAttackState,
	}, nil
}
