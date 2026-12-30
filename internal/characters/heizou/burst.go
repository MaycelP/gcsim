package heizou

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(72)
	burstFrames[action.ActionAttack] = 71
	burstFrames[action.ActionSkill] = 71
	burstFrames[action.ActionJump] = 70
	burstFrames[action.ActionSwap] = 69
}

const (
	burstHitmark     = 34
	irisExplodeDelay = 40
)

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.burstTaggedCount = 0
	burstCB := func(a info.AttackCB) {
		// check if enemy
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		// only opponents affected by Hydro/Pyro/Cryo/Electro get an iris
		ele := irisElement(a.Target)
		if ele == attributes.NoElement {
			c.Core.Log.NewEvent(
				"No valid aura detected, omitting iris",
				glog.LogCharacterEvent,
				c.Index(),
			).Write("target", a.Target.Key())
			return
		}
		// max 4 tagged
		if c.burstTaggedCount == 4 {
			return
		}
		c.burstTaggedCount++
		c.irisDmg(a.Target, ele, c.burstTaggedCount)
	}
	auraCheck := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Windmuster Iris (Aura check)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 0,
		Mult:       0,
		NoImpulse:  true,
	}
	// should only hit enemies
	ap := combat.NewCircleHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), nil, 6)
	ap.SkipTargets[info.TargettableGadget] = true
	c.Core.QueueAttack(auraCheck, ap, burstHitmark, burstHitmark, burstCB)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Fudou Style Vacuum Slugger",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentLvlBurst()],
	}
	// TODO: does heizou burst snapshot?
	// TODO: heizou burst travel time parameter
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), nil, 6),
		burstHitmark,
		burstHitmark,
	)

	// TODO: Check CD with or without delay, check energy consume frame
	c.SetCD(action.ActionBurst, 12*60)
	c.ConsumeEnergy(3)
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

// When Vacuum Slugger hits opponents affected by Hydro/Pyro/Cryo/Electro,
// these opponents will be afflicted with Windmuster Iris.
// This Windmuster Iris will explode after a moment and dissipate,
// dealing AoE DMG of the corresponding aforementioned elemental type.
func (c *char) irisDmg(t info.Target, ele attributes.Element, count int) {
	// TODO: does burst iris snapshot
	aiAbs := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Windmuster Iris",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    ele,
		Durability: 25,
		Mult:       burstIris[c.TalentLvlBurst()],
	}

	c.Core.QueueAttack(aiAbs, combat.NewCircleHitOnTarget(t, nil, 2.5), 0, irisExplodeDelay) // if any of this is wrong blame Koli

	// C4 energy comes from the iris explosion
	if c.Base.Cons >= 4 {
		c.Core.Tasks.Add(func() { c.c4(count) }, irisExplodeDelay)
	}
}

// irisElement returns the element of the Windmuster Iris for the target's
// current aura, or NoElement if it has none of Hydro/Pyro/Cryo/Electro
func irisElement(t info.Target) attributes.Element {
	x, ok := t.(info.TargetWithAura)
	if !ok {
		// TODO: check if this is correct? should we be doing nothing here?
		return attributes.NoElement
	}
	auraPriority := []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo}
	for _, ele := range auraPriority {
		if x.AuraContains(ele) {
			return ele
		}
	}
	return attributes.NoElement
}
