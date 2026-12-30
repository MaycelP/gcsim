package characters

import (
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/dahlia"
	_ "github.com/genshinsim/gcsim/internal/characters/noelle"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// dahliaTestCore sets up Dahlia (C6) and one other character. The enemy is
// placed out of reach so no hit adds hitlag to the measured animations.
// With burst set, Dahlia uses Radiant Psalter and swaps to the other character,
// who then has the Favonian Favor ATK SPD buff (A4 + C6).
func dahliaTestCore(t *testing.T, other keys.Char, burst bool) *core.Core {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 100, Y: 100, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Dahlia, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	if _, err := c.AddChar(prof); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(other, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)

	if burst {
		c.Player.ByIndex(0).AddEnergy("test", 1000)
		dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
	}
	dahliaExecWhenReady(t, c, action.ActionSwap, other)
	for range 100 {
		if c.Player.Active() == 1 {
			return c
		}
		advanceCoreFrame(c)
	}
	t.Fatalf("swap to %v never happened", other)
	return c
}

// dahliaExecWhenReady advances the core until the action can be used, uses it
// and returns the frame it was used on.
func dahliaExecWhenReady(t *testing.T, c *core.Core, a action.Action, k keys.Char) int {
	t.Helper()
	p := make(map[string]int)
	for range 1000 {
		if c.Player.ReadyCheck(a, k, p) == nil {
			if err := c.Player.Exec(a, k, p); err != nil {
				t.Fatalf("error executing %v: %v", a, err)
			}
			return c.F
		}
		advanceCoreFrame(c)
	}
	t.Fatalf("%v never became ready", a)
	return 0
}

// The Favonian Favor ATK SPD applies to every Normal Attack, including the first
// of a string.
func TestDahliaFavonianFavorSpeedsUpFirstNormalAttack(t *testing.T) {
	durationN1 := func(burst bool) int {
		c := dahliaTestCore(t, keys.Bennett, burst)
		start := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Bennett)
		end := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Bennett)
		return end - start
	}
	without := durationN1(false)
	with := durationN1(true)
	if with >= without {
		t.Errorf("expected Favonian Favor to shorten N1 -> N2 (%v frames without it), got %v frames", without, with)
	}
}

// Dahlia's ATK SPD buff is not applied to Charged Attacks, also when the
// Charged Attack follows a Normal Attack.
func TestDahliaFavonianFavorSkipsChargedAttackAfterNormal(t *testing.T) {
	durationCA := func(burst bool) int {
		c := dahliaTestCore(t, keys.Noelle, burst)
		dahliaExecWhenReady(t, c, action.ActionAttack, keys.Noelle)
		start := dahliaExecWhenReady(t, c, action.ActionCharge, keys.Noelle)
		end := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Noelle)
		return end - start
	}
	without := durationCA(false)
	with := durationCA(true)
	if with != without {
		t.Errorf("expected N1 -> CA -> N1 to take %v frames with Favonian Favor as without it, got %v", without, with)
	}
}

// dahliaCore sets up Dahlia (active) at the given level (also his max level)
// and constellation, plus any other characters, with one enemy at the given
// distance from the player.
func dahliaCore(t *testing.T, lvl, cons int, enemyDist float64, others ...keys.Char) (*core.Core, *enemy.Enemy) {
	t.Helper()
	return dahliaCoreWithHitlag(t, false, lvl, cons, enemyDist, others...)
}

// dahliaCoreWithHitlag is dahliaCore with hitlag switched on or off.
func dahliaCoreWithHitlag(t *testing.T, hitlag bool, lvl, cons int, enemyDist float64, others ...keys.Char) (*core.Core, *enemy.Enemy) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:         time.Now().Unix(),
		Debug:        true,
		EnableHitlag: hitlag,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: enemyDist, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Dahlia, testhelper.TestWeaponKey)
	prof.Base.Level = lvl
	prof.Base.MaxLevel = lvl
	prof.Base.Cons = cons
	if _, err := c.AddChar(prof); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	for _, k := range others {
		if _, err := c.AddChar(testhelper.DefaultProfile(k, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)
	return c, trg
}

// The two Charged Attack strikes are Charged Attack hits.
func TestDahliaChargedAttackIsNotANormalAttack(t *testing.T) {
	c, _ := dahliaCore(t, 90, 0, 0)
	var tags []attacks.AttackTag
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		tags = append(tags, ae.Info.AttackTag)
	}, "test-dahlia-ca-tag")

	dahliaExecWhenReady(t, c, action.ActionCharge, keys.Dahlia)
	for range 60 {
		advanceCoreFrame(c)
	}

	if len(tags) != 2 {
		t.Fatalf("expected the Charged Attack to hit 2 times, got %v", len(tags))
	}
	for i, tag := range tags {
		if tag != attacks.AttackTagExtra {
			t.Errorf("expected Charged Attack hit %v to have the charged attack tag (%v), got %v", i+1, attacks.AttackTagExtra, tag)
		}
	}
}

