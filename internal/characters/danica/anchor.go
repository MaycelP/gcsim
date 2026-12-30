package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Scouring Anchor: one AoE Electro hit, then the Storm Anchor follows the active character for 25s.
// While she is off field, the active character's Electro or Cryo hits trigger its coordinated hit
// (once every 1.5s) and give +50 Will to Cleanse (once every 0.1s).

const (
	coordAbil = "Storm Anchor Coordinated Attack"

	coordICDKey  = "danica-coordinated-icd"
	coordICD     = 90
	coordDelay   = 6 // the hit lands 0.1s after the trigger
	coordRadius  = 4
	exciteICDKey = "danica-excitement-icd"
	exciteICD    = 6

	exciteOffField = 50.0

	// A1's aura: 10m around the active character
	anchorRadius = 10.0
)

func (c *char) anchorLive() bool {
	return c.anchorSrc >= 0 && c.Core.F < c.anchorExpiry
}

// A new Anchor also clears Will to Protect's 16s cooldown.
func (c *char) summonAnchor() {
	if c.anchorLive() {
		c.Core.Log.NewEvent("danica skill with the anchor out: no refresh", glog.LogCharacterEvent, c.Index()).
			Write("expiry", c.anchorExpiry)
		return
	}
	c.DeleteStatus(entryCDKey)
	c.newAnchor()
}

func (c *char) newAnchor() {
	c.anchorSrc = c.Core.F
	c.anchorExpiry = c.Core.F + int(skillAnchorDur*60)
	c.excitement = 0
	c.scheduleAnchorEnd()
	c.resetChorus()
	c.Core.Log.NewEvent("danica anchor summoned", glog.LogCharacterEvent, c.Index()).
		Write("expiry", c.anchorExpiry)
}

// Will to Protect "resets the duration of the Storm Anchor"; with none out (C2) it makes one.
func (c *char) refreshAnchor() {
	if !c.anchorLive() {
		c.newAnchor()
		return
	}
	c.anchorSrc = c.Core.F
	c.anchorExpiry = c.Core.F + int(skillAnchorDur*60)
	c.scheduleAnchorEnd()
	c.resetChorus()
	c.Core.Log.NewEvent("danica anchor reset", glog.LogCharacterEvent, c.Index()).
		Write("expiry", c.anchorExpiry)
}

func (c *char) scheduleAnchorEnd() {
	src, expiry := c.anchorSrc, c.anchorExpiry
	c.Core.Tasks.Add(func() {
		if c.anchorSrc == src && c.anchorExpiry == expiry {
			c.endAnchor("expired")
		}
	}, expiry-c.Core.F)
}

func (c *char) endAnchor(reason string) {
	c.anchorSrc = -1
	c.exitForm(reason)
	c.excitement = 0
	c.Core.Log.NewEvent("danica anchor ends", glog.LogCharacterEvent, c.Index()).Write("reason", reason)
}

// A direct Stellar-Conduct hit counts; transformative reaction damage does not.
func (c *char) isActiveAttack(ai *info.AttackInfo) bool {
	if ai.ActorIndex != c.Core.Player.Active() || ai.ActorIndex == c.Index() {
		return false
	}
	if ai.Element != attributes.Electro && ai.Element != attributes.Cryo {
		return false
	}
	if ai.AttackTag.IsDirect() {
		return true
	}
	return !ai.AttackTag.IsReaction()
}

func (c *char) activeHitsInit() {
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		t, ok := args[0].(info.Target)
		if !ok || t.Type() != info.TargettableEnemy {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if !c.anchorLive() || c.Core.Player.Active() == c.Index() || !c.isActiveAttack(&atk.Info) {
			return
		}
		c.coordinatedHit(t)
		c.excitementFromActive()
	}, "danica-active-hits")
}

func (c *char) coordinatedHit(t info.Target) {
	if c.StatusIsActive(coordICDKey) {
		return
	}
	c.AddStatus(coordICDKey, coordICD, false)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       coordAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillCoord[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(t, nil, coordRadius), coordDelay, coordDelay)
}

func (c *char) excitementFromActive() {
	if c.form == formCombat || c.StatusIsActive(exciteICDKey) {
		return
	}
	c.AddStatus(exciteICDKey, exciteICD, false)
	c.addExcitement(exciteOffField, "active character")
}

func (c *char) anchorArea() info.AttackPattern {
	return combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, anchorRadius)
}
