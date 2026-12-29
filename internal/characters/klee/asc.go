package klee

import (
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	a1IcdKey   = "a1-icd"
	a1SparkKey = "a1-spark"

	a1SparkDuration = 30 * 60
	a1MaxSparksHex  = 3
	a1SparkDmgBonus = 0.5
)

// When Jumpy Dumpty and Normal Attacks deal DMG, Klee has a 50% chance to obtain an Explosive Spark.
// This Explosive Spark is consumed by the next Charged Attack, which costs no Stamina and deals 50% increased DMG.
//
// Upgraded (Witch's Eve Rite): using Jumpy Dumpty or Sparks 'n' Splash also grants 1 Explosive Spark,
// and Klee can hold up to 3 Explosive Sparks.
func (c *char) makeA1CB() info.AttackCBFunc {
	if c.Base.Ascension < 1 {
		return nil
	}
	return func(a info.AttackCB) {
		if c.StatusIsActive(a1IcdKey) {
			return
		}
		if c.Core.Rand.Float64() < 0.5 {
			return
		}
		c.AddStatus(a1IcdKey, 60*5, true)
		c.addSpark("a1-proc")
	}
}

// Upgraded Pounding Surprise: using Jumpy Dumpty or Sparks 'n' Splash grants 1 Explosive Spark.
// Estimate: this gain neither checks nor starts the 5s cooldown of the 50% proc.
func (c *char) a1OnSkillOrBurstUse() {
	if c.Base.Ascension < 1 || !c.IsHexerei {
		return
	}
	c.addSpark("a1-use")
}

// sparkCount returns the number of Explosive Sparks Klee holds.
func (c *char) sparkCount() int {
	if !c.StatusIsActive(a1SparkKey) {
		return 0
	}
	if !c.IsHexerei {
		return 1
	}
	return c.sparks
}

func (c *char) addSpark(src string) {
	if !c.IsHexerei {
		// a single Spark; gaining it again while holding one does nothing
		if !c.StatusIsActive(a1SparkKey) {
			c.AddStatus(a1SparkKey, a1SparkDuration, true)
		}
		return
	}
	if !c.StatusIsActive(a1SparkKey) {
		c.sparks = 0
	}
	if c.sparks < a1MaxSparksHex {
		c.sparks++
	}
	// Estimate: all Sparks share one 30s timer that every gain restarts.
	c.AddStatus(a1SparkKey, a1SparkDuration, true)
	c.Core.Log.NewEvent("klee gained explosive spark", glog.LogCharacterEvent, c.Index()).
		Write("src", src).
		Write("sparks", c.sparks)
}

// consumeSpark uses one Explosive Spark, unless C6 keeps it.
func (c *char) consumeSpark() {
	if c.c6KeepsSpark() {
		c.Core.Log.NewEvent("klee c6: explosive spark not consumed", glog.LogCharacterEvent, c.Index()).
			Write("sparks", c.sparkCount())
		return
	}
	if !c.IsHexerei {
		c.DeleteStatus(a1SparkKey)
		return
	}
	c.sparks--
	if c.sparks <= 0 {
		c.sparks = 0
		c.DeleteStatus(a1SparkKey)
	}
}

const a4ICDKey = "klee-a4-icd"

// When Klee's Charged Attack results in a CRIT Hit, all party members gain 2 Elemental Energy.
func (c *char) makeA4CB() info.AttackCBFunc {
	if c.Base.Ascension < 4 {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if !a.IsCrit {
			return
		}
		if c.StatusIsActive(a4ICDKey) {
			return
		}
		c.AddStatus(a4ICDKey, 0.6*60, true)
		for _, x := range c.Core.Player.Chars() {
			x.AddEnergy("klee-a4", 2)
		}
	}
}