// dahliaSwapTo swaps to the character at the given index and waits for the swap.
func dahliaSwapTo(t *testing.T, c *core.Core, k keys.Char, idx int) {
	t.Helper()
	dahliaExecWhenReady(t, c, action.ActionSwap, k)
	for range 100 {
		if c.Player.Active() == idx {
			return
		}
		advanceCoreFrame(c)
	}
	t.Fatalf("swap to %v never happened", k)
}

// Radiant Psalter can be used before the 4th Ascension.
func TestDahliaBurstBelowAscension4(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Radiant Psalter panicked for a level 60/60 Dahlia: %v", r)
		}
	}()
	c, _ := dahliaCore(t, 60, 0, 100)
	c.Player.ByIndex(0).AddEnergy("test", 1000)
	dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
	for range 120 {
		advanceCoreFrame(c)
	}
	if !c.Player.ByIndex(0).StatusIsActive("dahlia-favonian-favor") {
		t.Errorf("expected Favonian Favor to be active after the Burst")
	}
}

// C6 ATK SPD does not depend on the 4th Ascension passive.
func TestDahliaC6AttackSpeedBelowAscension4(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Radiant Psalter panicked for a level 60/60 Dahlia: %v", r)
		}
	}()
	durationN1 := func(burst bool) int {
		c, _ := dahliaCore(t, 60, 6, 100, keys.Bennett)
		if burst {
			c.Player.ByIndex(0).AddEnergy("test", 1000)
			dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
		}
		dahliaSwapTo(t, c, keys.Bennett, 1)
		start := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Bennett)
		end := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Bennett)
		return end - start
	}
	without := durationN1(false)
	with := durationN1(true)
	if with >= without {
		t.Errorf("expected C6 Favonian Favor to shorten N1 -> N2 (%v frames without it), got %v frames", without, with)
	}
}

// A4: Dahlia gets the ATK SPD when he uses the Burst, without swapping.
func TestDahliaFavonianFavorSpeedsUpDahliaHimself(t *testing.T) {
	durationN1 := func(burst bool) int {
		c, _ := dahliaCore(t, 90, 0, 100)
		if burst {
			c.Player.ByIndex(0).AddEnergy("test", 1000)
			dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
		}
		start := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Dahlia)
		end := dahliaExecWhenReady(t, c, action.ActionAttack, keys.Dahlia)
		return end - start
	}
	without := durationN1(false)
	with := durationN1(true)
	if with >= without {
		t.Errorf("expected Favonian Favor to shorten Dahlia's own N1 -> N2 (%v frames without it), got %v frames", without, with)
	}
}

// C4 makes Favonian Favor last as long as the Burst CD, and hitlag extends it
// past the recast. Its end must not remove the recast's shield.
func TestDahliaRecastShieldOutlivesPreviousFavonianFavor(t *testing.T) {
	c, _ := dahliaCoreWithHitlag(t, true, 90, 4, 0)
	dahlia := c.Player.ByIndex(0)
	p := make(map[string]int)

	dahlia.AddEnergy("test", 1000)
	dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
	for range 20 {
		advanceCoreFrame(c)
	}
	dahlia.AddEnergy("test", 1000)

	// Normal Attacks until the Burst is ready again: every hit adds hitlag
	recast := -1
	for range 3000 {
		if c.Player.ReadyCheck(action.ActionBurst, keys.Dahlia, p) == nil {
			if err := c.Player.Exec(action.ActionBurst, keys.Dahlia, p); err != nil {
				t.Fatalf("error executing burst: %v", err)
			}
			recast = c.F
			break
		}
		if c.Player.ReadyCheck(action.ActionAttack, keys.Dahlia, p) == nil {
			if err := c.Player.Exec(action.ActionAttack, keys.Dahlia, p); err != nil {
				t.Fatalf("error executing attack: %v", err)
			}
		}
		advanceCoreFrame(c)
	}
	if recast == -1 {
		t.Fatalf("the Burst never became ready again")
	}

	// the recast summons its shield 31 frames after the cast
	for range 35 {
		advanceCoreFrame(c)
	}
	if c.Player.Shields.Get(shield.DahliaBurst) == nil {
		t.Fatalf("expected the Burst recast at frame %v to summon a shield", recast)
	}
	// nothing damages the shield, so it stays for the new Favonian Favor (15s)
	for range 600 {
		advanceCoreFrame(c)
		if c.Player.Shields.Get(shield.DahliaBurst) == nil {
			t.Fatalf("the shield from the Burst recast at frame %v was removed at frame %v, %v frames into a 900 frame Favonian Favor", recast, c.F, c.F-recast-31)
		}
	}
}

