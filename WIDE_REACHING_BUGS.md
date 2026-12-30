# Three wide-reaching bugs

## 1. The Stellar-Conduct boost never expires

The Polestar Field raises the Stellar-Conduct base multiplier (up to x2) for 4 seconds. gcsim reads the stored
stack count without checking whether those 4 seconds are over, so the boost stays after the field is gone.
In the test it was still x1.9 about 12 seconds after the field ended.

- **Look at:** [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/pkg/enemy/damage.go#L215), [change](https://github.com/MaycelP/gcsim/compare/main...fix/stellar-conduct), [test](https://github.com/MaycelP/gcsim/blob/fix/stellar-conduct/internal/tests/reactable/stellarconduct_test.go#L61)

## 2. Damage or healing uses the wrong talent's level

Each hit looks its percentage up in a table, by the level of the talent it belongs to. In six characters gcsim opens
the right table but at the level of a different talent. Mavuika's Flamestrider Normal Attacks belong to her Skill: with
Normal Attack level 1 and Skill level 9, the first hit should be 105.2% and gcsim uses 57.3%. When the two talents
are the same level the result is right, so a 9/9/9 test config hides it.

| Character | What is affected | gcsim uses (wrong) | Game uses (correct) | Now | Fix | Proof |
|---|---|---|---|---|---|---|
| Mavuika | Flamestrider Normal Attacks | Normal Attack level | Skill level | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/characters/mavuika/attack.go#L143) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/mavuika) | [test](https://github.com/MaycelP/gcsim/blob/fix/mavuika/internal/tests/characters/mavuika_test.go#L61) |
| Sigewinne | Burst damage | Normal Attack level | Burst level | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/characters/sigewinne/burst.go#L153) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/sigewinne) | [test](https://github.com/MaycelP/gcsim/blob/fix/sigewinne/internal/tests/characters/sigewinne_test.go#L54) |
| Alhaitham | Elemental Mastery part of the Burst | Skill level | Burst level | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/characters/alhaitham/burst.go#L36) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/alhaitham) | [test](https://github.com/MaycelP/gcsim/blob/fix/alhaitham/internal/tests/characters/alhaitham_test.go#L20) |
| Baizhu | Skill healing | Burst level | Skill level | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/characters/baizhu/skill.go#L128) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/baizhu) | [test](https://github.com/MaycelP/gcsim/blob/fix/baizhu/internal/tests/characters/baizhu_test.go#L94) |
| Flins | Manifest Flame Charged Attack | Normal Attack level | Skill level | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/characters/flins/charge.go#L78) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/flins) | [test](https://github.com/MaycelP/gcsim/blob/fix/flins/internal/tests/characters/flins_test.go#L102) |
| Iansan | Swift Stormflight | Skill level | Normal Attack level | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/characters/iansan/charge.go#L95) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/iansan) | [test](https://github.com/MaycelP/gcsim/blob/fix/iansan/internal/tests/characters/iansan_test.go#L156) |

## 3. Effects reach the wrong party member

Ten weapons and two artifact sets act on, or react to, the wrong party member. The formulas are fine. The fault is in
how each item is connected to the party, and it happens in three ways.

### Cause A: party-wide events with no owner check (4 weapons, 2 sets)

gcsim's [event system](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/pkg/core/event/event.go#L178) tells every subscriber about every event, whichever party
member caused it. Each item has to check that the event belongs to its own wielder. These six skip that check.

| Item | What it does in gcsim | Who it should be | Now | Fix | Proof |
|---|---|---|---|---|---|
| Whitelake Frostfeather | gives its CRIT DMG to everyone who contributed to a Stellar reaction | the wielder | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/sword/whitelakefrostfeather/whitelakefrostfeather.go#L136) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/whitelakefrostfeather) | [test](https://github.com/MaycelP/gcsim/blob/fix/whitelakefrostfeather/internal/weapons/sword/whitelakefrostfeather/whitelakefrostfeather_test.go#L28) |
| Vivid Notions | triggers on a teammate's plunge, Skill or Burst | the wielder's own actions | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/catalyst/vividnotions/vividnotions.go#L63) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/vividnotions) | [test](https://github.com/MaycelP/gcsim/blob/fix/vividnotions/internal/weapons/catalyst/vividnotions/vividnotions_test.go#L20) |
| The Bell | makes its shield when any party member is hit | the wielder being hit | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/claymore/bell/bell.go#L34) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/bell) | [test](https://github.com/MaycelP/gcsim/blob/fix/bell/internal/weapons/claymore/bell/bell_test.go#L21) |
| Serpent Spine | loses a stack when a teammate is hit | the wielder being hit | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/claymore/spine/spine.go#L80) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/spine) | [test](https://github.com/MaycelP/gcsim/blob/fix/spine/internal/weapons/claymore/spine/spine_test.go#L26) |
| Blizzard Strayer 4pc (artifact set) | gives its CRIT Rate to everyone who contributed to a Lunar or Stellar reaction | the wearer | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/artifacts/blizzard/blizzard.go#L64) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/blizzard) | [test](https://github.com/MaycelP/gcsim/blob/fix/blizzard/internal/artifacts/blizzard/blizzard_test.go#L62) |
| Vermillion Hereafter 4pc (artifact set) | gains stacks when any party member loses HP | the wearer's own HP loss | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/artifacts/vermillion/vermillion.go#L87) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/vermillion) | [test](https://github.com/MaycelP/gcsim/blob/fix/vermillion/internal/artifacts/vermillion/vermillion_test.go#L70) |

### Cause B: heals with no target set (4 weapons)

A [heal](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/pkg/core/info/heal.go#L5) names its target by party position, counting from 0. If a weapon leaves the
target out, it is 0, so the first party member is healed whoever holds the weapon.

| Item | What it does in gcsim | Who it should be | Now | Fix | Proof |
|---|---|---|---|---|---|
| Otherworldly Story | heals party slot 1 | the wielder | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/catalyst/otherworldly/otherworldly.go#L29) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/weapon-self-heal) | [test](https://github.com/MaycelP/gcsim/blob/fix/weapon-self-heal/internal/tests/weapons/selfheal_test.go#L29) |
| Traveler's Handy Sword | heals party slot 1 | the wielder | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/sword/travelershandysword/travelershandysword.go#L29) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/weapon-self-heal) | [test](https://github.com/MaycelP/gcsim/blob/fix/weapon-self-heal/internal/tests/weapons/selfheal_test.go#L29) |
| Recurve Bow | heals party slot 1 | the wielder | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/bow/recurve/recurve.go#L42) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/weapon-self-heal) | [test](https://github.com/MaycelP/gcsim/blob/fix/weapon-self-heal/internal/tests/weapons/selfheal_test.go#L29) |
| White Iron Greatsword | heals party slot 1 | the wielder | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/claymore/whiteiron/whiteiron.go#L41) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/weapon-self-heal) | [test](https://github.com/MaycelP/gcsim/blob/fix/weapon-self-heal/internal/tests/weapons/selfheal_test.go#L29) |

### Cause C: mistakes when looping over the party (2 weapons)

Frostbreath does not skip its own wielder. Fractured Halo gives out its buff while the party is still being built, so
members added after the wielder do not get it.

| Item | What it does in gcsim | Who it should be | Now | Fix | Proof |
|---|---|---|---|---|---|
| Frostbreath | gives Energy to the wielder too | the other party members | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/spear/frostbreath/frostbreath.go#L61) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/frostbreath) | [test](https://github.com/MaycelP/gcsim/blob/fix/frostbreath/internal/tests/weapons/frostbreath_test.go#L13) |
| Fractured Halo | misses party members in slots after the wielder | the whole party | [line](https://github.com/MaycelP/gcsim/blob/f9fe5f2da083fcf4f6af957a79c309483349f3ca/internal/weapons/spear/fracturedhalo/fracturedhalo.go#L57) | [change](https://github.com/MaycelP/gcsim/compare/main...fix/fracturedhalo) | [test](https://github.com/MaycelP/gcsim/blob/fix/fracturedhalo/internal/tests/weapons/fracturedhalo_test.go#L13) |

In one Stellar Swirl test, an idle off-field Xiangling wearing Blizzard Strayer raised the team's DPS by about 10%.
The evidence there is that the set's ordinary bonus is wearer-only in the same file; the game text is less explicit.
