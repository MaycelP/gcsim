package albedo

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var skillFrames []int

const skillHitmark = 25

func init() {
	skillFrames = frames.InitAbilSlice(33) // E -> Q
	skillFrames[action.ActionAttack] = 32  // E -> N1
	skillFrames[action.ActionDash] = 29    // E -> D
	skillFrames[action.ActionJump] = 28    // E -> J
	skillFrames[action.ActionSwap] = 31    // E -> Swap
}

const (
	skillICDKey      = "albedo-skill-icd"
	particleICDKey   = "albedo-particle-icd"
	skillAbilInitial = "Abiogenesis: Solar Isotoma (Initial)"
	skillAbilTick    = "Abiogenesis: Solar Isotoma (Tick)"
)

func (c *char) Skill(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       skillAbilInitial,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   50,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	// hexerei C1: added before the Solar Isotoma's snapshot, so its Transient Blossoms
	// keep the +50% DEF after the 20s. The timing within the cast is an estimate.
	c.c1Hexerei()
	c.silverOnSkill()

	// TODO: damage frame
	c.bloomSnapshot = c.Snapshot(&ai)

	player := c.Core.Combat.Player()
	skillDir := player.Direction()
	// assuming tap e for hitbox offset
	skillPos := info.CalcOffsetPoint(c.Core.Combat.Player().Pos(), info.Point{Y: 3}, player.Direction())
	c.skillArea = combat.NewCircleHitOnTarget(skillPos, nil, 10)

	c.Core.QueueAttackWithSnap(ai, c.bloomSnapshot, combat.NewCircleHitOnTarget(skillPos, nil, 5), skillHitmark)

	// snapshot for ticks
	ai.Abil = skillAbilTick
	ai.ICDTag = attacks.ICDTagElementalArt
	ai.Mult = skillTick[c.TalentLvlSkill()]
	ai.UseDef = true
	c.skillAttackInfo = ai
	c.skillSnapshot = c.Snapshot(&c.skillAttackInfo)

	// create a construct
	// Construct is not fully formed until after the hit lands (exact timing unknown)
	c.Core.Tasks.Add(func() {
		c.Core.Constructs.New(c.newConstruct(1800, skillDir, skillPos), true)
		c.lastConstruct = c.Core.F
		c.skillActive = true
		// Reset ICD after construct is created
		c.DeleteStatus(skillICDKey)
		// hexerei: party DMG bonus after creating a Solar Isotoma
		c.solarBuff()
		// add C4 and C6 checks
		if c.Base.Cons >= 4 {
			c.Core.Tasks.Add(c.c4(c.Core.F), 18) // start checking in 0.3s
		}
		if c.Base.Cons >= 6 {
			c.Core.Tasks.Add(c.c6(c.Core.F), 18) // start checking in 0.3s
		}
	}, skillHitmark)

	c.SetCDWithDelay(action.ActionSkill, 240, 23)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillHitmark,
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 1*60, false)
	if c.Core.Rand.Float64() < 0.67 {
		c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Geo, c.ParticleDelay)
	}
}

func (c *char) skillHook() {
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		trg := args[0].(info.Target)
		atk := args[1].(*info.AttackEvent)
		dmg := args[2].(float64)
		if !c.skillActive && len(c.silvers) == 0 {
			return
		}
		if c.StatusIsActive(skillICDKey) {
			return
		}
		// Can't be triggered by itself when refreshing
		if atk.Info.Abil == skillAbilInitial {
			return
		}
		// Only the Hexerei C2 Fatal Blossoms are excluded; the burst's own hits still
		// trigger Transient Blossoms, although the game text says they do not.
		if atk.Info.Abil == c2HexBlossomAbil {
			return
		}
		if dmg == 0 {
			return
		}
		// Solar Isotoma, or a Silver Isotoma while there is no Solar one
		area, ok := c.blossomArea()
		if !ok {
			return
		}
		// don't proc if target hit is outside of the skill area
		if !trg.IsWithinArea(area) {
			return
		}

		// this ICD is most likely tied to the construct, so it's not hitlag extendable
		// shared with Silver Isotomas
		c.AddStatus(skillICDKey, 120, false) // proc every 2s

		c.Core.QueueAttackWithSnap(
			c.skillAttackInfo,
			c.skillSnapshot,
			combat.NewCircleHitOnTarget(trg, nil, 3.4),
			1,
			c.particleCB,
		)

		// c1: skill tick regen 1.2 energy
		// Solar Isotoma only: Silver Isotoma blossoms give no Energy
		if c.Base.Cons >= 1 && c.skillActive {
			c.AddEnergy("albedo-c1", 1.2)
			c.Core.Log.NewEvent("c1 restoring energy", glog.LogCharacterEvent, c.Index())
		}

		// c2: skill tick grant stacks, lasts 30s; each stack increase burst dmg by 30% of def, stack up to 4 times
		if c.Base.Cons >= 2 {
			if !c.StatusIsActive(c2key) {
				c.c2stacks = 0
			}
			c.AddStatus(c2key, 1800, true) // lasts 30 sec
			c.c2stacks++
			if c.c2stacks > 4 {
				c.c2stacks = 4
			}
			// hexerei C2: 4 stacks while off-field bloom on their own
			c.c2HexereiOffField()
		}
	}, "albedo-skill")
}
