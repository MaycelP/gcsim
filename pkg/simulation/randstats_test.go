package simulation

import (
	"math"
	"math/rand"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// 5 star main stats at +20
func TestRandSubsMainStatValues(t *testing.T) {
	expect := map[attributes.Stat]float64{
		attributes.HP:       4780,
		attributes.ATK:      311,
		attributes.HPP:      0.466,
		attributes.ATKP:     0.466,
		attributes.DEFP:     0.583,
		attributes.PyroP:    0.466,
		attributes.HydroP:   0.466,
		attributes.CryoP:    0.466,
		attributes.ElectroP: 0.466,
		attributes.AnemoP:   0.466,
		attributes.GeoP:     0.466,
		attributes.DendroP:  0.466,
		attributes.PhyP:     0.583,
		attributes.EM:       186.5,
		attributes.ER:       0.518,
		attributes.CD:       0.622,
		attributes.CR:       0.311,
		attributes.Heal:     0.359,
	}
	for k, v := range expect {
		if got := mainStat[k]; math.Abs(got-v) > 1e-9 {
			t.Errorf("main stat %v: expecting %v, got %v", k, v, got)
		}
	}
}

// a physical dmg% goblet is never a substat, so the rolled total is the main stat
func TestRandSubsPhysGoblet(t *testing.T) {
	r := &info.RandomSubstats{
		Rarity:  5,
		Sand:    attributes.ATKP,
		Goblet:  attributes.PhyP,
		Circlet: attributes.CR,
	}
	stats, err := generateRandSubs(r, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	if got := stats[attributes.PhyP]; math.Abs(got-0.583) > 1e-9 {
		t.Errorf("expecting 0.583 phys%% from a 5 star physical goblet, got %v", got)
	}
}

// 5 star substat roll tiers
func TestRandSubsUpgradeTiers(t *testing.T) {
	expect := map[attributes.Stat][4]float64{
		attributes.HP:   {209.13, 239, 268.88, 298.75},
		attributes.ATK:  {13.62, 15.56, 17.51, 19.45},
		attributes.DEF:  {16.2, 18.52, 20.83, 23.15},
		attributes.HPP:  {0.0408, 0.0466, 0.0525, 0.0583},
		attributes.ATKP: {0.0408, 0.0466, 0.0525, 0.0583},
		attributes.DEFP: {0.051, 0.0583, 0.0656, 0.0729},
		attributes.ER:   {0.0453, 0.0518, 0.0583, 0.0648},
		attributes.EM:   {16.32, 18.65, 20.98, 23.31},
		attributes.CR:   {0.0272, 0.0311, 0.035, 0.0389},
		attributes.CD:   {0.0544, 0.0622, 0.0699, 0.0777},
	}
	for k, v := range expect {
		for i := range v {
			if got := subUpgrade[k][i]; math.Abs(got-v[i]) > 1e-9 {
				t.Errorf("substat %v tier %v: expecting %v, got %v", k, i+1, v[i], got)
			}
		}
	}
}