// C6: a hit the character survives does not use up the revive.
func TestDahliaC6ReviveNotSpentByNonLethalHit(t *testing.T) {
	c, _ := dahliaCore(t, 90, 6, 100)
	dahlia := c.Player.ByIndex(0)
	dahlia.AddEnergy("test", 1000)
	dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
	for range 40 {
		advanceCoreFrame(c)
	}
	if !dahlia.StatusIsActive("dahlia-favonian-favor") {
		t.Fatalf("expected Favonian Favor to be active after the Burst")
	}

	// a hit Dahlia survives
	c.Player.Drain(info.DrainInfo{
		ActorIndex: 0,
		Abil:       "test hit",
		Amount:     0.3 * dahlia.MaxHP(),
		External:   true,
	})
	if r := dahlia.CurrentHPRatio(); r <= 0.5 || r >= 1 {
		t.Fatalf("expected Dahlia to be at about 70%% HP after the first hit, got HP ratio %v", r)
	}
	for range 10 {
		advanceCoreFrame(c)
	}

	// a lethal hit
	c.Player.Drain(info.DrainInfo{
		ActorIndex: 0,
		Abil:       "test hit",
		Amount:     2 * dahlia.MaxHP(),
		External:   true,
	})
	if r := dahlia.CurrentHPRatio(); r != 1 {
		t.Errorf("expected C6 to revive Dahlia at 100%% HP after the lethal hit, got HP ratio %v", r)
	}
}

// One broken shield costs one Benison stack, also when another stack is gained
// before the new shield appears.
func TestDahliaOneBenisonStackPerBrokenShield(t *testing.T) {
	c, trg := dahliaCore(t, 90, 0, 100)
	dahlia := c.Player.ByIndex(0)
	dahlia.AddEnergy("test", 1000)
	dahliaExecWhenReady(t, c, action.ActionBurst, keys.Dahlia)
	for range 40 {
		advanceCoreFrame(c)
	}
	if c.Player.Shields.Get(shield.DahliaBurst) == nil {
		t.Fatalf("expected the Burst to summon a shield")
	}

	// a Normal Attack hit of the active character on the enemy
	normalHit := func() {
		c.Events.Emit(event.OnEnemyHit, trg, &info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: 0,
				Abil:       "test normal",
				AttackTag:  attacks.AttackTagNormal,
			},
		})
		for range 4 {
			advanceCoreFrame(c)
		}
	}
	breakShield := func() {
		c.Player.Shields.OnDamage(0, 0, 1e9, attributes.Physical)
		if c.Player.Shields.Get(shield.DahliaBurst) != nil {
			t.Fatalf("expected the shield to break")
		}
	}

	// 4 hits: first Benison stack; 3 more hits: one short of the second stack
	for range 7 {
		normalHit()
	}
	// the shield breaks (stack 1 will summon a new one after a short delay),
	// and the second stack is gained before the new shield has appeared
	breakShield()
	normalHit()
	for range 40 {
		advanceCoreFrame(c)
	}
	if c.Player.Shields.Get(shield.DahliaBurst) == nil {
		t.Fatalf("expected a Benison stack to summon a new shield after the first break")
	}

	// one stack is left, so a second broken shield is replaced as well
	breakShield()
	for range 40 {
		advanceCoreFrame(c)
	}
	if c.Player.Shields.Get(shield.DahliaBurst) == nil {
		t.Errorf("expected the second Benison stack to summon a new shield after the second break, but both stacks were used up by the first break")
	}
}
