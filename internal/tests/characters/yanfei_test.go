package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/yanfei"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func yanfeiSealCount(t *testing.T, c *core.Core, idx int) int {
	t.Helper()
	v, err := c.Player.ByIndex(idx).Condition([]string{"seal-count"})
	if err != nil {
		t.Fatalf("error reading seal-count: %v", err)
	}
	n, ok := v.(int)
	if !ok {
		t.Fatalf("seal-count is not an int: %v", v)
	}
	return n
}

// yanfeiSealRun casts Signed Edict, waits waitFrames, lands one Normal Attack and returns
// the seal count before and after it.
func yanfeiSealRun(t *testing.T, waitFrames int) (int, int) {
	t.Helper()
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Yanfei, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	execWhenReady(t, c, action.ActionSkill, keys.Yanfei, nil)
	for range 60 {
		advanceCoreFrame(c)
	}
	if n := yanfeiSealCount(t, c, idx); n != 3 {
		t.Fatalf("expected 3 Scarlet Seals after Signed Edict, got %v", n)
	}
	for range waitFrames {
		advanceCoreFrame(c)
	}
	before := yanfeiSealCount(t, c, idx)
	execWhenReady(t, c, action.ActionAttack, keys.Yanfei, nil)
	for range 60 {
		advanceCoreFrame(c)
	}
	return before, yanfeiSealCount(t, c, idx)
}

// Seals past their 10s duration are gone: the next hit leaves 1 seal.
func TestYanfeiExpiredSealsAreNotRevived(t *testing.T) {
	before, after := yanfeiSealRun(t, 700)
	if before != 0 {
		t.Errorf("expected 0 Scarlet Seals after the 10s duration ran out, got %v", before)
	}
	if after != 1 {
		t.Errorf("expected 1 Scarlet Seal from a Normal Attack after expiry, got %v", after)
	}
}

// Within the 10s duration the seals are kept (max 3).
func TestYanfeiActiveSealsAreKept(t *testing.T) {
	before, after := yanfeiSealRun(t, 60)
	if before != 3 {
		t.Errorf("expected 3 Scarlet Seals within the duration, got %v", before)
	}
	if after != 3 {
		t.Errorf("expected 3 Scarlet Seals after a Normal Attack within the duration, got %v", after)
	}
}
