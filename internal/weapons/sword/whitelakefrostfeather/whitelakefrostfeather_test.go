package whitelakefrostfeather

import (
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// The 3-stack CRIT DMG bonus applies only to the wielder's own contribution to a
// Stellar Swirl.
func TestStellarReactionCritDMGOnlyForWielder(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	wielderProf := testhelper.DefaultProfile(testhelper.TestCharKey, keys.WhitelakeFrostfeather)
	wielderProf.Weapon.Refine = 5
	wielder, err := c.AddChar(wielderProf)
	if err != nil {
		t.Fatalf("error adding wielder: %v", err)
	}
	other, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding second char: %v", err)
	}
	c.Player.SetActive(wielder)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}

	c.Player.ByIndex(wielder).AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(stellarBuffKey, 600),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			return nil
		},
	})

	contrib := func(idx int) float64 {
		snap := info.Snapshot{}
		snap.Stats[attributes.CD] = 0.5
		ae := info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				AttackTag:  attacks.AttackTagReactionStellarSwirl,
			},
			Snapshot: snap,
		}
		c.Events.Emit(event.OnSpecialReactionContrib, trg, &ae)
		return ae.Snapshot.Stats[attributes.CD]
	}

	if got, want := contrib(wielder), 0.5+1.1; math.Abs(got-want) > 1e-9 {
		t.Errorf("wielder contribution CD: got %v, want %v", got, want)
	}
	if got, want := contrib(other), 0.5; math.Abs(got-want) > 1e-9 {
		t.Errorf("non-wielder contribution CD: got %v, want %v (bonus must apply to the wielder only)", got, want)
	}
}

// The Energy is part of the 3-stack effect: below 3 stacks nothing is restored and the
// 3.5s cooldown is not started.
func TestEnergyRefundOnlyAtThreeStacks(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.WhitelakeFrostfeather)
	prof.Weapon.Refine = 5
	wielder, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding wielder: %v", err)
	}
	c.Player.SetActive(wielder)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}

	refunds := 0
	refunded := 0.0
	c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		if src, ok := args[3].(string); ok && src == "whitelake-frostfeather-energy" {
			refunds++
			refunded += args[2].(float64)
		}
	}, "test-whitelake-energy")

	advance := func(frames int) {
		for range frames {
			c.F++
			c.Tick()
		}
	}
	skillHit := func() {
		ae := info.AttackEvent{Info: info.AttackInfo{
			ActorIndex: wielder,
			AttackTag:  attacks.AttackTagElementalArt,
		}}
		c.Events.Emit(event.OnEnemyHit, trg, &ae)
		advance(10) // past the 0.1s stack cooldown
	}
	stellarReaction := func() {
		ae := info.AttackEvent{Info: info.AttackInfo{ActorIndex: wielder}}
		c.Events.Emit(event.OnStellarConduct, trg, &ae)
	}
	stellarDamage := func() {
		ae := info.AttackEvent{Info: info.AttackInfo{
			ActorIndex: wielder,
			AttackTag:  attacks.AttackTagReactionStellarSwirl,
		}}
		c.Events.Emit(event.OnEnemyDamage, trg, &ae, 100.0, false)
	}

	// 0 stacks
	stellarReaction()
	stellarDamage()
	if refunds != 0 {
		t.Errorf("0 stacks: got %v energy refunds (%v energy), want 0", refunds, refunded)
	}

	// 2 stacks
	skillHit()
	skillHit()
	stellarReaction()
	stellarDamage()
	if refunds != 0 {
		t.Errorf("2 stacks: got %v energy refunds (%v energy), want 0", refunds, refunded)
	}

	// 3 stacks: the refund happens, once per 3.5s, 6 Energy at R5
	skillHit()
	if !c.Player.ByIndex(wielder).StatModIsActive(stellarBuffKey) {
		t.Fatalf("3 skill hits did not give the 3-stack effect")
	}
	stellarReaction()
	stellarDamage()
	if refunds != 1 || math.Abs(refunded-6) > 1e-9 {
		t.Errorf("3 stacks: got %v energy refunds (%v energy), want 1 refund of 6", refunds, refunded)
	}
}
