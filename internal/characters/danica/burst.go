package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// In Radiance the first and fifth hits also deal Stellar-Conduct DMG. For 20s, an Attendant Form in
// Radiance is enhanced. The 20s is taken to start at the press, not the first hit (estimate).

var burstFrames []int

const (
	burstAbil     = "Rite to Cleanse the World"
	burstHits     = 5
	burstRadius   = 7
	c1GuardianMul = 2.0
	c1CombatMul   = 2.2
	enhanceTick   = 6

	guardEnhanceKey = "danica-guardian-enhancement"

	burstFirstHitmark = 101 // first of the five hits
	burstCancel       = 107
)

func init() {
	// burst -> x; dash and jump are estimates, swap is only bounded (111 at most).
	// Some casts run about 18 f longer, cause unknown; not modelled.
	burstFrames = frames.InitAbilSlice(burstCancel)
}

var (
	burstRows    = [burstHits][]float64{burstB1, burstB234, burstB234, burstB234, burstB5}
	burstGauges  = [burstHits]info.Durability{25, 0, 25, 0, 25}
	burstOffsets = [burstHits]int{0, 6, 12, 24, 50}
)

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.burstSrc = c.Core.F
	c.windowUntil = c.Core.F + int(burstBuffDur*60)
	c.restored = false
	c.syncEnhancement()
	c.enhanceTicker(c.burstSrc)

	for i := range burstHits {
		c.Core.Tasks.Add(func() { c.burstHit(i) }, burstFirstHitmark+burstOffsets[i])
	}

	c.ConsumeEnergy(5)
	c.SetCD(action.ActionBurst, int(burstCd*60))

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

func (c *char) burstHit(i int) {
	lvl := c.TalentLvlBurst()
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       burstAbil,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Electro,
		Durability: burstGauges[i],
		Mult:       burstRows[i][lvl],
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, burstRadius)
	c.Core.QueueAttack(ai, ap, 0, 1)
	if !c.inRadiance() {
		return
	}
	switch i {
	case 0:
		c.Core.QueueAttack(c.stellarHit(burstAbil, burstB1Sc[lvl]), ap, 0, 1)
	case burstHits - 1:
		c.Core.QueueAttack(c.stellarHit(burstAbil, burstB5Sc[lvl]), ap, 0, 1)
	}
}

func (c *char) enhanced(f form) bool {
	return c.form == f && c.Core.F < c.windowUntil && c.inRadiance()
}

// the window's 0.1s check
func (c *char) enhanceTicker(src int) {
	c.Core.Tasks.Add(func() {
		c.syncEnhancement()
		if c.burstSrc != src || c.Core.F >= c.windowUntil {
			return
		}
		c.enhanceTicker(src)
	}, enhanceTick)
}

func (c *char) syncEnhancement() {
	on := c.enhanced(formGuardian)
	if on && !c.guardOn {
		// guardOn still false: her own bonus is not in this read
		c.guardATK = c.guardianATKBonus()
	}
	c.guardOn = on
	c.tryCombatRestore()
}

func (c *char) tryCombatRestore() {
	if c.restored || !c.enhanced(formCombat) {
		return
	}
	c.restored = true
	c.excitement = excitementCap
	c.Core.Log.NewEvent("danica cleaner enhancement fills will to cleanse", glog.LogCharacterEvent, c.Index())
}

func (c *char) guardianATKBonus() float64 {
	lvl := c.TalentLvlBurst()
	ratio, limit := burstAtkRatio[lvl], burstAtkCap[lvl]
	if c.Base.Cons >= 1 {
		ratio *= c1GuardianMul
		limit *= c1GuardianMul
	}
	return min(ratio*c.TotalAtk(), limit)
}

func (c *char) combatEnhancement() float64 {
	if !c.enhanced(formCombat) {
		return 0
	}
	dmg := burstOnfieldUp[c.TalentLvlBurst()]
	if c.Base.Cons >= 1 {
		dmg *= c1CombatMul
	}
	return dmg
}

func (c *char) enhancementInit() {
	for _, ch := range c.Core.Player.Chars() {
		m := make([]float64, attributes.EndStatType)
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(guardEnhanceKey, -1),
			AffectedStat: attributes.ATK,
			Amount: func() []float64 {
				if !c.guardOn {
					return nil
				}
				m[attributes.ATK] = c.guardATK
				return m
			},
		})
	}
}
