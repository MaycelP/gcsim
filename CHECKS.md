# How the changes in this fork are checked

This page says what each automated check does, how to run it, what it proves and what it does not.
The code changes and their tests were written by Claude, an AI model. No person has reviewed the code line by line.
You can run checks 1 to 3 yourself. Check 4 is a review step, not a script.

Branches are named `fix/<name>` (a correction) or `add/<name>` (something new).

## 1. gcsim's own CI, on many branches

**What it does.** For each `fix/*` and `add/*` branch, it runs the commands gcsim's CI runs for Go code:

```
golangci-lint run          (version 2.13.1, with the branch's own .golangci.yml)
go test ./backend/... ./internal/... ./pkg/gcs/... ./pkg/reactable/...
```

It uses Go 1.27.0. It adds `--timeout=20m --max-same-issues=0 --max-issues-per-linter=0`, so lint lists every issue.

**How to run it.**

The two files are on this branch: `.github/workflows/check-branches.yml` and `.github/check_branches.sh`.
To run them in your own fork, copy both to its default branch. Then open the Actions tab, choose "check branches" and
"Run workflow". It only starts by hand.
Our own runs are in this fork's Actions tab.

The work is split into 12 parallel jobs with read access only. Each branch prints one line:

```
RESULT fix/<name> <commit> lint=0 test=0
```

`0` means passed. When something fails, the log for that branch follows. The job also fails if no branches are found.

**What it proves.** A branch that reports `lint=0 test=0` passes the lint rules and the existing and new Go tests in
those four folders.

**What it does not prove.**

- That the game's text was read correctly.
- Anything tested outside those four folders, even if a branch changes code there.
- Anything about the web interface. Its tests are not run.
- That generated files are up to date. The data pipeline is not run.
- A failure is not always the branch's fault. The script does not compare the result with `main`.

## 2. One test per fix

**The rule.** A fix comes with a Go test. Without the fix the test fails. With the fix it passes.

The tests were first run this way against public `main` as of 2026-12-16. `main` has moved since, and branches have
been rebuilt on newer code. Run the commands below to confirm the result on your `main`.

**How to check one.** Replace `<name>` and `<URL of this fork>`.

```
git clone https://github.com/genshinsim/gcsim.git
cd gcsim
git remote add fork <URL of this fork>
git fetch fork fix/<name>
git diff --name-only origin/main...fork/fix/<name>
```

The last command lists the changed files. The test files end in `_test.go`.
To see the names of the new tests, look for lines starting `+func Test`:

```
git diff origin/main...fork/fix/<name> -- "*_test.go"
```

Now add only the test files to `main`. List every one of them, helper files included:

```
git checkout --detach origin/main
git checkout fork/fix/<name> -- <test file> <more test files>
go test ./<folder of the test file>/ -run <TestName>
```

This should **fail**. Then take the whole branch and run the same test:

```
git checkout -f --detach fork/fix/<name>
go test ./<folder of the test file>/ -run <TestName>
```

This should **pass**.

**Read the failure.** It should be the test reporting a wrong value or a crash. A build error only shows that the test
uses code that `main` does not have. It does not show a bug. For `add/*` branches a build error on `main` is normal,
because the thing being tested is new.

**What it proves.** The branch changes the behaviour the test describes, and the test will catch it if it changes back.

**What it does not prove.** That the expected value in the test is what the game does. Compare the test with the
game's text yourself.

## 3. Base stats against the game's data

**What it does.** For every character and weapon the engine knows, at every level of every ascension phase, it asks
the engine for the base stats. It uses the same two functions a simulation uses (`AvatarBaseStat` and
`WeaponBaseStat`). It then computes the same values from the game's data tables and compares.

- Characters: base HP, ATK and DEF, ascension bonus, CRIT Rate, CRIT DMG, Energy Recharge, Elemental Mastery.
- Weapons: every weapon stat.
- Level caps and level ranges must match too.
- Only floating-point noise is allowed (1e-9). A missing input or an unknown field type stops with an error.

