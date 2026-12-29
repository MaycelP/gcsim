package albedo

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Hexerei constellation upgrades. The Silver Isotoma ones also need Secret Rite.
const (
	c1HexKey = "albedo-c1-hexerei"
	c1HexDur = 20 * 60

	c2HexBlossomAbil = "Opening of Phanerozoic (Fatal Blossom)"
	c2HexBlossoms    = 3
	// one Fatal Blossom every 0.13s, blooming 0.37s after it spawns; the first is
	// assumed to spawn one interval after the trigger
	c2HexBlossomSpawnGap = 0.13
	c2HexBlossomDelay    = 0.37
	// estimate: search radius around the active character
	c2HexSearchRadius = 10

	c4HexKey     = "albedo-c4-silver-jump"
	c4HexModKey  = "albedo-c4-silver-jump-dmg"
	c4HexDur     = 3 * 60
	c4HexRemoval = 6 // 0.1s
	// jump boost range: 10m from the Silver Isotoma
	c4HexJumpDist = 10

	c6HexKey = "albedo-c6-hexerei"
	c6HexDur = 20 * 60
)

// C1 (upgraded): Additionally, the use of Albedo's Elemental Skill Abiogenesis:
// Solar Isotoma also increases his DEF by 50% for the next 20s.
func (c *char) c1Hexerei() {
	if c.Base.Cons < 1 || !c.IsHexerei {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.DEFP] = 0.5
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(c1HexKey, c1HexDur),
		AffectedStat: attributes.DEFP,
		Amount: func() []float64 {
			return m
		},
	})
}

// C2 (upgraded): Additionally, when Albedo is not on the field and when the
// stack count of Fatal Reckoning reaches 4, all stacks of Fatal Reckoning are
// consumed. This generates 3 Fatal Blossoms near your active character, which
// will violently bloom to deal AoE Geo DMG equal to 300% of Albedo's DEF, DMG
// that will be considered Elemental Burst DMG. Where the Passive Talent
// Homuncular Nature has also been unlocked, the Elemental Mastery of nearby
// party members will also increase by 125 for 10s.
func (c *char) c2HexereiInit() {
	if c.Base.Cons < 2 || !c.IsHexerei {
		return
	}
	// 4 stacks gained on-field bloom as soon as Albedo leaves the field
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev, ok := args[0].(int)
		if !ok || prev != c.Index() {
			return
		}
		c.c2HexereiOffField()
	}, "albedo-c2-hexerei-swap")
}

func (c *char) c2HexereiOffField() {
	if c.Base.Cons < 2 || !c.IsHexerei {
		return
	}
	if c.Core.Player.Active() == c.Index() {
		return
	}
	if !c.StatusIsActive(c2key) || c.c2stacks < 4 {
		return
	}
	c.c2stacks = 0
	c.Core.Log.NewEvent("c2 hexerei: fatal reckoning consumed off-field", glog.LogCharacterEvent, c.Index())

	c.a4()

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       c2HexBlossomAbil,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   30,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       3,
		UseDef:     true,
	}
	player := c.Core.Combat.Player()
	enemies := c.Core.Combat.RandomEnemiesWithinArea(
		combat.NewCircleHitOnTarget(player, nil, c2HexSearchRadius), nil, c2HexBlossoms)
	for i := range c2HexBlossoms {
		var center info.Point
		if i < len(enemies) {
			center = enemies[i].Pos()
		} else {
			center = info.CalcRandomPointFromCenter(player.Pos(), 0.5, 3, c.Core.Rand)
		}
		delay := c2HexBlossomLanding(i)
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(center, nil, 3), delay, delay)
	}
}

