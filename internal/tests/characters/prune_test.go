package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/prune"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Prune Hexerei: a Swirl or Stellar Swirl by a Hexerei character affected by Tolling Rally
// gives Prune 60% ATK and the triggering character 30% ATK for 5s.
func TestPruneHexereiTeamBuffOnStellarSwirl(t *testing.T) {
	for _, tc := range []struct {
		name string
		evt  event.Event
	}{
		{name: "swirl", evt: event.OnSwirlCryo},
		{name: "stellar swirl", evt: event.OnStellarSwirl},
	} {
		c, trg := makeCore(1)
		pidx, err := c.AddChar(testhelper.DefaultProfile(keys.Prune, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding prune: %v", err)
		}
		bidx, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding beidou: %v", err)
		}
		// make the second party member a Hexerei character
		c.Player.ByIndex(bidx).IsHexerei = true
		c.Player.SetActive(pidx)
		if err := c.Init(); err != nil {
			t.Fatalf("error initializing core: %v", err)
		}
		c.Combat.DefaultTarget = trg[0].Key()
		advanceCoreFrame(c)

		// the triggerer is affected by Tolling Rally (Prune's A4 effect)
		other := c.Player.ByIndex(bidx)
		other.AddStatus("prune-tolling-rally", 5*60, false)

		c.Events.Emit(tc.evt, trg[0], &info.AttackEvent{Info: info.AttackInfo{ActorIndex: bidx}})
		advanceCoreFrame(c)

		if !c.Player.ByIndex(pidx).StatModIsActive("prune-hex-self-buff") {
			t.Errorf("%v: expected Prune's 60%% ATK buff", tc.name)
		}
		if !other.StatModIsActive("prune-hex-team-buff") {
			t.Errorf("%v: expected the triggering character's 30%% ATK buff", tc.name)
		}
	}
}