**How to run it.** From a gcsim checkout, with the path to this folder in place of `<here>`:

```
git checkout --detach origin/main
mkdir cmd/basestats
cp <here>/base_stats/main.go cmd/basestats/
go build ./cmd/basestats
./basestats -o dump.json
python <here>/base_stats/compare.py dump.json <data folder>
```

Use `go build`, not `go run`, so the report can name the commit. It will also say the tree had new files. That is
the file you just copied. `compare.py` needs Python 3 and nothing else.

**The data.** It is not included here. We used the public mirror `github.com/DimbreathBot/AnimeGameData` at commit
`d54f6f0d423ded9d055bb740a3e5f3aa8f2667f1` (game version 7.2.0). `<data folder>` is the folder that contains
`ExcelBinOutput/`. Six files are read, all in `ExcelBinOutput/`:

| File | Columns read |
|---|---|
| `AvatarExcelConfigData.json` | `id`, `avatarPromoteId`, `hpBase`, `attackBase`, `defenseBase`, `propGrowCurves` (`type`, `growCurve`), `critical`, `criticalHurt`, `chargeEfficiency`, `elementMastery` |
| `AvatarCurveExcelConfigData.json` | `level`, `curveInfos` (`type`, `arith`, `value`) |
| `AvatarPromoteExcelConfigData.json` | `avatarPromoteId`, `promoteLevel`, `unlockMaxLevel`, `addProps` (`propType`, `value`) |
| `WeaponExcelConfigData.json` | `id`, `weaponPromoteId`, `weaponProp` (`propType`, `initValue`, `type`) |
| `WeaponCurveExcelConfigData.json` | `level`, `curveInfos` (`type`, `arith`, `value`) |
| `WeaponPromoteExcelConfigData.json` | `weaponPromoteId`, `promoteLevel`, `unlockMaxLevel`, `addProps` (`propType`, `value`) |

The mirror stores some column names in scrambled form. In this version `elementMastery` appears as `AOBCHLDFLOD`.
`compare.py` knows that name and the one used for 7.3.0.

**Our result** on public `main` at `f9fe5f2da` (2026-12-24), before any change from this fork:

```
characters: 130 checked, 13780 level rows, 130 PASS, 0 not; worst relative difference 0
weapons: 253 checked, 24068 level rows, 253 PASS, 0 not; worst relative difference 0
ALL PASS
```

As a control, we raised one character's base ATK at one level by 0.001 in a copy of the dump. The check failed and
named that value.

**What it proves.** The engine's base-stat code and data agree with that copy of the game's data.

**What it does not prove.**

- That the data mirror matches the game.
- That nothing is missing. Only characters and weapons the engine already has are checked.
- Anything about talents, passives, artifacts, damage or frames.
- gcsim's generated data also comes from the game's data, so this is a consistency check, not an independent measurement.

To check a branch that adds a character or weapon, run it on that branch with data new enough to include it.

## 4. A second AI tries to prove each change wrong

**What it does.** The AI that writes a change is not the one that judges it. A separate AI session is told to refute it.

- Each claimed error went to a second AI agent that tried to disprove it.
- For fixes rated high or medium impact, a reviewer also tried to refute every commit: the game text, that the test
  fails before and passes after, and side effects. Where the reviewer asked for changes, more commits followed.
- New characters and upgrades were reviewed by separate AI reviewers, corrected and reviewed again. For the new
  characters, the last wording fixes were not reviewed again.

**How to run it.** You cannot replay it from this folder.

**What it proves.** Nothing on its own. It is a filter the changes went through, and it removes some mistakes.

**What it does not prove.** That the change is right. The reviewers are the same kind of AI as the author, so they can
share its blind spots. It is not human review.

## 5. Known gaps

- **No human review.** No person has read the code line by line.
- **Damage formulas are not proven** by the checks in this folder.
- **Frames are not proven** by the checks in this folder. They are the weakest part of the new characters. Several are
  borrowed from similar characters or estimated, and are marked in each character's `config.yml`.