// C4 (upgraded): Additionally, when a nearby active party member jumps near a
// Silver Isotoma, the Silver Isotoma will be destroyed while greatly
// increasing the height of that jump, and for the next 3s, said character will
// deal 30% more Plunging Attack ground impact DMG. This effect is removed 0.1s
// after Plunging Attack ground impact DMG is dealt.
func (c *char) c4HexereiInit() {
	if c.Base.Cons < 4 || !c.IsHexerei {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.3
	for _, char := range c.Core.Player.Chars() {
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase(c4HexModKey, -1),
			Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
				if !char.StatusIsActive(c4HexKey) {
					return nil
				}
				if !isPlungeImpact(atk) {
					return nil
				}
				return m
			},
		})
	}

	c.Core.Events.Subscribe(event.OnActionExec, func(args ...any) {
		a, ok := args[1].(action.Action)
		if !ok || a != action.ActionJump {
			return
		}
		player := c.Core.Combat.Player()
		var near *silverIsotoma
		for _, s := range c.liveSilvers() {
			if player.Pos().Distance(s.pos) <= c4HexJumpDist {
				near = s
				break
			}
		}
		if near == nil {
			return
		}
		c.destroySilver(near)
		active := c.Core.Player.ActiveChar()
		active.AddStatus(c4HexKey, c4HexDur, true)
		c.Core.Log.NewEvent("c4 hexerei: silver isotoma jump", glog.LogCharacterEvent, active.Index())
	}, "albedo-c4-hexerei-jump")

	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok || !isPlungeImpact(atk) {
			return
		}
		char := c.Core.Player.ByIndex(atk.Info.ActorIndex)
		if !char.StatusIsActive(c4HexKey) {
			return
		}
		expiry := char.StatusExpiry(c4HexKey)
		char.QueueCharTask(func() {
			// only remove the buff this plunge used
			if char.StatusExpiry(c4HexKey) == expiry {
				char.DeleteStatus(c4HexKey)
			}
		}, c4HexRemoval)
	}, fmt.Sprintf("albedo-c4-hexerei-plunge-%v", c.Index()))
}

// isPlungeImpact reports whether the attack is a plunge's ground impact; the
// collision hit on the way down applies no element gauge.
func isPlungeImpact(atk *info.AttackEvent) bool {
	return atk.Info.AttackTag == attacks.AttackTagPlunge && atk.Info.Durability > 0
}

// C6 (upgraded): Additionally, use of the Elemental Burst Rite of Progeniture:
// Tectonic Tide destroys all Silver Isotomas present on the field, and
// whenever a Silver Isotoma is destroyed this way the current instance of
// Elemental Burst will also be considered as having cleared 4 Fatal Reckoning
// stacks from the Constellation Opening of Phanerozoic. This increases the DMG
// dealt by Fatal Blossom by 250% of Albedo's DEF for the next 20s.
// Returns true if at least one Silver Isotoma was destroyed.
func (c *char) c6HexereiOnBurst() bool {
	if c.Base.Cons < 6 || !c.IsHexerei {
		return false
	}
	if c.destroyAllSilvers() == 0 {
		return false
	}
	c.AddStatus(c6HexKey, c6HexDur, true)
	c.Core.Log.NewEvent("c6 hexerei: silver isotomas destroyed by burst", glog.LogCharacterEvent, c.Index())
	return true
}

// The bonus applies to every Fatal Blossom while it lasts (Hexerei C2's too),
// not to Tectonic Tide's initial hit.
func (c *char) c6HexereiInit() {
	if c.Base.Cons < 6 || !c.IsHexerei {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != c.Index() {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagElementalBurst {
			return
		}
		if atk.Info.Abil != burstAbilBlossom && atk.Info.Abil != c2HexBlossomAbil {
			return
		}
		if !c.StatusIsActive(c6HexKey) {
			return
		}
		amt := 2.5 * c.TotalDef(false)
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("albedo c6 hexerei adding flat dmg", glog.LogPreDamageMod, c.Index()).
				Write("before", atk.Info.FlatDmg).
				Write("addition", amt)
		}
		atk.Info.FlatDmg += amt
	}, "albedo-c6-hexerei")
}

// c2HexBlossomLanding is the delay from the trigger to the i-th (0-based) C2 Fatal Blossom hit.
func c2HexBlossomLanding(i int) int {
	return int(math.Round((float64(i+1)*c2HexBlossomSpawnGap + c2HexBlossomDelay) * 60))
}
