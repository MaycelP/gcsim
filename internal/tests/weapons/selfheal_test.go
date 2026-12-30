package weapons

import (
	"math"
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/sucrose"
	_ "github.com/genshinsim/gcsim/internal/weapons/bow/recurve"
	_ "github.com/genshinsim/gcsim/internal/weapons/catalyst/otherworldly"
	_ "github.com/genshinsim/gcsim/internal/weapons/claymore/whiteiron"
	_ "github.com/genshinsim/gcsim/internal/weapons/sword/travelershandysword"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

// Both passives heal the character holding the weapon, in any party slot.
func TestWeaponSelfHealTargetsWielder(t *testing.T) {
	tests := []struct {
		name    string
		weapon  keys.Weapon
		onKill  bool
		percent float64 // at refine 5
	}{
		{"otherworldly story", keys.OtherworldlyStory, false, 0.02},
		{"travelers handy sword", keys.TravelersHandySword, false, 0.02},
		{"recurve bow", keys.RecurveBow, true, 0.16},
		{"white iron greatsword", keys.WhiteIronGreatsword, true, 0.16},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, err := core.New(core.Opt{Seed: time.Now().Unix(), Debug: true})
			if err != nil {
				t.Fatalf("error creating core: %v", err)
			}
			c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
			trg := enemy.New(c, info.EnemyProfile{
				Level:  100,
				Resist: make(map[attributes.Element]float64),
				Pos:    info.Coord{X: 0, Y: 0, R: 1},
			})
			c.Combat.AddEnemy(trg)

			// slot 0: someone else, with a different max hp
			if _, err := c.AddChar(testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)); err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			// slot 1: the wielder
			prof := testhelper.DefaultProfile(keys.Sucrose, tc.weapon)
			prof.Weapon.Refine = 5
			prof.Weapon.Level = 90
			prof.Weapon.MaxLevel = 90
			wielder, err := c.AddChar(prof)
			if err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			if wielder != 1 {
				t.Fatalf("expecting wielder in slot 1, got %v", wielder)
			}
			c.Player.SetActive(wielder)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			if c.Player.ByIndex(0).MaxHP() == c.Player.ByIndex(wielder).MaxHP() {
				t.Fatalf("test needs two characters with different max hp")
			}

			type healed struct {
				caller, target, receiver int
				amount                   float64
			}
			var heals []healed
			c.Events.Subscribe(event.OnHeal, func(args ...any) {
				hi := args[0].(*info.HealInfo)
				heals = append(heals, healed{
					caller:   hi.Caller,
					target:   hi.Target,
					receiver: args[1].(int),
					amount:   args[4].(float64),
				})
			}, "test-weapon-self-heal")

			if tc.onKill {
				c.Events.Emit(event.OnTargetDied, trg, &info.AttackEvent{
					Info: info.AttackInfo{ActorIndex: wielder},
				})
			} else {
				c.QueueParticle("test", 1, attributes.NoElement, 0)
			}

			if len(heals) != 1 {
				t.Fatalf("expecting exactly 1 heal, got %v", len(heals))
			}
			h := heals[0]
			if h.receiver != wielder || h.target != wielder {
				t.Errorf("expecting the wielder (slot %v) to be healed, got slot %v (heal target %v)", wielder, h.receiver, h.target)
			}
			if h.caller != wielder {
				t.Errorf("expecting the wielder (slot %v) to be the healer, got slot %v", wielder, h.caller)
			}
			want := tc.percent * c.Player.ByIndex(wielder).MaxHP()
			if math.Abs(h.amount-want) > 1e-6 {
				t.Errorf("expecting a heal of %v (%v of the wielder's max hp), got %v", want, tc.percent, h.amount)
			}
		})
	}
}
