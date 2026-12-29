package anastasya

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	normalHitNum = 5
	lanceHitNum  = 5
)

var (
	// Bow Normal Attack: Fischl's. Multi-arrow stages fire together (estimate).
	attackHitmarks = []int{15, 11, 24, 26, 21}
	attackFrames   [][]int

	// Blessed Spear string: split between stages good to about 3 f
	lanceHitmarks = [][]int{{6}, {6, 20}, {17}, {10, 27, 33}, {33, 42, 48}}
	lanceFrames   [][]int

	// arrows per bow stage: 3-Hit x2, 4-Hit x3
	attackArrows = []int{1, 1, 2, 3, 1}

	lanceSSC = [lanceHitNum][]float64{skillLance1SSC, skillLance2SSC, skillLance3SSC, skillLance4SSC, skillLance5SSC}
	lanceSSw = [lanceHitNum][]float64{skillLance1SSw, skillLance2SSw, skillLance3SSw, skillLance4SSw, skillLance5SSw}
)

func init() {
	// bow (Fischl)
	attackFrames = make([][]int, normalHitNum)
	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0], 25)
	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1], 22)
	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2], 38)
	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3], 32)
	attackFrames[4] = frames.InitNormalCancelSlice(attackHitmarks[4], 67)

	// lance
	lanceFrames = make([][]int, lanceHitNum)
	lanceFrames[0] = frames.InitNormalCancelSlice(lanceHitmarks[0][0], 17)
	lanceFrames[1] = frames.InitNormalCancelSlice(lanceHitmarks[1][1], 32)
	lanceFrames[2] = frames.InitNormalCancelSlice(lanceHitmarks[2][0], 37)
	lanceFrames[3] = frames.InitNormalCancelSlice(lanceHitmarks[3][2], 49)
	lanceFrames[4] = frames.InitNormalCancelSlice(lanceHitmarks[4][2], 71)
}

// Normal Attack: up to 5 bow shots. While she holds the Blessing of Honor her Normal Attacks are
// replaced by the Blessed Spear string instead.
func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.honorLive() {
		return c.lanceAttack(), nil
	}

	travel, ok := p["travel"]
	if !ok {
		travel = 10
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("Normal %v", c.NormalCounter),
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       attack[c.NormalCounter][c.TalentLvlAttack()],
	}
	c.c2HonorMult(&ai)
	for range attackArrows[c.NormalCounter] {
		c.Core.QueueAttack(
			ai,
			combat.NewBoxHit(
				c.Core.Combat.Player(),
				c.Core.Combat.PrimaryTarget(),
				info.Point{Y: -0.5},
				0.1,
				1,
			),
			attackHitmarks[c.NormalCounter],
			attackHitmarks[c.NormalCounter]+travel,
		)
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[c.NormalCounter],
		State:           action.NormalAttackState,
	}, nil
}

// lanceAttack is one Blessed Spear stage: uninfusable AoE Cryo DMG, the final instance Stellar
// Glimmer in Radiance. Starting a stage speeds the others' Seal, hit or not (seal.go).
func (c *char) lanceAttack() action.Info {
	n := c.NormalCounter
	lvl := c.TalentLvlSkill()
	hitmarks := lanceHitmarks[n]

	gainDelay := 0
	if n == lanceHitNum-1 {
		gainDelay = sealHonorStage5Delay
	}
	c.Core.Tasks.Add(func() { c.shortenOthersSeal(n) }, gainDelay)

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 0.5}, 3)
	for i, h := range hitmarks {
		if i == len(hitmarks)-1 {
			// the final instance checks Radiance when it lands
			c.Core.Tasks.Add(func() { c.lanceFinal(n, lvl, ap) }, h)
			continue
		}
		c.Core.QueueAttack(c.lanceInfo(n, lvl), ap, h, h)
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, lanceFrames),
		AnimationLength: lanceFrames[n][action.InvalidAction],
		CanQueueAfter:   hitmarks[len(hitmarks)-1],
		State:           action.NormalAttackState,
	}
}

func (c *char) lanceInfo(n, lvl int) info.AttackInfo {
	ai := info.AttackInfo{
		ActorIndex:     c.Index(),
		Abil:           fmt.Sprintf("Blessed Spear %v", n),
		AttackTag:      attacks.AttackTagNormal,
		ICDTag:         attacks.ICDTagAnastasyaLance,
		ICDGroup:       attacks.ICDGroupAnastasyaLance,
		StrikeType:     attacks.StrikeTypeSlash,
		Element:        attributes.Cryo,
		Durability:     25,
		IgnoreInfusion: true,
		Mult:           lance[n][lvl],
	}
	c.c2HonorMult(&ai)
	return ai
}

func (c *char) lanceFinal(n, lvl int, ap info.AttackPattern) {
	ai := c.lanceInfo(n, lvl)
	switch c.getRadiance() {
	case radianceStellarConduct:
		ai = c.stellarInfo(ai.Abil, attacks.AttackTagDirectStellarConduct, lanceSSC[n][lvl])
	case radianceStellarSwirl:
		ai = c.stellarInfo(ai.Abil, attacks.AttackTagDirectStellarSwirl, lanceSSw[n][lvl])
	}
	if ai.AttackTag != attacks.AttackTagNormal {
		c.c2HonorMult(&ai)
	}
	c.Core.QueueAttack(ai, ap, 0, 0)
}
