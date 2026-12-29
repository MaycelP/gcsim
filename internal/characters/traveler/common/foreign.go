package common

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Completing Song of the Welkin Moon: Act VIII - True Moon unlocks a "Foreign ..." talent per
// element: the party grants the Traveler "Blade of ..." stacks, and with enough of them the next
// Charged Attack consumes all and becomes a special one. They are enabled with the other True
// Moon buffs (true_moon_story_buff, default on). Cryo's is in common/cryo.

const (
	// ForeignCD is the shared "can be triggered up to once every 15s" of every special Charged Attack.
	ForeignCD = 15 * 60

	// The special Charged Attacks reuse the normal one's frames, hitmarks and gauge. The hitbox,
	// hitlag and ICD tag are Charged Attack: Freezing Ice's (Cryo), assumed for the other elements.
	foreignCARadius   = 3.2
	foreignCAOffsetY  = 1
	foreignCAHitlag   = 0.05 * 60
	foreignCAHitlagSc = 0.05
)

// TrueMoonEnabled reports whether the True Moon story buffs, and with them the Foreign talents,
// are enabled for this profile. They default to enabled.
func TrueMoonEnabled(p info.CharacterProfile) bool {
	v, ok := p.Params[TrueMoonParam]
	if !ok {
		return true
	}
	return v > 0
}

// ForeignBlades tracks the "Blade of ..." stacks of a Foreign talent and the cooldown of the special
// Charged Attack they unlock.
type ForeignBlades struct {
	char    *tmpl.Character
	name    string // name of the stacks, for logs
	enabled bool
	stacks  int
	max     int // max stacks that can be held
	need    int // stacks needed to transform the next Charged Attack
	cdKey   string
}

func NewForeignBlades(char *tmpl.Character, enabled bool, name, cdKey string, maxStacks, need int) *ForeignBlades {
	return &ForeignBlades{
		char:    char,
		name:    name,
		enabled: enabled,
		max:     maxStacks,
		need:    need,
		cdKey:   cdKey,
	}
}

func (f *ForeignBlades) Enabled() bool { return f.enabled }
func (f *ForeignBlades) Stacks() int   { return f.stacks }

// Add grants n stacks, up to the max. Returns false if the talent is disabled.
func (f *ForeignBlades) Add(n int) bool {
	if !f.enabled {
		return false
	}
	f.stacks = min(f.stacks+n, f.max)
	f.char.Core.Log.NewEvent(f.name+" stack gained", glog.LogCharacterEvent, f.char.Index()).
		Write("stacks", f.stacks)
	return true
}

// AddWithICD grants 1 stack unless icdKey is active, then starts icdKey for icd frames. Used for
// "1 stack may be obtained this way once every Xs".
func (f *ForeignBlades) AddWithICD(icdKey string, icd int) bool {
	if !f.enabled {
		return false
	}
	if f.char.StatusIsActive(icdKey) {
		return false
	}
	f.char.AddStatus(icdKey, icd, true)
	return f.Add(1)
}

// TryConsume is called when a Charged Attack starts. With enough stacks and the cooldown over,
// it consumes them all and returns how many; otherwise 0.
//
// The cooldown runs from the first hitmark, as Charged Attack: Freezing Ice's does; assumed for
// the other elements.
func (f *ForeignBlades) TryConsume(firstHitmark int) int {
	if !f.enabled {
		return 0
	}
	if f.stacks < f.need {
		return 0
	}
	if f.char.StatusIsActive(f.cdKey) {
		return 0
	}
	f.char.AddStatus(f.cdKey, ForeignCD+firstHitmark, true)
	consumed := f.stacks
	f.stacks = 0
	f.char.Core.Log.NewEvent(f.name+" stacks consumed", glog.LogCharacterEvent, f.char.Index()).
		Write("consumed", consumed)
	return consumed
}

// ForeignCAHit turns one hit of a Charged Attack into a hit of a special Charged Attack: it deals ele
// DMG increased by bonus x ATK. ai.Mult must already hold the normal Charged Attack multiplier.
func ForeignCAHit(ai *info.AttackInfo, ap *info.AttackPattern, player info.Target, name string, ele attributes.Element, bonus float64) {
	ai.Abil += " (" + name + ")"
	ai.Element = ele
	ai.IgnoreInfusion = true
	ai.ICDTag = attacks.ICDTagTravelerEnhancedCA
	ai.Mult += bonus

	ai.HitlagHaltFrames = foreignCAHitlag
	ai.HitlagFactor = foreignCAHitlagSc
	ai.CanBeDefenseHalted = true

	*ap = ForeignCAPattern(player)
}

// ForeignCAPattern is the hitbox of a special Charged Attack hit.
func ForeignCAPattern(player info.Target) info.AttackPattern {
	return combat.NewCircleHitOnTarget(player, info.Point{Y: foreignCAOffsetY}, foreignCARadius)
}
