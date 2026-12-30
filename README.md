# Read me first: about 190 proposed fixes for gcsim, and how they were made

Hi gcsim community! My name is Maycel Palansky and I'm a pre-registration player who wanted to dive into optimizing my builds and making wishing decisions with the most accurate info available! I have been building off of your awesome work to calculate, and wanted to share what I have. I am a digital consultant by day, not a programmer, so I have been using Claude to build on public gcsim's codebase.

Along the way it checked the sim against the 7.3 game data and found what look like 193 bugs, most of them small. I'd like to offer the fixes back, in whatever way suits you.

**Claude wrote all the code, the tests, the reviews and this page. No person has reviewed the code line by line.** It is
a lot of code, so please look at how it was made before looking at any of it, and tell me what is missing.

## What there is

| | |
|---|---|
| Bug fixes | 193: 20 that clearly change a common team's damage, 65 in narrower cases, 108 small or rare |
| New characters | Vesna, Kachina, Danica, Anastasya, Nefer, Lohen, Mitya, Valeriy |
| New gear | Torrents of Spring, Blazing Lionfang, Silverdawn, Epochal Advent, Empyrean Sojourn, eight low-star sets |
| Missing upgrades | Venti, Klee and Albedo Hexerei, Beidou Polaris, the Traveler's Foreign charged attacks, Jean C6 |

An example: Sturdy Bone's Normal Attack bonus uses 52% of ATK at R1 in gcsim. The game says 16%.

I know people already have open PRs for Nefer, Kachina and Venti. I'd rather help there than compete.

## How a change is made

1. **Find the rule.** In order of trust: the game's own text and data tables, public frame counts, public footage, my own
   recordings, then an estimate copied from a similar character.
2. **Write a test that fails** on the current code, then the change that makes it pass.
3. **Try to break it.** A separate AI session is told to prove each claimed bug wrong. For the bigger ones it also tries
   to prove the fix wrong. If it succeeds, the change is corrected or dropped.
4. **Say what is not known.** Estimated frames and assumptions are written in the character's `config.yml`.

## What checks it

| Check | What it catches | What it does not |
|---|---|---|
| gcsim's own CI commands, golangci-lint and the Go tests, on every branch | style faults, broken behaviour in existing tests | whether the game text was read correctly |
| A test for each fix | the bug coming back | same |
| Base stats of every character and weapon against the game's data | wrong base stats at any level | talents, frames, damage |

[CHECKS.md](CHECKS.md) says how to run each check yourself, and what it does not prove.

## What is missing

- **Human review.** An AI reviewer shares the blind spots of the AI that wrote the code.
- **Good frames.** These are the weakest part of the new characters. Several are borrowed or estimated, and marked so.

## Where everything is

- `fix/<name>`: 119 branches, one per character, weapon, set or engine area. Example: `fix/sturdybone`.
- `add/<name>`: 16 branches for new characters, gear and upgrades. Example: `add/vesna`.
- Each branch is one commit on top of gcsim's `main`, with its tests.
- **To see the code:** open the [list of branches](https://github.com/MaycelP/gcsim/branches/all), or start with an example:
  [the Sturdy Bone fix](https://github.com/genshinsim/gcsim/compare/main...MaycelP:gcsim:fix/sturdybone) or
  [Vesna](https://github.com/genshinsim/gcsim/compare/main...MaycelP:gcsim:add/vesna).

## How it would reach you

- Nothing in bulk. One small PR per character, weapon, set or engine change, on its own branch from current `main`,
  following CONTRIBUTING.md.
- Each PR says what was wrong, quotes the game text, names its test, and lists what is estimated or missing.

**To check one yourself:** on `main`, add only the PR's test file and run it. It should fail. On the PR's branch it should
pass. Then compare the quoted game text with the change.

Thank you for gcsim, none of this would exist without it!
