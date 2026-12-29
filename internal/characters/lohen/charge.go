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
	// estimated: the two Charged Attack hits.
	chargeHitmarks = []int{14, 22}
	chargeFrames   []int

	chargeHitlag = []float64{0, 0.02}
)

const (
	// estimate: fits the Masterstroke N1C cycle, hitlag included
	chargeToNext = 24
	// estimated: CA -> dash / jump / swap at its 2nd hit.
	chargeToDash = 22
)

func init() {
	// Charged Attack
	chargeFrames = frames.InitAbilSlice(chargeToNext) // -> N1 / E / Q / walk
	chargeFrames[action.ActionDash] = chargeToDash
	chargeFrames[action.ActionJump] = chargeToDash
	chargeFrames[action.ActionSwap] = chargeToDash
}

// ChargeAttack is two hits; in Masterstroke they are Cryo off the Skill's row,
// not infusable, each with its own Joy gate.
func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	mode := c.inMode()
	for i, hitmark := range chargeHitmarks {
		c.QueueCharTask(func() { c.chargeHit(i, mode) }, hitmark)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeFrames[action.ActionDash], // earliest cancel
		State:           action.ChargeAttackState,
	}, nil
}

func (c *char) chargeHit(i int, mode bool) {
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               fmt.Sprintf("Charge %v", i),
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagNormalAttack,
		ICDGroup:           attacks.ICDGroupLohenElementalArt,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		PoiseDMG:           60,
		Mult:               charge[i][c.TalentLvlAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   chargeHitlag[i] * 60,
		CanBeDefenseHalted: chargeHitlag[i] > 0,
	}
	var cbs []info.AttackCBFunc
	if mode {
		ai.Abil = fmt.Sprintf("Masterstroke Charge %v", i)
		ai.Element = attributes.Cryo
		ai.IgnoreInfusion = true
		ai.Mult = modeCharge[i][c.TalentLvlSkill()]
		joy := c.joyCAACB
		if i == 1 {
			joy = c.joyCABCB
		}
		cbs = append(cbs, joy, c.particleCB, c.c2CB)
	}
	ap := combat.NewBoxHitOnTarget(c.Core.Combat.Player(), nil, 3.5, 4.8)
	c.Core.QueueAttack(ai, ap, 0, 0, cbs...)
}
