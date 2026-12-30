package breezebornerefrain

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// stand-ins for a second and third party member
const (
	secondCharKey = keys.Fischl
	thirdCharKey  = keys.Collei
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
	core.RegisterCharFunc(secondCharKey, testhelper.NewChar)
	core.RegisterCharFunc(thirdCharKey, testhelper.NewChar)
}

// A holder with "Thus Lied the Viper" must grant the boost even while the other
// holder does not have it.
func TestOneOfTwoHoldersGrantsBoost(t *testing.T) {
	for _, tc := range []struct {
		name    string
		trigger int // party slot of the holder who gains "Thus Lied the Viper"
		want    float64
	}{
		{name: "first holder (R5) active", trigger: 0, want: 0.48},
		{name: "second holder (R1) active", trigger: 1, want: 0.24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := core.New(core.Opt{
				Seed:  1,
				Debug: true,
			})
			c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
			trg := enemy.New(c, info.EnemyProfile{
				Level:  100,
				Resist: make(map[attributes.Element]float64),
				Pos:    info.Coord{X: 0, Y: 0, R: 1},
			})
			c.Combat.AddEnemy(trg)

			first := testhelper.DefaultProfile(testhelper.TestCharKey, keys.BreezeborneRefrain)
			first.Weapon.Refine = 5
			second := testhelper.DefaultProfile(secondCharKey, keys.BreezeborneRefrain)
			second.Weapon.Refine = 1
			third := testhelper.DefaultProfile(thirdCharKey, testhelper.TestWeaponKey)
			for _, p := range []info.CharacterProfile{first, second, third} {
				if _, err := c.AddChar(p); err != nil {
					t.Fatalf("error adding char: %v", err)
				}
			}
			c.Player.SetActive(0)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}

			stellar := info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct}
			for _, ch := range c.Player.Chars() {
				if got := ch.ReactBonus(stellar); got != 0 {
					t.Errorf("boost on party slot %v before any stacks: got %v, want 0", ch.Index(), got)
				}
			}

			// three Elemental Skill hits by one holder, spaced beyond the 0.03s limit
			for range 3 {
				c.Events.Emit(event.OnEnemyHit, trg, &info.AttackEvent{
					Info: info.AttackInfo{
						ActorIndex: tc.trigger,
						AttackTag:  attacks.AttackTagElementalArt,
					},
				})
				for range 3 {
					c.F++
					c.Tick()
				}
			}
			if !c.Player.ByIndex(tc.trigger).StatusIsActive(statusKey) {
				t.Fatalf("holder in party slot %v did not gain %v", tc.trigger, statusKey)
			}
			if c.Player.ByIndex(1 - tc.trigger).StatusIsActive(statusKey) {
				t.Fatalf("holder in party slot %v gained %v without hitting", 1-tc.trigger, statusKey)
			}

			for _, ch := range c.Player.Chars() {
				if got := ch.ReactBonus(stellar); math.Abs(got-tc.want) > 1e-9 {
					t.Errorf("boost on party slot %v: got %v, want %v", ch.Index(), got, tc.want)
				}
			}
		})
	}
}
