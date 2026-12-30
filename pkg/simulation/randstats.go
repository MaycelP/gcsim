package simulation

import (
	"errors"
	"log"
	"math/rand"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	subDist    [attributes.DelimBaseStat]float64
	subUpgrade [attributes.DelimBaseStat][4]float64
)

// mainstat at lvl 20
var mainStat = map[attributes.Stat]float64{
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

func init() {
	subDist[attributes.HP] = 6
	subDist[attributes.ATK] = 6
	subDist[attributes.DEF] = 6
	subDist[attributes.HPP] = 4
	subDist[attributes.ATKP] = 4
	subDist[attributes.DEFP] = 4
	subDist[attributes.ER] = 4
	subDist[attributes.EM] = 4
	subDist[attributes.CR] = 3
	subDist[attributes.CD] = 3

	// 5 star roll tiers
	subUpgrade[attributes.HP] = [4]float64{209.13, 239, 268.88, 298.75}
	subUpgrade[attributes.DEF] = [4]float64{16.2, 18.52, 20.83, 23.15}
	subUpgrade[attributes.ATK] = [4]float64{13.62, 15.56, 17.51, 19.45}
	subUpgrade[attributes.HPP] = [4]float64{0.0408, 0.0466, 0.0525, 0.0583}
	subUpgrade[attributes.DEFP] = [4]float64{0.051, 0.0583, 0.0656, 0.0729}
	subUpgrade[attributes.ATKP] = [4]float64{0.0408, 0.0466, 0.0525, 0.0583}
	subUpgrade[attributes.EM] = [4]float64{16.32, 18.65, 20.98, 23.31}
	subUpgrade[attributes.ER] = [4]float64{0.0453, 0.0518, 0.0583, 0.0648}
	subUpgrade[attributes.CR] = [4]float64{0.0272, 0.0311, 0.035, 0.0389}
	subUpgrade[attributes.CD] = [4]float64{0.0544, 0.0622, 0.0699, 0.0777}
}

func generateRandSubs(r *info.RandomSubstats, rng *rand.Rand) ([]float64, error) {
	if r.Rarity != 5 {
		return nil, errors.New("sorry only 5 star artifacts supported currently")
	}
	stats := make([]float64, attributes.EndStatType)
	// main stats first
	stats[attributes.ATK] = mainStat[attributes.ATK]
	stats[attributes.HP] = mainStat[attributes.HP]
	stats[r.Sand] += mainStat[r.Sand]
	stats[r.Goblet] += mainStat[r.Goblet]
	stats[r.Circlet] += mainStat[r.Circlet]

	mains := [5]attributes.Stat{attributes.ATK, attributes.HP, r.Sand, r.Goblet, r.Circlet}

	for _, m := range mains {
		// weights
		var weight [attributes.DelimBaseStat]float64
		var picked [4]attributes.Stat
		copy(weight[:], subDist[:])
		weight[m] = 0

		// TODO: option to use boss
		upgrades := 4
		if rng.Float64() <= 0.2 {
			upgrades = 5
		}
		for i := range 4 {
			// pick stat from weight
			s := randSub(weight, rng)
			if s == attributes.NoStat {
				log.Println("weights no good?")
				log.Println(subDist)
				log.Println(weight)
				return nil, errors.New("unexpected error picking random sub; none found")
			}
			weight[s] = 0
			stats[s] += subUpgrade[s][rng.Intn(4)]
			picked[i] = s
		}
		for i := 0; i < upgrades; i++ {
			// pick one out of 4 stats
			s := picked[rng.Intn(4)]
			stats[s] += subUpgrade[s][rng.Intn(4)]
		}
	}
	return stats, nil
}

func randSub(weights [attributes.DelimBaseStat]float64, rng *rand.Rand) attributes.Stat {
	var sumWeights float64
	for _, v := range weights {
		sumWeights += v
	}
	pick := rng.Float64() * sumWeights
	var cum float64
	for i, v := range weights {
		cum += v
		if pick <= cum {
			return attributes.Stat(i)
		}
	}
	return attributes.NoStat
}
