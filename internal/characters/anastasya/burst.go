package anastasya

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

var (
	burstLoveFrames  []int
	burstHonorFrames []int
)

const (
	tnwAbil       = "To the New World"
	evernightAbil = "The Evernight Yields to Dawn"
	tnwBonusKey   = "anastasya-to-the-new-world"

	// To the New World
	burstLoveHitmark = 102
	// The Evernight Yields to Dawn
	burstHonorHitmark = 110
)

func init() {
	// bursts
	burstLoveFrames = frames.InitAbilSlice(119)
	burstHonorFrames = frames.InitAbilSlice(114)
}

func (c *char) tnwLive() bool { return c.Core.F < c.tnwUntil }

// Elemental Burst, by Blessing. Love, To the New World: AoE Cryo DMG; pauses the Crown's timer,
// buffs party Stellar Glimmer DMG, adds a Crown instance and Seals her when she leaves the field.
// Honor, The Evernight Yields to Dawn: Stellar-Conduct (or Swirl) DMG; pauses the Blessing's
// timer and Seals up to 3 other members (seal.go).
func (c *char) Burst(p map[string]int) (action.Info, error) {
	lvl := c.TalentLvlBurst()
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 8)

	f := burstLoveFrames
	if c.blessing() == blessHonor {
		f = burstHonorFrames
		c.Core.Tasks.Add(func() {
			ai := c.glimmerInfo(evernightAbil, burstHonorSSC, burstHonorSSw, lvl)
			c.c2HonorMult(&ai)
			c.Core.QueueAttack(ai, ap, 0, 1)
		}, burstHonorHitmark)
		c.startEvernight()
	} else {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       tnwAbil,
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       burstLove[lvl],
		}
		c.Core.QueueAttack(ai, ap, burstLoveHitmark, burstLoveHitmark)
		c.startTNW()
	}

	c.ConsumeEnergy(4)
	c.SetCD(action.ActionBurst, int(burstCD*60))

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.InvalidAction],
		State:           action.BurstState,
	}, nil
}

// startTNW pauses the Crown's timer for the Burst's duration. Casting it again while it is active
// restarts the duration; a Seal from the earlier cast is kept.
func (c *char) startTNW() {
	if c.crownActive && !c.tnwLive() {
		c.crownRemain = c.crownRemainNow()
	}
	c.tnwUntil = c.Core.F + int(burstLoveDur*60)
	c.mercyUntil = c.tnwUntil
	until := c.tnwUntil
	c.Core.Tasks.Add(func() {
		if c.tnwUntil != until {
			return
		}
		c.crownFrom = c.Core.F // the Crown's timer runs again
	}, until-c.Core.F)
	c.Core.Log.NewEvent("anastasya to the new world", glog.LogCharacterEvent, c.Index()).
		Write("until", until)
}

// tnwInit: party Stellar Glimmer DMG is increased during To the New World.
func (c *char) tnwInit() {
	for _, char := range c.Core.Player.Chars() {
		char.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(tnwBonusKey, -1),
			Amount: func(ai info.AttackInfo) float64 {
				if !c.tnwLive() || !ai.AttackTag.IsStellar() {
					return 0
				}
				return burstLoveBonus[c.TalentLvlBurst()]
			},
		})
	}
}

// startEvernight pauses the Blessing of Honor's timer and Seals the other party members.
func (c *char) startEvernight() {
	c.honorRemain = c.honorRemainNow()
	c.evernightOn = true
	c.sealOthers()
	c.Core.Log.NewEvent("anastasya the evernight yields to dawn", glog.LogCharacterEvent, c.Index())
}
