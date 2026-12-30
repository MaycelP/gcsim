package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/heizou"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A hold E at 4 Declension stacks must generate 3 particles.
func TestHeizouMaxStackSkillParticles(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.ShikanoinHeizou, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	var particles []float64
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		p, ok := args[0].(character.Particle)
		if !ok || p.Source != keys.ShikanoinHeizou.String() || p.Ele != attributes.Anemo {
			return
		}
		particles = append(particles, p.Num)
	}, "heizou-particle-count")

	execWhenReady(t, c, action.ActionSkill, keys.ShikanoinHeizou, map[string]int{"hold": 1})
	for range 600 {
		advanceCoreFrame(c)
	}

	if len(particles) != 1 {
		t.Fatalf("expecting 1 particle event, got %v", len(particles))
	}
	if particles[0] != 3 {
		t.Errorf("expecting 3 particles from a 4-stack Heartstopper Strike, got %v", particles[0])
	}
}

// C4: an opponent with no aura gets no Iris, so no explosion and no energy.
func TestHeizouC4NoEnergyWithoutIris(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.ShikanoinHeizou, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	irisHits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if ok && atk.Info.Abil == "Windmuster Iris" {
			irisHits++
		}
	}, "heizou-iris-count")

	char := c.Player.ByIndex(idx)

	// kick on an opponent with no aura: no Iris, no C4 energy
	execWhenReady(t, c, action.ActionBurst, keys.ShikanoinHeizou, map[string]int{})
	for range 200 {
		advanceCoreFrame(c)
	}
	if irisHits != 0 {
		t.Fatalf("expecting no Windmuster Iris on an opponent without an aura, got %v", irisHits)
	}
	if char.Energy != 0 {
		t.Errorf("expecting 0 energy after a kick with no Windmuster Iris, got %v", char.Energy)
	}

	// kick on a Hydro opponent: 1 Iris explosion, 9 energy
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	for range 720 {
		advanceCoreFrame(c)
	}
	c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: idx,
			Abil:       "hydro aura",
			Element:    attributes.Hydro,
			Durability: 50,
		},
		Pattern: combat.NewCircleHitOnTarget(trg[0], nil, 100),
	}, 0)
	advanceCoreFrame(c)
	execWhenReady(t, c, action.ActionBurst, keys.ShikanoinHeizou, map[string]int{})
	for range 200 {
		advanceCoreFrame(c)
	}
	if irisHits != 1 {
		t.Fatalf("expecting 1 Windmuster Iris hit on a Hydro opponent, got %v", irisHits)
	}
	if char.Energy != 9 {
		t.Errorf("expecting 9 energy from the first Windmuster Iris explosion, got %v", char.Energy)
	}
}

// An opponent with no aura gets no Iris and must not count toward the maximum of 4.
func TestHeizouIrisLimitCountsOnlyAfflicted(t *testing.T) {
	c, trg := makeCore(5)
	prof := testhelper.DefaultProfile(keys.ShikanoinHeizou, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	// Iris explosions are AoE; count the ones that land on the first target
	irisHits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		trgHit, ok := args[0].(info.Target)
		if !ok || trgHit.Key() != trg[0].Key() {
			return
		}
		atk, ok := args[1].(*info.AttackEvent)
		if ok && atk.Info.Abil == "Windmuster Iris" {
			irisHits++
		}
	}, "heizou-iris-count")

	// the first opponent has no aura, the other 4 have Hydro
	for _, e := range trg[1:] {
		c.QueueAttackEvent(&info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				Abil:       "hydro aura",
				Element:    attributes.Hydro,
				Durability: 50,
			},
			Pattern: combat.NewSingleTargetHit(e.Key()),
		}, 0)
	}
	advanceCoreFrame(c)
	if trg[0].AuraContains(attributes.Hydro) {
		t.Fatalf("expecting the first target to have no aura before the burst")
	}

	execWhenReady(t, c, action.ActionBurst, keys.ShikanoinHeizou, map[string]int{})
	for range 200 {
		advanceCoreFrame(c)
	}

	if irisHits != 4 {
		t.Errorf("expecting 4 Windmuster Iris explosions (one per Hydro opponent), got %v", irisHits)
	}
}

// C4: the energy arrives on the frame the Iris explodes, not when the kick lands.
func TestHeizouC4EnergyOnIrisExplosion(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.ShikanoinHeizou, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	irisFrame := -1
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if ok && atk.Info.Abil == "Windmuster Iris" && irisFrame == -1 {
			irisFrame = c.F
		}
	}, "heizou-iris-frame")

	c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: idx,
			Abil:       "hydro aura",
			Element:    attributes.Hydro,
			Durability: 50,
		},
		Pattern: combat.NewCircleHitOnTarget(trg[0], nil, 100),
	}, 0)
	advanceCoreFrame(c)

	char := c.Player.ByIndex(idx)
	execWhenReady(t, c, action.ActionBurst, keys.ShikanoinHeizou, map[string]int{})

	// the burst's energy cost is paid first; after that the first frame with
	// energy again is the frame of the C4 energy
	drained := false
	energyFrame := -1
	for range 200 {
		advanceCoreFrame(c)
		if !drained {
			drained = char.Energy == 0
			continue
		}
		if energyFrame == -1 && char.Energy > 0 {
			energyFrame = c.F
		}
	}

	if irisFrame == -1 {
		t.Fatalf("expecting a Windmuster Iris explosion on a Hydro opponent")
	}
	if energyFrame != irisFrame {
		t.Errorf("expecting the C4 energy on the frame the Windmuster Iris explodes (%v), got frame %v", irisFrame, energyFrame)
	}
	if char.Energy != 9 {
		t.Errorf("expecting 9 energy from the first Windmuster Iris explosion, got %v", char.Energy)
	}
}
