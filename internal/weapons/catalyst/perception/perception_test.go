package perception

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// Bolt of Perception deals 240-360% ATK at R1-R5.
func TestBoltOfPerceptionMult(t *testing.T) {
	expected := []float64{2.4, 2.7, 3.0, 3.3, 3.6}
	for i, want := range expected {
		r := i + 1
		c, err := core.New(core.Opt{Seed: 1})
		if err != nil {
			t.Fatalf("error creating core: %v", err)
		}
		idx, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		char := c.Player.ByIndex(idx)
		wp, err := NewWeapon(c, char, info.WeaponProfile{Refine: r, Params: make(map[string]int)})
		if err != nil {
			t.Fatalf("error creating weapon: %v", err)
		}
		got := wp.(*Weapon).ai.Mult
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("R%v: expected mult %v, got %v", r, want, got)
		}
	}
}

// 50% chance at every refinement. A proc starts the cooldown, so each trial clears it.
func TestBoltOfPerceptionChance(t *testing.T) {
	const icdKey = "perception-icd"
	const trials = 2000
	c, err := core.New(core.Opt{Seed: 1})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	idx, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	char := c.Player.ByIndex(idx)
	if _, err := NewWeapon(c, char, info.WeaponProfile{Refine: 1, Params: make(map[string]int)}); err != nil {
		t.Fatalf("error creating weapon: %v", err)
	}
	c.Player.SetActive(idx)

	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: idx, AttackTag: attacks.AttackTagNormal}}
	procs := 0
	for range trials {
		char.DeleteStatus(icdKey)
		c.Events.Emit(event.OnEnemyDamage, nil, ae, 0.0, false)
		if char.StatusIsActive(icdKey) {
			procs++
		}
	}
	// 50% of 2000 is 1000; 5 standard deviations is about 112
	if procs < 880 || procs > 1120 {
		t.Errorf("bolt fired on %v of %v eligible hits, expected about half", procs, trials)
	}
}
